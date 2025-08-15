package media

import (
	"bytes"
	"crypto/md5"
	"database/sql"
	"fmt"
	"image"
	_ "image/gif"  // Register GIF decoder
	"image/jpeg" // Register JPEG decoder  
	"image/png"  // Register PNG decoder
	"mime"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	
	"github.com/nfnt/resize"
	_ "golang.org/x/image/webp" // Register WebP decoder
)

type MediaType string

const (
	MediaTypeImage    MediaType = "image"
	MediaTypeVideo    MediaType = "video"
	MediaTypeDocument MediaType = "document"
	MediaTypeAudio    MediaType = "audio"
)

type MediaFile struct {
	ID          string    `json:"id" db:"id"`
	OriginalName string   `json:"original_name" db:"original_name"`
	FileName    string    `json:"file_name" db:"file_name"`
	FilePath    string    `json:"file_path" db:"file_path"`
	URL         string    `json:"url" db:"url"`
	MediaType   MediaType `json:"media_type" db:"media_type"`
	MimeType    string    `json:"mime_type" db:"mime_type"`
	FileSize    int64     `json:"file_size" db:"file_size"`
	Width       *int      `json:"width,omitempty" db:"width"`
	Height      *int      `json:"height,omitempty" db:"height"`
	AltText     string    `json:"alt_text" db:"alt_text"`
	Caption     string    `json:"caption" db:"caption"`
	UploadedBy  string    `json:"uploaded_by" db:"uploaded_by"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
	
	// Additional metadata
	Thumbnails map[string]string `json:"thumbnails,omitempty"` // size -> URL
	Metadata   map[string]any    `json:"metadata,omitempty"`   // EXIF, etc.
}

type Service struct {
	mediaDir string
	baseURL  string
	db       *sql.DB
}

type UploadOptions struct {
	GenerateThumbnails bool
	OptimizeImages     bool
	AllowedTypes       []string
	MaxFileSize        int64
}

func NewService(mediaDir, baseURL string, db *sql.DB) *Service {
	return &Service{
		mediaDir: mediaDir,
		baseURL:  baseURL,
		db:       db,
	}
}

// UploadMedia handles file uploads with processing
func (s *Service) UploadMedia(filename string, content []byte, userID string, opts UploadOptions) (*MediaFile, error) {
	// Generate unique filename
	hash := fmt.Sprintf("%x", md5.Sum(content))
	ext := filepath.Ext(filename)
	mediaType := s.getMediaType(content, ext)
	
	// Create year/month directory structure
	now := time.Now()
	datePath := fmt.Sprintf("%d/%02d", now.Year(), now.Month())
	
	// Build file paths
	relativePath := filepath.Join(string(mediaType), datePath, "original", hash+ext)
	fullPath := filepath.Join(s.mediaDir, relativePath)
	
	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory: %w", err)
	}
	
	// Write original file
	if err := os.WriteFile(fullPath, content, 0644); err != nil {
		return nil, fmt.Errorf("failed to write file: %w", err)
	}
	
	// Create media file record
	mediaFile := &MediaFile{
		ID:           hash,
		OriginalName: filename,
		FileName:     hash + ext,
		FilePath:     relativePath,
		URL:          s.baseURL + "/media/" + relativePath,
		MediaType:    mediaType,
		MimeType:     mime.TypeByExtension(ext),
		FileSize:     int64(len(content)),
		UploadedBy:   userID,
		CreatedAt:    now,
		UpdatedAt:    now,
		Thumbnails:   make(map[string]string),
	}
	
	// Process images
	if mediaType == MediaTypeImage {
		if err := s.processImage(mediaFile, content, opts); err != nil {
			// Log error but don't fail upload
			fmt.Printf("Warning: Failed to process image %s: %v\n", filename, err)
		}
	}
	
	// Save to database
	if s.db != nil {
		if err := s.saveMediaToDatabase(mediaFile); err != nil {
			fmt.Printf("Warning: Failed to save media to database: %v\n", err)
		}
	}
	
	return mediaFile, nil
}

// processImage handles image processing (thumbnails, optimization)
func (s *Service) processImage(mediaFile *MediaFile, content []byte, opts UploadOptions) error {
	// Decode image to get dimensions
	img, format, err := image.Decode(bytes.NewReader(content))
	if err != nil {
		return fmt.Errorf("failed to decode image: %w", err)
	}
	
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	mediaFile.Width = &width
	mediaFile.Height = &height
	
	if !opts.GenerateThumbnails {
		return nil
	}
	
	// Generate thumbnails
	thumbnailSizes := map[string]uint{
		"small":  150,
		"medium": 300,
		"large":  800,
		"og":     1200, // For Open Graph images
	}
	
	for sizeName, maxWidth := range thumbnailSizes {
		if err := s.generateThumbnail(mediaFile, img, format, sizeName, maxWidth); err != nil {
			fmt.Printf("Warning: Failed to generate %s thumbnail: %v\n", sizeName, err)
			continue
		}
	}
	
	return nil
}

// generateThumbnail creates a resized version of the image
func (s *Service) generateThumbnail(mediaFile *MediaFile, img image.Image, format, sizeName string, maxWidth uint) error {
	// Calculate proportional height
	bounds := img.Bounds()
	origWidth := bounds.Dx()
	
	// Skip if image is already smaller than target
	if uint(origWidth) <= maxWidth {
		return nil
	}
	
	// Resize the image maintaining aspect ratio
	resized := resize.Resize(maxWidth, 0, img, resize.Lanczos3)
	
	// Generate thumbnail filename and path
	ext := filepath.Ext(mediaFile.FileName)
	thumbnailName := strings.TrimSuffix(mediaFile.FileName, ext) + "_" + sizeName + ext
	
	// Extract the date path from the original file path
	datePath := filepath.Dir(strings.TrimPrefix(mediaFile.FilePath, string(mediaFile.MediaType)+"/"))
	thumbnailRelPath := filepath.Join(string(mediaFile.MediaType), datePath, "thumbnails", thumbnailName)
	thumbnailFullPath := filepath.Join(s.mediaDir, thumbnailRelPath)
	
	// Create thumbnail directory if it doesn't exist
	thumbnailDir := filepath.Dir(thumbnailFullPath)
	if err := os.MkdirAll(thumbnailDir, 0755); err != nil {
		return fmt.Errorf("failed to create thumbnail directory: %w", err)
	}
	
	// Encode and save the thumbnail
	var buf bytes.Buffer
	switch format {
	case "jpeg", "jpg":
		if err := jpeg.Encode(&buf, resized, &jpeg.Options{Quality: 85}); err != nil {
			return fmt.Errorf("failed to encode JPEG thumbnail: %w", err)
		}
	case "png":
		if err := png.Encode(&buf, resized); err != nil {
			return fmt.Errorf("failed to encode PNG thumbnail: %w", err)
		}
	default:
		// For other formats, save as JPEG
		if err := jpeg.Encode(&buf, resized, &jpeg.Options{Quality: 85}); err != nil {
			return fmt.Errorf("failed to encode thumbnail: %w", err)
		}
	}
	
	// Write thumbnail to file
	if err := os.WriteFile(thumbnailFullPath, buf.Bytes(), 0644); err != nil {
		return fmt.Errorf("failed to write thumbnail file: %w", err)
	}
	
	// Add to thumbnails map
	mediaFile.Thumbnails[sizeName] = s.baseURL + "/media/" + thumbnailRelPath
	
	// Get actual thumbnail dimensions for later database saving
	resizedBounds := resized.Bounds()
	thumbWidth := resizedBounds.Dx()
	thumbHeight := resizedBounds.Dy()
	
	// Store dimensions in metadata for later use when saving to database
	if mediaFile.Metadata == nil {
		mediaFile.Metadata = make(map[string]any)
	}
	if mediaFile.Metadata["thumbnail_dimensions"] == nil {
		mediaFile.Metadata["thumbnail_dimensions"] = make(map[string]map[string]int)
	}
	dims := mediaFile.Metadata["thumbnail_dimensions"].(map[string]map[string]int)
	dims[sizeName] = map[string]int{"width": thumbWidth, "height": thumbHeight}
	
	return nil
}

// getMediaType determines the media type from content and extension
func (s *Service) getMediaType(content []byte, ext string) MediaType {
	mimeType := mime.TypeByExtension(ext)
	
	switch {
	case strings.HasPrefix(mimeType, "image/"):
		return MediaTypeImage
	case strings.HasPrefix(mimeType, "video/"):
		return MediaTypeVideo
	case strings.HasPrefix(mimeType, "audio/"):
		return MediaTypeAudio
	default:
		return MediaTypeDocument
	}
}

// GetMediaByID retrieves media file by ID
func (s *Service) GetMediaByID(id string) (*MediaFile, error) {
	if s.db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	query := `
		SELECT id, original_name, file_name, file_path, url, media_type, mime_type, 
		       file_size, width, height, alt_text, caption, uploaded_by, created_at, updated_at
		FROM media_files 
		WHERE id = $1`

	mediaFile := &MediaFile{
		Thumbnails: make(map[string]string),
		Metadata:   make(map[string]any),
	}
	var typeStr string
	var width, height sql.NullInt32
	var altText, caption sql.NullString

	err := s.db.QueryRow(query, id).Scan(
		&mediaFile.ID,
		&mediaFile.OriginalName,
		&mediaFile.FileName,
		&mediaFile.FilePath,
		&mediaFile.URL,
		&typeStr,
		&mediaFile.MimeType,
		&mediaFile.FileSize,
		&width,
		&height,
		&altText,
		&caption,
		&mediaFile.UploadedBy,
		&mediaFile.CreatedAt,
		&mediaFile.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("media file not found with ID: %s", id)
		}
		return nil, fmt.Errorf("failed to get media file: %w", err)
	}

	mediaFile.MediaType = MediaType(typeStr)
	
	if width.Valid {
		w := int(width.Int32)
		mediaFile.Width = &w
	}
	if height.Valid {
		h := int(height.Int32)
		mediaFile.Height = &h
	}
	if altText.Valid {
		mediaFile.AltText = altText.String
	}
	if caption.Valid {
		mediaFile.Caption = caption.String
	}

	// Load thumbnails
	if err := s.loadThumbnails(mediaFile); err != nil {
		fmt.Printf("Warning: Failed to load thumbnails for media %s: %v\n", id, err)
	}

	return mediaFile, nil
}

// GetOptimalImageURL returns the best image URL for given constraints
func (s *Service) GetOptimalImageURL(mediaFile *MediaFile, maxWidth int) string {
	if mediaFile.MediaType != MediaTypeImage || len(mediaFile.Thumbnails) == 0 {
		return mediaFile.URL
	}
	
	// Choose optimal thumbnail size
	switch {
	case maxWidth <= 150:
		if url, ok := mediaFile.Thumbnails["small"]; ok {
			return url
		}
	case maxWidth <= 300:
		if url, ok := mediaFile.Thumbnails["medium"]; ok {
			return url
		}
	case maxWidth <= 800:
		if url, ok := mediaFile.Thumbnails["large"]; ok {
			return url
		}
	}
	
	// Fall back to original
	return mediaFile.URL
}

// GetOGImageURL returns the Open Graph optimized image URL
func (s *Service) GetOGImageURL(mediaFile *MediaFile) string {
	if mediaFile.MediaType != MediaTypeImage {
		return ""
	}
	
	// Prefer OG-sized thumbnail
	if url, ok := mediaFile.Thumbnails["og"]; ok {
		return url
	}
	
	// Fall back to large thumbnail or original
	if url, ok := mediaFile.Thumbnails["large"]; ok {
		return url
	}
	
	return mediaFile.URL
}

// UpdateMediaFilename updates the filename with SEO-friendly name
func (s *Service) UpdateMediaFilename(mediaFile *MediaFile, seoFilename string) error {
	if seoFilename == "" {
		return fmt.Errorf("SEO filename cannot be empty")
	}
	
	// Get the file extension from current filename
	ext := filepath.Ext(mediaFile.FileName)
	if ext == "" {
		return fmt.Errorf("cannot determine file extension")
	}
	
	// Sanitize the SEO filename
	seoSlug := sanitizeFilename(seoFilename)
	if seoSlug == "" {
		return fmt.Errorf("invalid SEO filename")
	}
	
	// Create new filename: {id}_{seo-slug}.ext
	newFileName := fmt.Sprintf("%s_%s%s", mediaFile.ID, seoSlug, ext)
	
	// Build full paths
	oldFullPath := filepath.Join(s.mediaDir, mediaFile.FilePath)
	
	// Keep the same directory structure, just change the filename
	dir := filepath.Dir(mediaFile.FilePath)
	newFilePath := filepath.Join(dir, newFileName)
	newFullPath := filepath.Join(s.mediaDir, newFilePath)
	
	// Check if new file would conflict
	if _, err := os.Stat(newFullPath); err == nil {
		return fmt.Errorf("file with SEO name already exists")
	}
	
	// Rename the actual file
	if err := os.Rename(oldFullPath, newFullPath); err != nil {
		return fmt.Errorf("failed to rename file: %w", err)
	}
	
	// Update media file struct
	mediaFile.FileName = newFileName
	mediaFile.FilePath = newFilePath
	mediaFile.URL = s.baseURL + "/media/" + newFilePath
	
	// Rename thumbnails if they exist
	for size := range mediaFile.Thumbnails {
		oldThumbPath := filepath.Join(s.mediaDir, "thumbnails", fmt.Sprintf("%s_%s%s", mediaFile.ID, size, ext))
		newThumbPath := filepath.Join(s.mediaDir, "thumbnails", fmt.Sprintf("%s_%s_%s%s", mediaFile.ID, seoSlug, size, ext))
		
		if _, err := os.Stat(oldThumbPath); err == nil {
			if err := os.Rename(oldThumbPath, newThumbPath); err == nil {
				mediaFile.Thumbnails[size] = s.baseURL + "/thumbnails/" + fmt.Sprintf("%s_%s_%s%s", mediaFile.ID, seoSlug, size, ext)
			}
		}
	}
	
	return nil
}

// sanitizeFilename creates a URL-safe filename from input
func sanitizeFilename(input string) string {
	// Convert to lowercase
	slug := strings.ToLower(input)
	
	// Replace spaces and special characters with hyphens
	reg := regexp.MustCompile(`[^a-z0-9]+`)
	slug = reg.ReplaceAllString(slug, "-")
	
	// Remove leading/trailing hyphens
	slug = strings.Trim(slug, "-")
	
	// Limit length
	if len(slug) > 100 {
		slug = slug[:100]
	}
	
	return slug
}

// saveMediaToDatabase saves media file metadata to the database
func (s *Service) saveMediaToDatabase(mediaFile *MediaFile) error {
	query := `
		INSERT INTO media_files (id, original_name, file_name, file_path, url, media_type, 
		                         mime_type, file_size, width, height, alt_text, caption, uploaded_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`

	var width, height *int
	if mediaFile.Width != nil {
		width = mediaFile.Width
	}
	if mediaFile.Height != nil {
		height = mediaFile.Height
	}

	_, err := s.db.Exec(query,
		mediaFile.ID,
		mediaFile.OriginalName,
		mediaFile.FileName,
		mediaFile.FilePath,
		mediaFile.URL,
		string(mediaFile.MediaType),
		mediaFile.MimeType,
		mediaFile.FileSize,
		width,
		height,
		sql.NullString{String: mediaFile.AltText, Valid: mediaFile.AltText != ""},
		sql.NullString{String: mediaFile.Caption, Valid: mediaFile.Caption != ""},
		mediaFile.UploadedBy,
	)

	if err != nil {
		return fmt.Errorf("failed to save media to database: %w", err)
	}

	// Save thumbnails if any
	for sizeName, thumbnailURL := range mediaFile.Thumbnails {
		// Get actual dimensions if available
		width, height := 300, 200 // defaults
		if dims, ok := mediaFile.Metadata["thumbnail_dimensions"].(map[string]map[string]int); ok {
			if sizeDims, ok := dims[sizeName]; ok {
				width = sizeDims["width"]
				height = sizeDims["height"]
			}
		}
		
		// Extract file path from URL
		filePath := strings.TrimPrefix(thumbnailURL, s.baseURL+"/media/")
		
		if err := s.saveThumbnailWithDimensions(mediaFile.ID, sizeName, filePath, thumbnailURL, width, height); err != nil {
			fmt.Printf("Warning: Failed to save thumbnail %s: %v\n", sizeName, err)
		}
	}

	return nil
}

// loadThumbnails loads thumbnail URLs for a media file
func (s *Service) loadThumbnails(mediaFile *MediaFile) error {
	query := `
		SELECT size_name, url, width, height
		FROM media_thumbnails 
		WHERE media_file_id = $1`

	rows, err := s.db.Query(query, mediaFile.ID)
	if err != nil {
		return fmt.Errorf("failed to query thumbnails: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var sizeName, url string
		var width, height int
		if err := rows.Scan(&sizeName, &url, &width, &height); err != nil {
			fmt.Printf("Warning: Failed to scan thumbnail: %v\n", err)
			continue
		}
		mediaFile.Thumbnails[sizeName] = url
	}

	return rows.Err()
}

// saveThumbnail saves a thumbnail record to the database
func (s *Service) saveThumbnail(mediaFileID, sizeName, url string) error {
	// For now, we'll just store placeholder thumbnail URLs
	// In a real implementation, this would include actual width/height
	query := `
		INSERT INTO media_thumbnails (media_file_id, size_name, file_path, url, width, height)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (media_file_id, size_name) 
		DO UPDATE SET url = EXCLUDED.url, file_path = EXCLUDED.file_path`

	// Extract file path from URL (remove base URL)
	filePath := strings.TrimPrefix(url, s.baseURL+"/media/")
	
	// Default dimensions - in real implementation these would be calculated
	width, height := 300, 200
	if sizeName == "small" {
		width, height = 150, 100
	} else if sizeName == "large" {
		width, height = 800, 600
	} else if sizeName == "og" {
		width, height = 1200, 630
	}

	_, err := s.db.Exec(query, mediaFileID, sizeName, filePath, url, width, height)
	return err
}

// saveThumbnailWithDimensions saves a thumbnail record with actual dimensions
func (s *Service) saveThumbnailWithDimensions(mediaFileID, sizeName, filePath, url string, width, height int) error {
	query := `
		INSERT INTO media_thumbnails (media_file_id, size_name, file_path, url, width, height)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (media_file_id, size_name) 
		DO UPDATE SET url = EXCLUDED.url, file_path = EXCLUDED.file_path, width = EXCLUDED.width, height = EXCLUDED.height`

	_, err := s.db.Exec(query, mediaFileID, sizeName, filePath, url, width, height)
	return err
}

// RegenerateThumbnails regenerates thumbnails for an existing media file
func (s *Service) RegenerateThumbnails(mediaID string) error {
	// Get media file from database
	mediaFile, err := s.GetMediaByID(mediaID)
	if err != nil {
		return fmt.Errorf("failed to get media file: %w", err)
	}

	// Only process images
	if mediaFile.MediaType != MediaTypeImage {
		return fmt.Errorf("thumbnails can only be generated for images")
	}

	// Read the original file
	fullPath := filepath.Join(s.mediaDir, mediaFile.FilePath)
	content, err := os.ReadFile(fullPath)
	if err != nil {
		return fmt.Errorf("failed to read media file: %w", err)
	}

	// Process the image
	opts := UploadOptions{
		GenerateThumbnails: true,
		OptimizeImages:     false,
	}

	if err := s.processImage(mediaFile, content, opts); err != nil {
		return fmt.Errorf("failed to process image: %w", err)
	}

	return nil
}

// UpdateMediaInDatabase updates media file metadata in the database
func (s *Service) UpdateMediaInDatabase(mediaFile *MediaFile) error {
	if s.db == nil {
		return fmt.Errorf("database connection not available")
	}

	query := `
		UPDATE media_files 
		SET file_name = $2, file_path = $3, url = $4, alt_text = $5, caption = $6, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1`

	_, err := s.db.Exec(query,
		mediaFile.ID,
		mediaFile.FileName,
		mediaFile.FilePath,
		mediaFile.URL,
		sql.NullString{String: mediaFile.AltText, Valid: mediaFile.AltText != ""},
		sql.NullString{String: mediaFile.Caption, Valid: mediaFile.Caption != ""},
	)

	if err != nil {
		return fmt.Errorf("failed to update media in database: %w", err)
	}

	return nil
}