package mcp

import (
	"encoding/base64"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/rptony/quyil/internal/content"
	"github.com/rptony/quyil/internal/media"
)

// MediaUploadRequest represents a request to upload media
type MediaUploadRequest struct {
	FileName        string `json:"file_name"`
	Content         string `json:"content"`          // base64 encoded
	Encoding        string `json:"encoding"`         // "base64"
	AltText         string `json:"alt_text,omitempty"`
	Caption         string `json:"caption,omitempty"`
	GenerateThumbs  bool   `json:"generate_thumbnails,omitempty"`
	OptimizeImage   bool   `json:"optimize_image,omitempty"`
}

// MediaListRequest represents a request to list media files
type MediaListRequest struct {
	MediaType string `json:"media_type,omitempty"` // "image", "video", "document", "audio"
	Limit     int    `json:"limit,omitempty"`
	Offset    int    `json:"offset,omitempty"`
	Search    string `json:"search,omitempty"`
}

// MediaUpdateRequest represents a request to update media metadata
type MediaUpdateRequest struct {
	ID          string `json:"id"`
	AltText     string `json:"alt_text,omitempty"`
	Caption     string `json:"caption,omitempty"`
	SEOFilename string `json:"seo_filename,omitempty"` // SEO-friendly filename (without extension)
}

// ContentFeaturedImageRequest represents a request to set featured image for content
type ContentFeaturedImageRequest struct {
	ContentID   string `json:"content_id"`
	MediaID     string `json:"media_id,omitempty"`     // empty to remove featured image
	MediaURL    string `json:"media_url,omitempty"`    // alternative to media_id - provide full URL
	// Optional media metadata updates
	AltText     string `json:"alt_text,omitempty"`     // update alt text while setting featured image
	Caption     string `json:"caption,omitempty"`      // update caption while setting featured image
	SEOFilename string `json:"seo_filename,omitempty"` // update SEO filename while setting featured image
}

// UploadMedia uploads a media file with processing
func (s *Service) UploadMedia(req MediaUploadRequest, userID string) (*media.MediaFile, error) {
	if s.media == nil {
		return nil, fmt.Errorf("media service not available")
	}

	// Validate required fields
	if req.FileName == "" {
		return nil, fmt.Errorf("file name is required")
	}

	if req.Content == "" {
		return nil, fmt.Errorf("file content is required")
	}

	// Decode base64 content
	var content []byte
	var err error

	switch req.Encoding {
	case "base64":
		// Handle data URLs (e.g., "data:image/jpeg;base64,/9j/4AAQ...")
		base64Data := req.Content
		if strings.HasPrefix(base64Data, "data:") {
			// Find the comma that separates the data URL prefix from the actual base64 data
			if commaIndex := strings.Index(base64Data, ","); commaIndex != -1 {
				base64Data = base64Data[commaIndex+1:]
			}
		}
		
		// Check estimated file size before decoding (base64 is ~33% larger than original)
		estimatedSize := (len(base64Data) * 3) / 4
		if estimatedSize > 1024*1024 { // 1MB limit for ChatGPT
			return nil, fmt.Errorf("file too large: estimated %d bytes. ChatGPT can only upload files smaller than 1MB. Consider using a smaller image or uploading via URL instead", estimatedSize)
		}
		
		content, err = base64.StdEncoding.DecodeString(base64Data)
		if err != nil {
			return nil, fmt.Errorf("failed to decode base64 content: %w. Note: ChatGPT has a 1MB file size limit for direct uploads", err)
		}
	default:
		return nil, fmt.Errorf("unsupported encoding: %s (only base64 supported)", req.Encoding)
	}

	// Validate file size (10MB max)
	if len(content) > 10*1024*1024 {
		return nil, fmt.Errorf("file too large: maximum 10MB allowed")
	}

	// Set upload options
	opts := media.UploadOptions{
		GenerateThumbnails: req.GenerateThumbs,
		OptimizeImages:     req.OptimizeImage,
		MaxFileSize:        10 * 1024 * 1024,
		AllowedTypes: []string{
			"image/jpeg", "image/png", "image/webp", "image/gif",
			"video/mp4", "video/webm",
			"application/pdf", "text/plain",
		},
	}

	// Upload media
	mediaFile, err := s.media.UploadMedia(req.FileName, content, userID, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to upload media: %w", err)
	}

	// Set alt text and caption if provided
	if req.AltText != "" {
		mediaFile.AltText = req.AltText
	}
	if req.Caption != "" {
		mediaFile.Caption = req.Caption
	}

	// TODO: Save to database

	return mediaFile, nil
}

