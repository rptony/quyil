package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/rptony/quyil/internal/mcp"
)

// handleMCPMedia handles /api/mcp/tools/media with action-based routing
func (s *Server) handleMCPMedia(w http.ResponseWriter, r *http.Request) {
	var req MCPToolRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.sendMCPError(w, "Invalid request format", err)
		return
	}

	// Get user ID from request context (set by mcpAuthMiddleware)
	userID, ok := r.Context().Value("userID").(string)
	if !ok || userID == "" {
		s.sendMCPError(w, "User authentication required", nil)
		return
	}

	action, ok := req.Arguments["action"].(string)
	if !ok || action == "" {
		s.sendMCPError(w, "Action is required", nil)
		return
	}

	switch action {
	case "upload":
		s.handleMCPMediaUploadWithReq(w, req, userID)
	case "list":
		s.handleMCPMediaListWithReq(w, req)
	case "get":
		s.handleMCPMediaGetWithReq(w, req)
	case "update":
		s.handleMCPMediaUpdateWithReq(w, req)
	case "delete":
		s.handleMCPMediaDeleteWithReq(w, req)
	case "set_featured":
		s.handleMCPMediaSetFeaturedWithReq(w, req)
	default:
		s.sendMCPError(w, fmt.Sprintf("Unknown action: %s", action), nil)
	}
}

