package server

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	// Maximum upload size: 10MB
	maxUploadSize = 10 * 1024 * 1024
	// Maximum files in zip
	maxFilesInZip = 1000
	// Rate limit settings
	uploadRateLimit = 5               // requests per window
	uploadRateLimitWindow = time.Hour // time window
)

// RateLimiter tracks upload attempts per API key
type RateLimiter struct {
	mu      sync.Mutex
	uploads map[string]*uploadInfo
}

type uploadInfo struct {
	count      int
	windowStart time.Time
}

var rateLimiter = &RateLimiter{
	uploads: make(map[string]*uploadInfo),
}

// checkRateLimit checks if the API key has exceeded rate limits
func (rl *RateLimiter) checkRateLimit(apiKey string) error {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	info, exists := rl.uploads[apiKey]
	
	if !exists || now.Sub(info.windowStart) > uploadRateLimitWindow {
		// Create new window
		rl.uploads[apiKey] = &uploadInfo{
			count:       1,
			windowStart: now,
		}
		return nil
	}

	if info.count >= uploadRateLimit {
		return fmt.Errorf("rate limit exceeded: maximum %d uploads per %v", uploadRateLimit, uploadRateLimitWindow)
	}

	info.count++
	return nil
}

// handleTemplateUpload handles secure template file uploads
func (s *Server) handleTemplateUpload(w http.ResponseWriter, r *http.Request) {
	// Check if template service is available
	if s.template == nil {
		http.Error(w, "Template service not initialized", http.StatusServiceUnavailable)
		return
	}

	// 1. Authenticate user via API key
	apiKey := r.Header.Get("X-API-Key")
	if apiKey == "" {
		// Try Authorization header
		authHeader := r.Header.Get("Authorization")
		if strings.HasPrefix(authHeader, "Bearer ") {
			apiKey = authHeader[7:]
		}
	}

	if apiKey == "" {
		http.Error(w, "API key required", http.StatusUnauthorized)
		return
	}

	// Validate API key and get user ID
	userID, err := s.auth.ValidateAPIToken(apiKey)
	if err != nil {
		http.Error(w, "Invalid API key", http.StatusUnauthorized)
		return
	}

	// Log the upload attempt
	log.Printf("Template upload attempt by user %s from IP %s", userID, r.RemoteAddr)

	// 2. Check rate limits
	if err := rateLimiter.checkRateLimit(apiKey); err != nil {
		http.Error(w, err.Error(), http.StatusTooManyRequests)
		return
	}

	// 3. Parse multipart form with size limit
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	
	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		http.Error(w, "File too large or invalid format", http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()

	// 4. Get the uploaded file
	file, header, err := r.FormFile("template")
	if err != nil {
		http.Error(w, "No file uploaded", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// 5. Validate file type by content (not just extension)
	buffer := make([]byte, 512)
	_, err = file.Read(buffer)
	if err != nil {
		http.Error(w, "Cannot read file", http.StatusBadRequest)
		return
	}
	
	// Reset file reader
	file.Seek(0, 0)
	
	// Check if it's a valid ZIP file
	if !isValidZipFile(buffer) {
		http.Error(w, "Invalid file type: only ZIP files are allowed", http.StatusBadRequest)
		return
	}

	// 6. Additional filename validation
	if !strings.HasSuffix(strings.ToLower(header.Filename), ".zip") {
		http.Error(w, "File must have .zip extension", http.StatusBadRequest)
		return
	}

	// 7. Read and validate ZIP contents
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Failed to read file", http.StatusInternalServerError)
		return
	}

	// 8. Process the ZIP file with additional security checks
	extractedFiles, err := s.processSecureTemplateZip(fileBytes, userID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to process template: %v", err), http.StatusBadRequest)
		return
	}

	// 9. Return success response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Successfully uploaded %d files", len(extractedFiles)),
		"files":   extractedFiles,
		"user":    userID,
	})
}