// ListMedia lists media files with filtering
func (s *Service) ListMedia(req MediaListRequest) ([]*media.MediaFile, error) {
	if s.media == nil {
		return nil, fmt.Errorf("media service not available")
	}

	// Set defaults
	if req.Limit <= 0 {
		req.Limit = 20
	}
	if req.Limit > 100 {
		req.Limit = 100
	}

	// TODO: Implement database query
	// For now, return empty list
	return []*media.MediaFile{}, nil
}

// GetMedia retrieves a specific media file
func (s *Service) GetMedia(mediaID string) (*media.MediaFile, error) {
	if s.media == nil {
		return nil, fmt.Errorf("media service not available")
	}

	return s.media.GetMediaByID(mediaID)
}

// UpdateMedia updates media metadata and optionally filename
func (s *Service) UpdateMedia(req MediaUpdateRequest) (*media.MediaFile, error) {
	if s.media == nil {
		return nil, fmt.Errorf("media service not available")
	}

	// Get existing media
	mediaFile, err := s.media.GetMediaByID(req.ID)
	if err != nil {
		return nil, fmt.Errorf("media not found: %w", err)
	}

	// Update SEO filename if provided
	if req.SEOFilename != "" {
		// Strip file extension if included
		seoFilename := req.SEOFilename
		if ext := filepath.Ext(seoFilename); ext != "" {
			seoFilename = strings.TrimSuffix(seoFilename, ext)
		}
		if err := s.media.UpdateMediaFilename(mediaFile, seoFilename); err != nil {
			return nil, fmt.Errorf("failed to update filename: %w", err)
		}
	}

	// Update fields
	if req.AltText != "" {
		mediaFile.AltText = req.AltText
	}
	if req.Caption != "" {
		mediaFile.Caption = req.Caption
	}

	// Save updates to database
	if err := s.media.UpdateMediaInDatabase(mediaFile); err != nil {
		return nil, fmt.Errorf("failed to save media updates: %w", err)
	}

	return mediaFile, nil
}

