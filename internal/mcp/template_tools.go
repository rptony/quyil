package mcp

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/rptony/quyil/internal/template"
)

// UploadTemplateFile uploads a single template file
func (s *Service) UploadTemplateFile(req UploadTemplateFileRequest) error {
	// Validate file name
	if req.FileName == "" {
		return fmt.Errorf("file name is required")
	}

	// Clean the file path to prevent path traversal attacks
	cleanPath := filepath.Clean(req.FileName)
	if strings.Contains(cleanPath, "..") {
		return fmt.Errorf("invalid file path: %s", req.FileName)
	}

	// Decode content based on encoding
	var content []byte
	var err error

	switch req.Encoding {
	case "base64":
		content, err = base64.StdEncoding.DecodeString(req.Content)
		if err != nil {
			return fmt.Errorf("failed to decode base64 content: %w", err)
		}
	case "text", "":
		content = []byte(req.Content)
	default:
		return fmt.Errorf("unsupported encoding: %s", req.Encoding)
	}

	// Write file to template directory preserving directory structure
	templateDir := s.templateSvc.GetTemplateDir()
	filePath := filepath.Join(templateDir, cleanPath)
	fileDir := filepath.Dir(filePath)

	// Ensure directory exists
	if err := os.MkdirAll(fileDir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	if err := os.WriteFile(filePath, content, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	// Reload templates to include the new file
	if err := s.templateSvc.ReloadTemplates(); err != nil {
		return fmt.Errorf("failed to reload templates: %w", err)
	}

	return nil
}

// UploadTemplateZip uploads and extracts a template zip file
func (s *Service) UploadTemplateZip(req UploadTemplateZipRequest) ([]string, error) {
	var zipData []byte
	var err error

	switch req.Encoding {
	case "base64":
		if req.ZipData == "" {
			return nil, fmt.Errorf("zip_data is required for base64 encoding")
		}
		zipData, err = base64.StdEncoding.DecodeString(req.ZipData)
		if err != nil {
			return nil, fmt.Errorf("failed to decode base64 zip data: %w", err)
		}
	case "url":
		if req.DownloadURL == "" {
			return nil, fmt.Errorf("download_url is required for url encoding")
		}
		zipData, err = s.downloadFromURL(req.DownloadURL)
		if err != nil {
			return nil, fmt.Errorf("failed to download from URL: %w", err)
		}
	default:
		return nil, fmt.Errorf("unsupported encoding: %s (supported: base64, url)", req.Encoding)
	}

	// Create zip reader
	zipReader, err := zip.NewReader(bytes.NewReader(zipData), int64(len(zipData)))
	if err != nil {
		return nil, fmt.Errorf("failed to read zip file: %w", err)
	}

	// Ensure template directory exists
	templateDir := s.templateSvc.GetTemplateDir()
	if err := os.MkdirAll(templateDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create template directory: %w", err)
	}

	// If replace is true, clear existing templates
	if req.Replace {
		if err := s.clearTemplateDirectory(); err != nil {
			return nil, fmt.Errorf("failed to clear template directory: %w", err)
		}
	}

	var extractedFiles []string
	templateThemes := make(map[string]bool)

	// Extract files from zip preserving directory structure
	for _, file := range zipReader.File {
		// Skip directories themselves, but process their contents
		if file.FileInfo().IsDir() {
			continue
		}

		// Clean the file path to prevent path traversal attacks
		cleanPath := filepath.Clean(file.Name)
		if strings.Contains(cleanPath, "..") {
			return extractedFiles, fmt.Errorf("invalid file path in zip: %s", file.Name)
		}

		// Identify template theme from top-level directory
		pathParts := strings.Split(cleanPath, string(filepath.Separator))
		if len(pathParts) > 0 && pathParts[0] != "." {
			templateThemes[pathParts[0]] = true
		}

		// Open file in zip
		rc, err := file.Open()
		if err != nil {
			return extractedFiles, fmt.Errorf("failed to open file %s in zip: %w", file.Name, err)
		}

		// Read file content
		content, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return extractedFiles, fmt.Errorf("failed to read file %s: %w", file.Name, err)
		}

		// Create full file path preserving directory structure
		filePath := filepath.Join(templateDir, cleanPath)
		fileDir := filepath.Dir(filePath)

		// Create directory if it doesn't exist
		if err := os.MkdirAll(fileDir, 0755); err != nil {
			return extractedFiles, fmt.Errorf("failed to create directory %s: %w", fileDir, err)
		}

		// Write file
		if err := os.WriteFile(filePath, content, 0644); err != nil {
			return extractedFiles, fmt.Errorf("failed to write file %s: %w", cleanPath, err)
		}

		extractedFiles = append(extractedFiles, cleanPath)
	}

	// Log identified template themes
	if len(templateThemes) > 0 {
		themes := make([]string, 0, len(templateThemes))
		for theme := range templateThemes {
			themes = append(themes, theme)
		}
		fmt.Printf("Identified template themes: %v\n", themes)
	}

	// Reload templates
	if err := s.templateSvc.ReloadTemplates(); err != nil {
		return extractedFiles, fmt.Errorf("failed to reload templates: %w", err)
	}

	return extractedFiles, nil
}

// ListTemplateFiles returns information about all template files
func (s *Service) ListTemplateFiles() (*TemplateListResponse, error) {
	var templates []TemplateFileInfo
	templateThemes := make(map[string]int)
	fileTypeCount := make(map[string]int)

	// Walk through template directory
	templateDir := s.templateSvc.GetTemplateDir()
	err := filepath.WalkDir(templateDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip directories
		if d.IsDir() {
			return nil
		}

		// Get relative path from template directory
		relPath, err := filepath.Rel(templateDir, path)
		if err != nil {
			return err
		}

		// Skip hidden files
		if strings.HasPrefix(filepath.Base(path), ".") {
			return nil
		}

		// Get file info
		info, err := d.Info()
		if err != nil {
			return err
		}

		// Identify template theme from top-level directory
		pathParts := strings.Split(relPath, string(filepath.Separator))
		var theme string
		if len(pathParts) > 1 {
			theme = pathParts[0]
			templateThemes[theme]++
		}

		// Track file types
		ext := strings.ToLower(filepath.Ext(path))
		if ext != "" {
			fileTypeCount[ext]++
		}

		// Get template analysis info for HTML files
		var isBase, requiresNav bool
		if strings.HasSuffix(path, ".html") {
			templateInfo, exists := s.templateSvc.GetTemplateInfo(relPath)
			if exists {
				isBase = templateInfo.IsBaseTemplate
				requiresNav = templateInfo.RequiresNavigation
			}
		}

		fileInfo := TemplateFileInfo{
			Name:         filepath.Base(path),
			Path:         relPath,
			Size:         info.Size(),
			LastModified: info.ModTime().Format("2006-01-02 15:04:05"),
			IsBase:       isBase,
			RequiresNav:  requiresNav,
			Theme:        theme,
			FileType:     ext,
		}

		templates = append(templates, fileInfo)
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to list templates: %w", err)
	}

	// Get template analysis
	analysis := s.templateSvc.GetTemplateMap()

	// Count HTML templates
	htmlCount := 0
	for _, t := range templates {
		if strings.HasSuffix(t.Name, ".html") {
			htmlCount++
		}
	}

	response := &TemplateListResponse{
		Templates:     templates,
		Analysis:      analysis,
		TotalFiles:    len(templates),
		HTMLFiles:     htmlCount,
		BaseCount:     len(analysis.BaseTemplates),
		ContentCount:  len(analysis.ContentTemplates),
		Themes:        templateThemes,
		FileTypes:     fileTypeCount,
	}

	return response, nil
}

// DeleteTemplate deletes a template file
func (s *Service) DeleteTemplate(fileName string) error {
	if fileName == "" {
		return fmt.Errorf("file name is required")
	}

	if !strings.HasSuffix(fileName, ".html") {
		return fmt.Errorf("only .html files can be deleted")
	}

	filePath := filepath.Join(s.templateSvc.GetTemplateDir(), fileName)

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return fmt.Errorf("template file %s does not exist", fileName)
	}

	// Delete file
	if err := os.Remove(filePath); err != nil {
		return fmt.Errorf("failed to delete template file: %w", err)
	}

	// Reload templates
	if err := s.templateSvc.ReloadTemplates(); err != nil {
		return fmt.Errorf("failed to reload templates after deletion: %w", err)
	}

	return nil
}

