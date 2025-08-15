package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/rptony/quyil/internal/mcp"
)

// MCPToolRequest represents an incoming MCP tool request
type MCPToolRequest struct {
	Arguments map[string]any `json:"arguments"`
}

// MCPToolResponse represents the response from an MCP tool
type MCPToolResponse struct {
	Content []MCPContent `json:"content"`
	IsError bool         `json:"isError,omitempty"`
}

// MCPContent represents content in an MCP response
type MCPContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
	JSON any    `json:"json,omitempty"`
}

// sendMCPError sends an error response in MCP format
func (s *Server) sendMCPError(w http.ResponseWriter, message string, err error) {
	errorMsg := message
	if err != nil {
		errorMsg = fmt.Sprintf("%s: %v", message, err)
	}

	response := MCPToolResponse{
		IsError: true,
		Content: []MCPContent{
			{
				Type: "text",
				Text: errorMsg,
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode MCP error response: %v", err)
	}
}

// extractSnippet creates a text snippet from markdown content
func (s *Server) extractSnippet(markdown string, maxLength int) string {
	// Simple snippet extraction - remove markdown formatting
	cleaned := strings.ReplaceAll(markdown, "#", "")
	cleaned = strings.ReplaceAll(cleaned, "*", "")
	cleaned = strings.ReplaceAll(cleaned, "_", "")
	cleaned = strings.ReplaceAll(cleaned, "`", "")
	cleaned = strings.TrimSpace(cleaned)

	if len(cleaned) > maxLength {
		if idx := strings.LastIndex(cleaned[:maxLength], " "); idx > maxLength/2 {
			return cleaned[:idx] + "..."
		}
		return cleaned[:maxLength] + "..."
	}
	return cleaned
}

// calculateReadingTime estimates reading time for markdown content
func (s *Server) calculateReadingTime(markdown string) int {
	wordsPerMinute := 225
	words := strings.Fields(markdown)
	wordCount := len(words)
	readingTime := wordCount / wordsPerMinute
	if readingTime == 0 {
		readingTime = 1
	}
	return readingTime
}

// getUpdatedFields extracts which fields are being updated in a user profile request
func getUpdatedFields(req mcp.UserProfileUpdateRequest) []string {
	var fields []string
	if req.FirstName != nil {
		fields = append(fields, "first_name")
	}
	if req.LastName != nil {
		fields = append(fields, "last_name")
	}
	if req.DisplayName != nil {
		fields = append(fields, "display_name")
	}
	if req.Bio != nil {
		fields = append(fields, "bio")
	}
	if req.WebsiteURL != nil {
		fields = append(fields, "website_url")
	}
	if req.AvatarURL != nil {
		fields = append(fields, "avatar_url")
	}
	if req.TwitterUsername != nil {
		fields = append(fields, "twitter_username")
	}
	if req.LinkedinURL != nil {
		fields = append(fields, "linkedin_url")
	}
	if req.GithubUsername != nil {
		fields = append(fields, "github_username")
	}
	return fields
}

// validateDirectoryPath validates a directory path to prevent security issues
func validateDirectoryPath(path string) error {
	// Prevent directory traversal
	if strings.Contains(path, "..") {
		return fmt.Errorf("directory path cannot contain '..'")
	}
	
	// Prevent absolute paths that could escape the application directory
	if filepath.IsAbs(path) {
		// Check if the absolute path is within the current working directory
		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("failed to get working directory: %w", err)
		}
		
		absPath, err := filepath.Abs(path)
		if err != nil {
			return fmt.Errorf("invalid path: %w", err)
		}
		
		// Ensure the path is within or relative to the working directory
		relPath, err := filepath.Rel(cwd, absPath)
		if err != nil || strings.HasPrefix(relPath, "..") {
			return fmt.Errorf("absolute path must be within the application directory")
		}
	}
	
	return nil
}

// validateTemplateDirectoryPath validates template directory path (allows absolute paths and relative paths with ..)
func validateTemplateDirectoryPath(path string) error {
	// Template directory can be relative or absolute - just ensure it's a valid path
	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}
	
	// Just make sure the resolved path exists or can be created
	if err := os.MkdirAll(absPath, 0755); err != nil {
		return fmt.Errorf("cannot create template directory: %w", err)
	}
	
	return nil
}