// SetContentFeaturedImage sets or removes featured image for content
func (s *Service) SetContentFeaturedImage(req ContentFeaturedImageRequest) error {
	if s.content == nil {
		return fmt.Errorf("content service not available")
	}

	// Validate content exists
	_, err := s.content.GetContentByID(req.ContentID)
	if err != nil {
		return fmt.Errorf("content not found: %w", err)
	}

	// Determine media ID from either direct ID or URL
	mediaID := req.MediaID
	
	// If URL is provided instead of ID, try to extract the media ID from it
	if mediaID == "" && req.MediaURL != "" {
		// Try different URL patterns to extract media ID
		// Pattern 1: /media/{id}_{filename} or /media/{id}.ext
		// Pattern 2: /media/media/image/yyyy/mm/original/{id}.ext
		// Pattern 3: /media/{id} (direct ID)
		
		urlParts := strings.Split(req.MediaURL, "/")
		if len(urlParts) > 0 {
			filename := urlParts[len(urlParts)-1]
			
			// Remove file extension
			filenameWithoutExt := filename
			if dotIndex := strings.LastIndex(filename, "."); dotIndex > 0 {
				filenameWithoutExt = filename[:dotIndex]
			}
			
			// Try different patterns
			if underscoreIndex := strings.Index(filenameWithoutExt, "_"); underscoreIndex > 0 {
				// Pattern: {id}_{original_name}
				mediaID = filenameWithoutExt[:underscoreIndex]
			} else {
				// Pattern: {id} (direct ID as filename)
				mediaID = filenameWithoutExt
			}
			
			// Debug logging
			fmt.Printf("Extracted media ID '%s' from URL: %s\n", mediaID, req.MediaURL)
			
			// Validate that we got something that looks like a UUID or ID
			if len(mediaID) < 8 {
				return fmt.Errorf("could not extract valid media ID from URL: %s. Please provide media_id directly", req.MediaURL)
			}
		}
	}

	// If neither media_id nor media_url is provided, remove featured image
	if mediaID == "" && req.MediaURL == "" && req.MediaID == "" {
		// This is a request to remove the featured image
		mediaID = ""
	}

	// If media ID provided, validate it exists
	if mediaID != "" {
		if s.media == nil {
			return fmt.Errorf("media service not available")
		}
		
		mediaFile, err := s.media.GetMediaByID(mediaID)
		if err != nil {
			return fmt.Errorf("media not found: %w", err)
		}

		// Ensure it's an image
		if mediaFile.MediaType != media.MediaTypeImage {
			return fmt.Errorf("featured image must be an image file")
		}

		// If media metadata updates are requested, apply them
		if req.AltText != "" || req.Caption != "" || req.SEOFilename != "" {
			updateReq := MediaUpdateRequest{
				ID:          mediaID,
				AltText:     req.AltText,
				Caption:     req.Caption,
				SEOFilename: req.SEOFilename,
			}
			
			// Update the media file metadata
			_, err = s.UpdateMedia(updateReq)
			if err != nil {
				return fmt.Errorf("failed to update media metadata: %w", err)
			}
		}
	}

	// Update content with featured image ID
	updateReq := content.UpdateContentRequest{
		FeaturedImageID: &mediaID, // This will be empty string to remove, or media ID to set
	}

	// If removing featured image, set to nil
	if mediaID == "" {
		updateReq.FeaturedImageID = nil
	}

	_, err = s.content.UpdateContent(req.ContentID, updateReq)
	if err != nil {
		return fmt.Errorf("failed to update content featured image: %w", err)
	}

	return nil
}

// GetContentOGImage returns the Open Graph image URL for content
func (s *Service) GetContentOGImage(contentID string) (string, error) {
	if s.content == nil {
		return "", fmt.Errorf("content service not available")
	}

	// Get content
	_, err := s.content.GetContentByID(contentID)
	if err != nil {
		return "", fmt.Errorf("content not found: %w", err)
	}

	// Check if content has featured image
	// TODO: This would check the featured_image_id field and get the media
	// For now, return empty string

	return "", nil
}

// GenerateImageAltText generates alt text for images using AI/ML
func (s *Service) GenerateImageAltText(mediaID string) (string, error) {
	if s.media == nil {
		return "", fmt.Errorf("media service not available")
	}

	mediaFile, err := s.media.GetMediaByID(mediaID)
	if err != nil {
		return "", err
	}

	if mediaFile.MediaType != media.MediaTypeImage {
		return "", fmt.Errorf("alt text can only be generated for images")
	}

	// TODO: Integrate with AI service (OpenAI Vision, Google Vision, etc.)
	// For now, generate basic alt text from filename
	filename := strings.TrimSuffix(mediaFile.OriginalName, filepath.Ext(mediaFile.OriginalName))
	altText := strings.ReplaceAll(filename, "_", " ")
	altText = strings.ReplaceAll(altText, "-", " ")
	// Convert to title case manually to avoid deprecated strings.Title
	words := strings.Fields(altText)
	for i, word := range words {
		if len(word) > 0 {
			words[i] = strings.ToUpper(word[:1]) + strings.ToLower(word[1:])
		}
	}
	altText = strings.Join(words, " ")

	return altText, nil
}