package server

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"github.com/rptony/quyil/internal/content"
)

// handleCreateContent creates new content
func (s *Server) handleCreateContent(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

// handleListContent lists content items with filtering
func (s *Server) handleListContent(w http.ResponseWriter, r *http.Request) {
	if s.content == nil {
		http.Error(w, "Content service not available", http.StatusInternalServerError)
		return
	}

	// Parse query parameters
	contentType := r.URL.Query().Get("type")
	categorySlug := r.URL.Query().Get("category")
	tagSlug := r.URL.Query().Get("tag")

	limit := 10 // default
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	offset := 0 // default
	if o := r.URL.Query().Get("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	// Build request
	published := true // Only show published content publicly
	req := content.ListContentRequest{
		Published:    &published,
		Limit:        limit,
		Offset:       offset,
		CategorySlug: categorySlug,
		TagSlug:      tagSlug,
	}

	// Parse multiple category/tag IDs if provided (comma-separated)
	if categoryIDs := r.URL.Query().Get("categories"); categoryIDs != "" {
		req.CategoryIDs = strings.Split(categoryIDs, ",")
	}
	if tagIDs := r.URL.Query().Get("tags"); tagIDs != "" {
		req.TagIDs = strings.Split(tagIDs, ",")
	}

	// Filter by type if specified
	switch contentType {
	case "page":
		req.Type = content.ContentTypePage
	case "blog":
		req.Type = content.ContentTypeBlog
	}

	// Get content
	contents, total, err := s.content.ListContent(req)
	if err != nil {
		log.Printf("Failed to list content: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Build response
	response := map[string]any{
		"data":   contents,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode response: %v", err)
	}
}

// handleGetContent retrieves content by ID
func (s *Server) handleGetContent(w http.ResponseWriter, r *http.Request) {
	if s.content == nil {
		http.Error(w, "Content service not available", http.StatusInternalServerError)
		return
	}

	vars := mux.Vars(r)
	id := vars["id"]
	if id == "" {
		http.Error(w, "Content ID is required", http.StatusBadRequest)
		return
	}

	// Get content by ID
	content, err := s.content.GetContentByID(id)
	if err != nil {
		log.Printf("Failed to get content: %v", err)
		http.Error(w, "Content not found", http.StatusNotFound)
		return
	}

	// Only show published content publicly (unless development mode)
	if !content.Published && s.config.Environment != "development" {
		http.Error(w, "Content not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(content); err != nil {
		log.Printf("Failed to encode response: %v", err)
	}
}

// handleUpdateContent updates existing content
func (s *Server) handleUpdateContent(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

// handleDeleteContent deletes content by ID
func (s *Server) handleDeleteContent(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

// handleSearch performs content search
func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	if s.content == nil {
		http.Error(w, "Content service not available", http.StatusInternalServerError)
		return
	}

	var req struct {
		Query         string   `json:"query"`
		Type          string   `json:"type,omitempty"`
		PublishedOnly bool     `json:"published_only"`
		Limit         int      `json:"limit,omitempty"`
		CategoryIDs   []string `json:"category_ids,omitempty"`
		CategorySlug  string   `json:"category_slug,omitempty"`
		TagIDs        []string `json:"tag_ids,omitempty"`
		TagSlug       string   `json:"tag_slug,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.Query == "" {
		http.Error(w, "Query is required", http.StatusBadRequest)
		return
	}

	// Set defaults
	if req.Limit <= 0 {
		req.Limit = 10
	}
	if req.Limit > 100 {
		req.Limit = 100
	}

	// Build search request
	searchReq := content.SearchContentRequest{
		Query:         req.Query,
		PublishedOnly: req.PublishedOnly,
		Limit:         req.Limit,
		CategoryIDs:   req.CategoryIDs,
		CategorySlug:  req.CategorySlug,
		TagIDs:        req.TagIDs,
		TagSlug:       req.TagSlug,
	}

	// Set content type
	switch req.Type {
	case "page":
		searchReq.Type = content.ContentTypePage
	case "blog":
		searchReq.Type = content.ContentTypeBlog
	default:
		// Leave empty for all content types
	}

	// Perform search
	results, err := s.content.SearchContentWithScores(searchReq)
	if err != nil {
		log.Printf("Failed to search content: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Build response
	response := map[string]any{
		"results": results,
		"query":   req.Query,
		"total":   len(results),
		"limit":   req.Limit,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode search response: %v", err)
	}
}