// handleMCPMediaUploadWithReq handles media upload requests
func (s *Server) handleMCPMediaUploadWithReq(w http.ResponseWriter, req MCPToolRequest, userID string) {
	// Extract arguments
	fileName, ok := req.Arguments["file_name"].(string)
	if !ok || fileName == "" {
		s.sendMCPError(w, "File name is required", nil)
		return
	}

	content, ok := req.Arguments["content"].(string)
	if !ok || content == "" {
		s.sendMCPError(w, "File content is required", nil)
		return
	}

	encoding := "base64"
	if enc, ok := req.Arguments["encoding"].(string); ok {
		encoding = enc
	}

	// Create upload request
	uploadReq := mcp.MediaUploadRequest{
		FileName:       fileName,
		Content:        content,
		Encoding:       encoding,
		GenerateThumbs: true, // Default to true
		OptimizeImage:  true, // Default to true
	}

	// Optional fields
	if altText, ok := req.Arguments["alt_text"].(string); ok {
		uploadReq.AltText = altText
	}
	if caption, ok := req.Arguments["caption"].(string); ok {
		uploadReq.Caption = caption
	}
	if genThumbs, ok := req.Arguments["generate_thumbnails"].(bool); ok {
		uploadReq.GenerateThumbs = genThumbs
	}
	if optimize, ok := req.Arguments["optimize_image"].(bool); ok {
		uploadReq.OptimizeImage = optimize
	}

	// Upload media
	mediaFile, err := s.mcp.UploadMedia(uploadReq, userID)
	if err != nil {
		s.sendMCPError(w, "Failed to upload media", err)
		return
	}

	response := MCPToolResponse{
		Content: []MCPContent{
			{
				Type: "text",
				Text: fmt.Sprintf("Successfully uploaded %s", mediaFile.OriginalName),
			},
			{
				Type: "json",
				JSON: map[string]any{
					"id":           mediaFile.ID,
					"original_name": mediaFile.OriginalName,
					"file_name":    mediaFile.FileName,
					"url":          mediaFile.URL,
					"media_type":   string(mediaFile.MediaType),
					"mime_type":    mediaFile.MimeType,
					"file_size":    mediaFile.FileSize,
					"width":        mediaFile.Width,
					"height":       mediaFile.Height,
					"alt_text":     mediaFile.AltText,
					"caption":      mediaFile.Caption,
					"thumbnails":   mediaFile.Thumbnails,
					"status":       "uploaded",
				},
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode MCP response: %v", err)
	}
}

// handleMCPMediaSetFeaturedWithReq handles setting featured image for content
func (s *Server) handleMCPMediaSetFeaturedWithReq(w http.ResponseWriter, req MCPToolRequest) {
	contentID, ok := req.Arguments["content_id"].(string)
	if !ok || contentID == "" {
		s.sendMCPError(w, "Content ID is required", nil)
		return
	}

	// Media ID is optional - if empty, it removes the featured image
	var mediaID string
	if mid, ok := req.Arguments["media_id"].(string); ok {
		mediaID = mid
	}
	
	// Media URL is an alternative to media ID
	var mediaURL string
	if murl, ok := req.Arguments["media_url"].(string); ok {
		mediaURL = murl
	}

	// Optional media metadata updates
	var altText, caption, seoFilename string
	if alt, ok := req.Arguments["alt_text"].(string); ok {
		altText = alt
	}
	if cap, ok := req.Arguments["caption"].(string); ok {
		caption = cap
	}
	if seo, ok := req.Arguments["seo_filename"].(string); ok {
		seoFilename = seo
	}

	// Set featured image with optional metadata updates
	setReq := mcp.ContentFeaturedImageRequest{
		ContentID:   contentID,
		MediaID:     mediaID,
		MediaURL:    mediaURL,
		AltText:     altText,
		Caption:     caption,
		SEOFilename: seoFilename,
	}

	if err := s.mcp.SetContentFeaturedImage(setReq); err != nil {
		s.sendMCPError(w, "Failed to set featured image", err)
		return
	}

	var message string
	var updates []string
	
	if mediaID == "" && mediaURL == "" {
		message = "Featured image removed from content"
	} else {
		updates = append(updates, "featured image set")
		
		if altText != "" {
			updates = append(updates, "alt text updated")
		}
		if caption != "" {
			updates = append(updates, "caption updated")
		}
		if seoFilename != "" {
			updates = append(updates, "filename updated")
		}
		
		if len(updates) == 1 {
			message = "Featured image set for content"
		} else {
			message = fmt.Sprintf("Content updated: %s", strings.Join(updates, ", "))
		}
	}

	response := MCPToolResponse{
		Content: []MCPContent{
			{
				Type: "text",
				Text: message,
			},
			{
				Type: "json",
				JSON: map[string]any{
					"content_id": contentID,
					"media_id":   mediaID,
					"status":     "updated",
				},
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode MCP response: %v", err)
	}
}

// handleMCPMediaListWithReq handles listing media files
func (s *Server) handleMCPMediaListWithReq(w http.ResponseWriter, req MCPToolRequest) {
	// Create list request
	listReq := mcp.MediaListRequest{
		Limit:  20, // Default
		Offset: 0,  // Default
	}

	// Optional parameters
	if mediaType, ok := req.Arguments["media_type"].(string); ok {
		listReq.MediaType = mediaType
	}
	if limit, ok := req.Arguments["limit"].(float64); ok {
		listReq.Limit = int(limit)
	}
	if offset, ok := req.Arguments["offset"].(float64); ok {
		listReq.Offset = int(offset)
	}
	if search, ok := req.Arguments["search"].(string); ok {
		listReq.Search = search
	}

	// List media
	mediaFiles, err := s.mcp.ListMedia(listReq)
	if err != nil {
		s.sendMCPError(w, "Failed to list media", err)
		return
	}

	response := MCPToolResponse{
		Content: []MCPContent{
			{
				Type: "text",
				Text: fmt.Sprintf("Found %d media files", len(mediaFiles)),
			},
			{
				Type: "json",
				JSON: map[string]any{
					"media_files": mediaFiles,
					"count":       len(mediaFiles),
					"filters":     listReq,
				},
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode MCP response: %v", err)
	}
}

// handleMCPMediaGetWithReq handles getting a specific media file
func (s *Server) handleMCPMediaGetWithReq(w http.ResponseWriter, req MCPToolRequest) {
	mediaID, ok := req.Arguments["media_id"].(string)
	if !ok || mediaID == "" {
		s.sendMCPError(w, "Media ID is required", nil)
		return
	}

	// Get media
	mediaFile, err := s.mcp.GetMedia(mediaID)
	if err != nil {
		s.sendMCPError(w, "Failed to get media", err)
		return
	}

	response := MCPToolResponse{
		Content: []MCPContent{
			{
				Type: "text",
				Text: fmt.Sprintf("Media file: %s", mediaFile.OriginalName),
			},
			{
				Type: "json",
				JSON: mediaFile,
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode MCP response: %v", err)
	}
}

// handleMCPMediaUpdateWithReq handles updating media metadata
func (s *Server) handleMCPMediaUpdateWithReq(w http.ResponseWriter, req MCPToolRequest) {
	mediaID, ok := req.Arguments["media_id"].(string)
	if !ok || mediaID == "" {
		s.sendMCPError(w, "Media ID is required", nil)
		return
	}

	// Create update request
	updateReq := mcp.MediaUpdateRequest{
		ID: mediaID,
	}

	// Optional fields
	if altText, ok := req.Arguments["alt_text"].(string); ok {
		updateReq.AltText = altText
	}
	if caption, ok := req.Arguments["caption"].(string); ok {
		updateReq.Caption = caption
	}
	if seoFilename, ok := req.Arguments["seo_filename"].(string); ok {
		updateReq.SEOFilename = seoFilename
	}

	// Update media
	mediaFile, err := s.mcp.UpdateMedia(updateReq)
	if err != nil {
		s.sendMCPError(w, "Failed to update media", err)
		return
	}

	response := MCPToolResponse{
		Content: []MCPContent{
			{
				Type: "text",
				Text: fmt.Sprintf("Successfully updated %s", mediaFile.OriginalName),
			},
			{
				Type: "json",
				JSON: mediaFile,
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode MCP response: %v", err)
	}
}

// handleMCPMediaDeleteWithReq handles deleting media files
func (s *Server) handleMCPMediaDeleteWithReq(w http.ResponseWriter, req MCPToolRequest) {
	mediaID, ok := req.Arguments["media_id"].(string)
	if !ok || mediaID == "" {
		s.sendMCPError(w, "Media ID is required", nil)
		return
	}

	// TODO: Implement media deletion
	s.sendMCPError(w, "Media deletion not yet implemented", nil)
}