// GetTemplateContent returns the content of a template file
func (s *Service) GetTemplateContent(fileName string) (string, error) {
	if fileName == "" {
		return "", fmt.Errorf("file name is required")
	}

	if !strings.HasSuffix(fileName, ".html") {
		return "", fmt.Errorf("only .html files are allowed")
	}

	filePath := filepath.Join(s.templateSvc.GetTemplateDir(), fileName)

	content, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("template file %s does not exist", fileName)
		}
		return "", fmt.Errorf("failed to read template file: %w", err)
	}

	return string(content), nil
}

// AnalyzeTemplateStructure re-analyzes template structure and returns results
func (s *Service) AnalyzeTemplateStructure() (*template.TemplateMap, error) {
	templateMap, err := s.templateSvc.AnalyzeTemplates()
	if err != nil {
		return nil, fmt.Errorf("failed to analyze templates: %w", err)
	}

	return templateMap, nil
}

// clearTemplateDirectory removes all files and directories from template directory
func (s *Service) clearTemplateDirectory() error {
	templateDir := s.templateSvc.GetTemplateDir()
	
	// Read directory contents
	entries, err := os.ReadDir(templateDir)
	if err != nil {
		return fmt.Errorf("failed to read template directory: %w", err)
	}

	// Remove all entries (files and directories)
	for _, entry := range entries {
		entryPath := filepath.Join(templateDir, entry.Name())
		
		// Skip hidden directories like .git
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		
		if entry.IsDir() {
			// Remove entire directory tree
			if err := os.RemoveAll(entryPath); err != nil {
				return fmt.Errorf("failed to remove directory %s: %w", entry.Name(), err)
			}
		} else {
			// Remove individual file
			if err := os.Remove(entryPath); err != nil {
				return fmt.Errorf("failed to remove file %s: %w", entry.Name(), err)
			}
		}
	}

	return nil
}

