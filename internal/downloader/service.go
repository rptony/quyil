package downloader

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	maxFileSize    = 50 * 1024 * 1024 // 50MB
	downloadTimeout = 5 * time.Minute
)

type Service struct {
	client *http.Client
}

type DownloadResult struct {
	Content     []byte
	ContentType string
	FileName    string
	Size        int64
	URL         string
}

func NewService() *Service {
	return &Service{
		client: &http.Client{
			Timeout: downloadTimeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				// Allow up to 10 redirects
				if len(via) >= 10 {
					return fmt.Errorf("too many redirects")
				}
				return nil
			},
		},
	}
}

// DownloadFromURL downloads a file from various URL types
func (s *Service) DownloadFromURL(rawURL string) (*DownloadResult, error) {
	// Validate and normalize URL
	downloadURL, err := s.normalizeURL(rawURL)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	// Security checks
	if err := s.validateURL(downloadURL); err != nil {
		return nil, fmt.Errorf("URL not allowed: %w", err)
	}

	// Create request
	req, err := http.NewRequest("GET", downloadURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set user agent
	req.Header.Set("User-Agent", "Quyil-CMS/1.0 (+https://github.com/rptony/quyil)")

	// Perform request
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to download: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download failed with status %d", resp.StatusCode)
	}

	// Check content length
	contentLength := resp.ContentLength
	if contentLength > maxFileSize {
		return nil, fmt.Errorf("file too large: %d bytes (max %d)", contentLength, maxFileSize)
	}

	// Read with size limit
	limitedReader := io.LimitReader(resp.Body, maxFileSize+1)
	content, err := io.ReadAll(limitedReader)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Check actual size
	if len(content) > maxFileSize {
		return nil, fmt.Errorf("file too large: %d bytes (max %d)", len(content), maxFileSize)
	}

	// Extract filename from URL or Content-Disposition header
	fileName := s.extractFileName(resp, downloadURL)

	result := &DownloadResult{
		Content:     content,
		ContentType: resp.Header.Get("Content-Type"),
		FileName:    fileName,
		Size:        int64(len(content)),
		URL:         downloadURL,
	}

	return result, nil
}

// normalizeURL converts various URL formats to direct download URLs
func (s *Service) normalizeURL(rawURL string) (string, error) {
	// Parse URL
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	// Convert sharing URLs to direct download URLs
	switch {
	case strings.Contains(parsedURL.Host, "drive.google.com"):
		return s.convertGoogleDriveURL(rawURL)
	case strings.Contains(parsedURL.Host, "dropbox.com"):
		return s.convertDropboxURL(rawURL)
	case strings.Contains(parsedURL.Host, "github.com"):
		return s.convertGitHubURL(rawURL)
	case strings.Contains(parsedURL.Host, "amazonaws.com") || strings.Contains(parsedURL.Host, "s3."):
		return rawURL, nil // S3 URLs are typically direct
	default:
		return rawURL, nil // Assume direct URL
	}
}

// convertGoogleDriveURL converts Google Drive sharing URLs to direct download
func (s *Service) convertGoogleDriveURL(shareURL string) (string, error) {
	// Pattern: https://drive.google.com/file/d/FILE_ID/view?usp=sharing
	// Convert to: https://drive.google.com/uc?export=download&id=FILE_ID
	
	fileIDRegex := regexp.MustCompile(`/file/d/([a-zA-Z0-9_-]+)`)
	matches := fileIDRegex.FindStringSubmatch(shareURL)
	
	if len(matches) < 2 {
		return "", fmt.Errorf("invalid Google Drive URL format")
	}
	
	fileID := matches[1]
	return fmt.Sprintf("https://drive.google.com/uc?export=download&id=%s", fileID), nil
}

// convertDropboxURL converts Dropbox sharing URLs to direct download
func (s *Service) convertDropboxURL(shareURL string) (string, error) {
	// Pattern: https://www.dropbox.com/s/TOKEN/filename?dl=0
	// Convert to: https://www.dropbox.com/s/TOKEN/filename?dl=1
	
	if strings.Contains(shareURL, "?dl=0") {
		return strings.Replace(shareURL, "?dl=0", "?dl=1", 1), nil
	} else if strings.Contains(shareURL, "&dl=0") {
		return strings.Replace(shareURL, "&dl=0", "&dl=1", 1), nil
	} else if !strings.Contains(shareURL, "dl=") {
		// Add dl=1 parameter
		separator := "?"
		if strings.Contains(shareURL, "?") {
			separator = "&"
		}
		return shareURL + separator + "dl=1", nil
	}
	
	return shareURL, nil
}

