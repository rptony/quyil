package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/rptony/quyil/internal/media"
)

const (
	maxMediaUploadSize = 10 * 1024 * 1024 // 10MB
	mediaUploadRateLimit = 10 // requests per hour
	mediaUploadRateLimitWindow = time.Hour
)

// mediaRateLimiter tracks upload attempts by API key
type mediaRateLimiter struct {
	mu       sync.Mutex
	attempts map[string][]time.Time
}

var mediaLimiter = &mediaRateLimiter{
	attempts: make(map[string][]time.Time),
}

// checkMediaRateLimit checks if the API key has exceeded rate limits
func (r *mediaRateLimiter) checkMediaRateLimit(apiKey string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	windowStart := now.Add(-mediaUploadRateLimitWindow)

	// Get attempts for this API key
	attempts := r.attempts[apiKey]

	// Filter out old attempts
	var recentAttempts []time.Time
	for _, attempt := range attempts {
		if attempt.After(windowStart) {
			recentAttempts = append(recentAttempts, attempt)
		}
	}

	// Update the attempts
	r.attempts[apiKey] = recentAttempts

	// Check if under rate limit
	if len(recentAttempts) >= mediaUploadRateLimit {
		return false
	}

	// Add this attempt
	r.attempts[apiKey] = append(recentAttempts, now)
	return true
}

// handleMediaUpload handles direct media file uploads
func (s *Server) handleMediaUpload(w http.ResponseWriter, r *http.Request) {
	// Only accept POST
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Check authentication
	apiKey := r.Header.Get("X-API-Key")
	if apiKey == "" {
		http.Error(w, "API key required", http.StatusUnauthorized)
		return
	}

	userID, err := s.auth.ValidateAPIToken(apiKey)
	if err != nil {
		http.Error(w, "Invalid API key", http.StatusUnauthorized)
		return
	}

	// Check rate limit
	if !mediaLimiter.checkMediaRateLimit(apiKey) {
		http.Error(w, fmt.Sprintf("Rate limit exceeded. Maximum %d uploads per hour", mediaUploadRateLimit), http.StatusTooManyRequests)
		return
	}

	// Parse multipart form with size limit
	r.Body = http.MaxBytesReader(w, r.Body, maxMediaUploadSize+1024) // +1KB for form overhead
	
	if err := r.ParseMultipartForm(maxMediaUploadSize); err != nil {
		http.Error(w, "File too large or invalid form data", http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()

	// Get the file
	file, header, err := r.FormFile("media")
	if err != nil {
		http.Error(w, "No media file provided", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Validate file size
	if header.Size > maxMediaUploadSize {
		http.Error(w, fmt.Sprintf("File too large. Maximum size is %d MB", maxMediaUploadSize/1024/1024), http.StatusBadRequest)
		return
	}

	// Read file content
	content, err := io.ReadAll(io.LimitReader(file, maxMediaUploadSize))
	if err != nil {
		http.Error(w, "Failed to read file", http.StatusInternalServerError)
		return
	}

	// Validate file type by content (not just extension)
	mimeType := http.DetectContentType(content)
	if !isAllowedMediaType(mimeType) {
		http.Error(w, fmt.Sprintf("File type not allowed: %s. Allowed types: images (jpeg, png, webp, gif), videos (mp4, webm), documents (pdf, txt)", mimeType), http.StatusBadRequest)
		return
	}

	// Sanitize filename
	fileName := filepath.Base(header.Filename)
	fileName = strings.ReplaceAll(fileName, " ", "_")
	
	// Additional validation
	if fileName == "" || fileName == "." || fileName == ".." {
		http.Error(w, "Invalid filename", http.StatusBadRequest)
		return
	}

	// Get optional parameters
	altText := r.FormValue("alt_text")
	caption := r.FormValue("caption")
	generateThumbnails := r.FormValue("generate_thumbnails") != "false"
	optimizeImage := r.FormValue("optimize_image") != "false"

	// Upload using media service
	opts := media.UploadOptions{
		GenerateThumbnails: generateThumbnails,
		OptimizeImages:    optimizeImage,
		MaxFileSize:       maxMediaUploadSize,
		AllowedTypes: []string{
			"image/jpeg", "image/png", "image/webp", "image/gif",
			"video/mp4", "video/webm",
			"application/pdf", "text/plain",
		},
	}

	mediaFile, err := s.media.UploadMedia(fileName, content, userID, opts)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to process media: %v", err), http.StatusInternalServerError)
		return
	}

	// Set additional metadata
	if altText != "" {
		mediaFile.AltText = altText
	}
	if caption != "" {
		mediaFile.Caption = caption
	}

	// Construct full URL if not already absolute
	fullURL := mediaFile.URL
	if !strings.HasPrefix(fullURL, "http://") && !strings.HasPrefix(fullURL, "https://") {
		// Get the base URL from request
		scheme := "http"
		if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
			scheme = "https"
		}
		host := r.Host
		if host == "" {
			host = "localhost:8080"
		}
		fullURL = fmt.Sprintf("%s://%s%s", scheme, host, mediaFile.URL)
	}

	// Return JSON response
	w.Header().Set("Content-Type", "application/json")
	response := map[string]interface{}{
		"success": true,
		"media": map[string]interface{}{
			"id":            mediaFile.ID,
			"original_name": mediaFile.OriginalName,
			"file_name":     mediaFile.FileName,
			"url":           mediaFile.URL,
			"full_url":      fullURL,
			"media_type":    string(mediaFile.MediaType),
			"mime_type":     mediaFile.MimeType,
			"file_size":     mediaFile.FileSize,
			"width":         mediaFile.Width,
			"height":        mediaFile.Height,
			"alt_text":      mediaFile.AltText,
			"caption":       mediaFile.Caption,
			"thumbnails":    mediaFile.Thumbnails,
		},
		"upload_info": map[string]interface{}{
			"endpoint": "/api/media/upload",
			"method": "POST",
			"authentication": "X-API-Key header required",
		},
		"message":    fmt.Sprintf("Successfully uploaded %s. Full URL: %s", mediaFile.OriginalName, fullURL),
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// isAllowedMediaType checks if the MIME type is allowed
func isAllowedMediaType(mimeType string) bool {
	allowedTypes := []string{
		"image/jpeg", "image/png", "image/webp", "image/gif",
		"video/mp4", "video/webm",
		"application/pdf", "text/plain",
	}

	for _, allowed := range allowedTypes {
		if mimeType == allowed {
			return true
		}
	}
	return false
}

// cleanupOldMediaAttempts periodically cleans up old rate limit entries
func (r *mediaRateLimiter) cleanupOldMediaAttempts() {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		r.mu.Lock()
		now := time.Now()
		windowStart := now.Add(-mediaUploadRateLimitWindow)

		for apiKey, attempts := range r.attempts {
			var recentAttempts []time.Time
			for _, attempt := range attempts {
				if attempt.After(windowStart) {
					recentAttempts = append(recentAttempts, attempt)
				}
			}

			if len(recentAttempts) == 0 {
				delete(r.attempts, apiKey)
			} else {
				r.attempts[apiKey] = recentAttempts
			}
		}
		r.mu.Unlock()
	}
}

// Start cleanup goroutine on package init
func init() {
	go mediaLimiter.cleanupOldMediaAttempts()
}