// BackupTemplates creates a backup of all template files as a zip
func (s *Service) BackupTemplates() ([]byte, error) {
	var buf bytes.Buffer
	zipWriter := zip.NewWriter(&buf)

	// Walk through template directory
	templateDir := s.templateSvc.GetTemplateDir()
	err := filepath.WalkDir(templateDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip directories
		if d.IsDir() {
			return nil
		}

		// Get relative path from template directory
		relPath, err := filepath.Rel(templateDir, path)
		if err != nil {
			return err
		}

		// Skip hidden files
		if strings.HasPrefix(filepath.Base(path), ".") {
			return nil
		}

		// Read file content
		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read file %s: %w", path, err)
		}

		// Add to zip preserving directory structure
		writer, err := zipWriter.Create(relPath)
		if err != nil {
			return fmt.Errorf("failed to create zip entry for %s: %w", relPath, err)
		}

		if _, err := writer.Write(content); err != nil {
			return fmt.Errorf("failed to write file %s to zip: %w", relPath, err)
		}

		return nil
	})

	if err != nil {
		zipWriter.Close()
		return nil, fmt.Errorf("failed to create backup: %w", err)
	}

	if err := zipWriter.Close(); err != nil {
		return nil, fmt.Errorf("failed to close zip writer: %w", err)
	}

	return buf.Bytes(), nil
}

// downloadFromURL downloads a file from a URL using the downloader service
func (s *Service) downloadFromURL(url string) ([]byte, error) {
	if s.downloader == nil {
		return nil, fmt.Errorf("downloader service not available")
	}
	
	result, err := s.downloader.DownloadFromURL(url)
	if err != nil {
		return nil, err
	}
	
	return result.Content, nil
}