// convertGitHubURL converts GitHub URLs to raw content URLs
func (s *Service) convertGitHubURL(repoURL string) (string, error) {
	// Pattern: https://github.com/user/repo/blob/branch/path/file.zip
	// Convert to: https://raw.githubusercontent.com/user/repo/branch/path/file.zip
	
	if strings.Contains(repoURL, "/blob/") {
		rawURL := strings.Replace(repoURL, "github.com", "raw.githubusercontent.com", 1)
		rawURL = strings.Replace(rawURL, "/blob/", "/", 1)
		return rawURL, nil
	}
	
	return repoURL, nil
}

// validateURL performs security checks on the URL
func (s *Service) validateURL(downloadURL string) error {
	parsedURL, err := url.Parse(downloadURL)
	if err != nil {
		return err
	}

	// Check scheme
	if parsedURL.Scheme != "https" && parsedURL.Scheme != "http" {
		return fmt.Errorf("only HTTP and HTTPS URLs are allowed")
	}

	// Block localhost and private IPs
	host := parsedURL.Hostname()
	if s.isPrivateOrLocalhost(host) {
		return fmt.Errorf("private and localhost URLs are not allowed")
	}

	// Allow specific trusted domains
	trustedDomains := []string{
		"github.com",
		"raw.githubusercontent.com",
		"drive.google.com",
		"dropbox.com",
		"amazonaws.com",
		"s3.amazonaws.com",
		"storage.googleapis.com",
		"cdn.jsdelivr.net",
		"unpkg.com",
	}

	// Check if domain is trusted or if it's a subdomain of S3
	domainAllowed := false
	for _, trusted := range trustedDomains {
		if strings.HasSuffix(host, trusted) || host == trusted {
			domainAllowed = true
			break
		}
	}

	// Also allow S3 regional domains
	if strings.Contains(host, ".s3.") || strings.Contains(host, "s3-") {
		domainAllowed = true
	}

	if !domainAllowed {
		return fmt.Errorf("domain not in trusted list: %s", host)
	}

	return nil
}

// isPrivateOrLocalhost checks if the host is private or localhost
func (s *Service) isPrivateOrLocalhost(host string) bool {
	privateHosts := []string{
		"localhost",
		"127.0.0.1",
		"0.0.0.0",
		"::1",
	}

	for _, private := range privateHosts {
		if host == private {
			return true
		}
	}

	// Check for private IP ranges (simplified)
	if strings.HasPrefix(host, "10.") ||
		strings.HasPrefix(host, "192.168.") ||
		strings.HasPrefix(host, "172.") {
		return true
	}

	return false
}

// extractFileName extracts filename from response headers or URL
func (s *Service) extractFileName(resp *http.Response, downloadURL string) string {
	// Try Content-Disposition header first
	contentDisposition := resp.Header.Get("Content-Disposition")
	if contentDisposition != "" {
		// Parse filename from Content-Disposition
		filenameRegex := regexp.MustCompile(`filename[*]?=['"]?([^'";]+)['"]?`)
		matches := filenameRegex.FindStringSubmatch(contentDisposition)
		if len(matches) > 1 {
			return matches[1]
		}
	}

	// Extract from URL path
	parsedURL, err := url.Parse(downloadURL)
	if err == nil {
		path := parsedURL.Path
		if path != "" {
			parts := strings.Split(path, "/")
			if len(parts) > 0 {
				filename := parts[len(parts)-1]
				if filename != "" {
					return filename
				}
			}
		}
	}

	// Default filename
	return "template.zip"
}

// GetSupportedServices returns information about supported download services
func (s *Service) GetSupportedServices() map[string]string {
	return map[string]string{
		"Google Drive": "Share file publicly and provide the sharing URL",
		"Dropbox":      "Create a sharing link and provide the URL",
		"GitHub":       "Provide direct link to file in repository",
		"AWS S3":       "Provide direct URL to public S3 object",
		"Direct URLs":  "Any direct HTTP/HTTPS URL to a ZIP file",
	}
}