package server

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"github.com/rptony/quyil/internal/content"
	"github.com/rptony/quyil/internal/template"
)

// handleListBlogs lists blog posts with optional pagination
func (s *Server) handleListBlogs(w http.ResponseWriter, r *http.Request) {
	log.Printf("[BLOG] List blogs requested - Accept: %s", r.Header.Get("Accept"))
	
	if s.content == nil {
		http.Error(w, "Content service not available", http.StatusInternalServerError)
		return
	}

	// Parse query parameters
	limit := 10 // default
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 50 {
			limit = parsed
		}
	}

	offset := 0 // default
	if o := r.URL.Query().Get("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	// Build request for published blog posts only
	published := true
	req := content.ListContentRequest{
		Type:      content.ContentTypeBlog,
		Published: &published,
		Limit:     limit,
		Offset:    offset,
	}

	// Get blog posts
	blogs, total, err := s.content.ListContent(req)
	if err != nil {
		log.Printf("Failed to list blogs: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Check if this is an API request (JSON response) or browser request (HTML response)
	acceptHeader := r.Header.Get("Accept")
	formatParam := r.URL.Query().Get("format")
	
	// Return JSON for API requests (Accept: application/json or format=json)
	if strings.Contains(acceptHeader, "application/json") || formatParam == "json" {
		response := map[string]any{
			"data":   blogs,
			"total":  total,
			"limit":  limit,
			"offset": offset,
		}
		
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			log.Printf("Failed to encode response: %v", err)
		}
		return
	}
	
	// Return HTML for browser requests
	if s.template == nil {
		http.Error(w, "Template service not available", http.StatusInternalServerError)
		return
	}
	
	// Create virtual content for blog listing page
	virtualContent := &content.Content{
		ID:       "blog-listing",
		Title:    "Blog",
		Slug:     "blog",
		Type:     content.ContentTypePage,
		HTML:     "", // Empty so blog listing template shows blog posts instead
		Markdown: "Blog listing page",
	}
	
	// Convert blogs to BlogPostData for template
	blogPosts := make([]template.BlogPostData, len(blogs))
	for i, blog := range blogs {
		blogPosts[i] = template.BlogPostData{
			Content:     &blog,
			Snippet:     s.extractSnippet(blog.Markdown, 200),
			AuthorName:  "Author", // TODO: Get from user service
			ReadingTime: s.calculateReadingTime(blog.Markdown),
		}
	}
	
	// Determine if there's more content (pagination needed)
	hasPagination := total > offset+limit
	
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.template.RenderListingPageWithData(w, virtualContent, blogPosts, hasPagination); err != nil {
		log.Printf("Failed to render blog listing: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

// handleGetBlogBySlug retrieves a specific blog post by slug
func (s *Server) handleGetBlogBySlug(w http.ResponseWriter, r *http.Request) {
	if s.content == nil {
		http.Error(w, "Content service not available", http.StatusInternalServerError)
		return
	}

	vars := mux.Vars(r)
	slug := vars["slug"]
	if slug == "" {
		http.Error(w, "Blog slug is required", http.StatusBadRequest)
		return
	}

	// Get blog post by slug
	blog, err := s.content.GetContentBySlug(slug)
	if err != nil {
		log.Printf("Failed to get blog: %v", err)
		http.Error(w, "Blog not found", http.StatusNotFound)
		return
	}

	// Only show published blog posts publicly (unless development mode)
	if !blog.Published && s.config.Environment != "development" {
		http.Error(w, "Blog not found", http.StatusNotFound)
		return
	}

	// Ensure it's actually a blog post
	if blog.Type != "blog" {
		http.Error(w, "Blog not found", http.StatusNotFound)
		return
	}

	// Check if this is an API request (JSON response) or browser request (HTML response)
	acceptHeader := r.Header.Get("Accept")
	formatParam := r.URL.Query().Get("format")
	
	// Return JSON for API requests (Accept: application/json or format=json)
	if strings.Contains(acceptHeader, "application/json") || formatParam == "json" {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(blog); err != nil {
			log.Printf("Failed to encode response: %v", err)
		}
		return
	}
	
	// Return HTML for browser requests - delegate to the HTML renderer
	if s.template == nil {
		http.Error(w, "Template service not available", http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.template.RenderBlog(w, blog); err != nil {
		log.Printf("Failed to render blog: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}