// processSecureTemplateZip processes uploaded zip with security validations
func (s *Server) processSecureTemplateZip(zipData []byte, userID string) ([]string, error) {
	// Check if template service is available
	if s.template == nil {
		return nil, fmt.Errorf("template service not initialized")
	}

	reader, err := zip.NewReader(bytes.NewReader(zipData), int64(len(zipData)))
	if err != nil {
		return nil, fmt.Errorf("invalid zip file: %w", err)
	}

	// Check number of files
	if len(reader.File) > maxFilesInZip {
		return nil, fmt.Errorf("too many files in zip: maximum %d allowed", maxFilesInZip)
	}

	var extractedFiles []string
	templateDir := s.template.GetTemplateDir()

	for _, file := range reader.File {
		// Skip directories
		if file.FileInfo().IsDir() {
			continue
		}

		// Validate file path - prevent path traversal
		cleanPath := filepath.Clean(file.Name)
		if strings.Contains(cleanPath, "..") || filepath.IsAbs(cleanPath) {
			return nil, fmt.Errorf("invalid file path: %s", file.Name)
		}

		// Validate file size
		if file.UncompressedSize64 > 5*1024*1024 { // 5MB per file
			return nil, fmt.Errorf("file too large: %s (max 5MB per file)", file.Name)
		}

		// Open file in zip
		rc, err := file.Open()
		if err != nil {
			return nil, fmt.Errorf("cannot open file in zip: %w", err)
		}

		// Read with size limit
		limitedReader := io.LimitReader(rc, int64(file.UncompressedSize64))
		content, err := io.ReadAll(limitedReader)
		rc.Close()
		if err != nil {
			return nil, fmt.Errorf("cannot read file: %w", err)
		}

		// Additional content validation for HTML files
		if strings.HasSuffix(strings.ToLower(file.Name), ".html") {
			if err := validateHTMLContent(content); err != nil {
				return nil, fmt.Errorf("invalid HTML in %s: %w", file.Name, err)
			}
		}

		// Create file path
		filePath := filepath.Join(templateDir, cleanPath)
		fileDir := filepath.Dir(filePath)

		// Create directory
		if err := os.MkdirAll(fileDir, 0755); err != nil {
			return nil, fmt.Errorf("cannot create directory: %w", err)
		}

		// Write file
		if err := os.WriteFile(filePath, content, 0644); err != nil {
			return nil, fmt.Errorf("cannot write file: %w", err)
		}

		extractedFiles = append(extractedFiles, cleanPath)
	}

	// Log successful upload
	log.Printf("User %s successfully uploaded template with %d files", userID, len(extractedFiles))

	// Reload templates
	if err := s.template.ReloadTemplates(); err != nil {
		log.Printf("Warning: Failed to reload templates after upload: %v", err)
	}

	return extractedFiles, nil
}

// isValidZipFile checks if the file content is a valid ZIP
func isValidZipFile(data []byte) bool {
	// ZIP files start with "PK" (0x504B)
	return len(data) > 4 && data[0] == 0x50 && data[1] == 0x4B
}

// validateHTMLContent performs basic HTML validation
func validateHTMLContent(content []byte) error {
	contentStr := string(content)
	lowerContent := strings.ToLower(contentStr)
	
	// Check for dangerous inline JavaScript patterns
	dangerousPatterns := []string{
		"javascript:",
		"onerror=",
		"onclick=",
		"onload=",
		"onmouseover=",
		"onfocus=",
		"onblur=",
		"onchange=",
		"onsubmit=",
		"data:text/html",
		"data:application/x-javascript",
	}

	for _, pattern := range dangerousPatterns {
		if strings.Contains(lowerContent, pattern) {
			return fmt.Errorf("potentially unsafe content detected: %s", pattern)
		}
	}

	// Allow script tags but check for inline dangerous scripts
	if strings.Contains(lowerContent, "<script") {
		// Check for dangerous script content patterns
		dangerousScriptPatterns := []string{
			"eval(",
			"document.write",
			"document.cookie",
			"window.location",
			"location.href",
			"location.replace",
			"document.domain",
		}
		
		for _, pattern := range dangerousScriptPatterns {
			if strings.Contains(lowerContent, pattern) {
				return fmt.Errorf("potentially unsafe script content detected: %s", pattern)
			}
		}
	}

	return nil
}

// Cleanup function to periodically clear old rate limit entries
func (rl *RateLimiter) cleanup() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	for key, info := range rl.uploads {
		if now.Sub(info.windowStart) > uploadRateLimitWindow*2 {
			delete(rl.uploads, key)
		}
	}
}

// Start cleanup goroutine
func init() {
	go func() {
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		
		for range ticker.C {
			rateLimiter.cleanup()
		}
	}()
}