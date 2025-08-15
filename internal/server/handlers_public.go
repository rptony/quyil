package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/rptony/quyil/internal/content"
)

// handlePublicContentDiscovery routes public content discovery requests
func (s *Server) handlePublicContentDiscovery(w http.ResponseWriter, r *http.Request) {
	log.Printf("[PUBLIC] Content discovery requested from %s", r.RemoteAddr)
	
	var req MCPToolRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.sendMCPError(w, "Invalid request format", err)
		return
	}

	action, ok := req.Arguments["action"].(string)
	if !ok || action == "" {
		s.sendMCPError(w, "Action is required", nil)
		return
	}

	log.Printf("[PUBLIC] Action requested: %s", action)

	switch action {
	case "list_blogs":
		s.handlePublicListBlogs(w, req)
	case "get_blog":
		s.handlePublicGetBlog(w, req)
	case "get_page":
		s.handlePublicGetPage(w, req)
	case "browse_category":
		s.handlePublicBrowseCategory(w, req)
	case "browse_tag":
		s.handlePublicBrowseTag(w, req)
	default:
		s.sendMCPError(w, fmt.Sprintf("Unknown action: %s", action), nil)
	}
}

// handlePublicListBlogs lists published blog posts for public access
func (s *Server) handlePublicListBlogs(w http.ResponseWriter, req MCPToolRequest) {
	if s.content == nil {
		s.sendMCPError(w, "Content service not available", nil)
		return
	}

	limit := 10
	if l, ok := req.Arguments["limit"].(float64); ok {
		limit = int(l)
	}

	offset := 0
	if o, ok := req.Arguments["offset"].(float64); ok {
		offset = int(o)
	}

	// List published blog posts only
	published := true
	listReq := content.ListContentRequest{
		Type:      content.ContentTypeBlog,
		Published: &published,
		Limit:     limit,
		Offset:    offset,
	}

	blogs, total, err := s.content.ListContent(listReq)
	if err != nil {
		s.sendMCPError(w, "Failed to list blogs", err)
		return
	}

	response := MCPToolResponse{
		Content: []MCPContent{
			{
				Type: "text",
				Text: fmt.Sprintf("Found %d published blog posts", total),
			},
			{
				Type: "json",
				JSON: map[string]any{
					"blogs":  blogs,
					"total":  total,
					"limit":  limit,
					"offset": offset,
				},
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode public blog list response: %v", err)
	}
}

// handlePublicGetBlog gets a specific blog post by slug
func (s *Server) handlePublicGetBlog(w http.ResponseWriter, req MCPToolRequest) {
	if s.content == nil {
		s.sendMCPError(w, "Content service not available", nil)
		return
	}

	slug, ok := req.Arguments["slug"].(string)
	if !ok || slug == "" {
		s.sendMCPError(w, "Slug is required", nil)
		return
	}

	blog, err := s.content.GetContentBySlug(slug)
	if err != nil {
		s.sendMCPError(w, "Blog not found", err)
		return
	}

	// Only show published blog posts
	if !blog.Published {
		s.sendMCPError(w, "Blog not found", nil)
		return
	}

	// Ensure it's actually a blog post
	if blog.Type != "blog" {
		s.sendMCPError(w, "Content is not a blog post", nil)
		return
	}

	response := MCPToolResponse{
		Content: []MCPContent{
			{
				Type: "text",
				Text: fmt.Sprintf("Retrieved blog post: %s", blog.Title),
			},
			{
				Type: "json",
				JSON: blog,
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode public blog response: %v", err)
	}
}

// handlePublicGetPage gets a specific page by slug  
func (s *Server) handlePublicGetPage(w http.ResponseWriter, req MCPToolRequest) {
	if s.content == nil {
		s.sendMCPError(w, "Content service not available", nil)
		return
	}

	slug, ok := req.Arguments["slug"].(string)
	if !ok || slug == "" {
		s.sendMCPError(w, "Slug is required", nil)
		return
	}

	page, err := s.content.GetContentBySlug(slug)
	if err != nil {
		s.sendMCPError(w, "Page not found", err)
		return
	}

	// Only show published pages
	if !page.Published {
		s.sendMCPError(w, "Page not found", nil)
		return
	}

	// Ensure it's actually a page
	if page.Type != "page" {
		s.sendMCPError(w, "Content is not a page", nil)
		return
	}

	response := MCPToolResponse{
		Content: []MCPContent{
			{
				Type: "text",
				Text: fmt.Sprintf("Retrieved page: %s", page.Title),
			},
			{
				Type: "json",
				JSON: page,
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode public page response: %v", err)
	}
}

// handlePublicBrowseCategory browses content by category
func (s *Server) handlePublicBrowseCategory(w http.ResponseWriter, req MCPToolRequest) {
	if s.content == nil {
		s.sendMCPError(w, "Content service not available", nil)
		return
	}

	slug, ok := req.Arguments["slug"].(string)
	if !ok || slug == "" {
		s.sendMCPError(w, "Category slug is required", nil)
		return
	}

	limit := 10
	if l, ok := req.Arguments["limit"].(float64); ok {
		limit = int(l)
	}

	offset := 0
	if o, ok := req.Arguments["offset"].(float64); ok {
		offset = int(o)
	}

	// Get category
	category, err := s.content.GetCategoryBySlug(slug)
	if err != nil {
		s.sendMCPError(w, "Category not found", err)
		return
	}

	// Get content for this category
	published := true
	listReq := content.ListContentRequest{
		Published:    &published,
		CategorySlug: slug,
		Limit:        limit,
		Offset:       offset,
	}

	contents, total, err := s.content.ListContent(listReq)
	if err != nil {
		s.sendMCPError(w, "Failed to list content for category", err)
		return
	}

	response := MCPToolResponse{
		Content: []MCPContent{
			{
				Type: "text",
				Text: fmt.Sprintf("Found %d items in category '%s'", total, category.Name),
			},
			{
				Type: "json",
				JSON: map[string]any{
					"category": category,
					"content":  contents,
					"total":    total,
					"limit":    limit,
					"offset":   offset,
				},
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode public category response: %v", err)
	}
}

// handlePublicBrowseTag browses content by tag
func (s *Server) handlePublicBrowseTag(w http.ResponseWriter, req MCPToolRequest) {
	if s.content == nil {
		s.sendMCPError(w, "Content service not available", nil)
		return
	}

	slug, ok := req.Arguments["slug"].(string)
	if !ok || slug == "" {
		s.sendMCPError(w, "Tag slug is required", nil)
		return
	}

	limit := 10
	if l, ok := req.Arguments["limit"].(float64); ok {
		limit = int(l)
	}

	offset := 0
	if o, ok := req.Arguments["offset"].(float64); ok {
		offset = int(o)
	}

	// Get tag
	tag, err := s.content.GetTagBySlug(slug)
	if err != nil {
		s.sendMCPError(w, "Tag not found", err)
		return
	}

	// Get content for this tag
	published := true
	listReq := content.ListContentRequest{
		Published: &published,
		TagSlug:   slug,
		Limit:     limit,
		Offset:    offset,
	}

	contents, total, err := s.content.ListContent(listReq)
	if err != nil {
		s.sendMCPError(w, "Failed to list content for tag", err)
		return
	}

	response := MCPToolResponse{
		Content: []MCPContent{
			{
				Type: "text",
				Text: fmt.Sprintf("Found %d items tagged with '%s'", total, tag.Name),
			},
			{
				Type: "json",
				JSON: map[string]any{
					"tag":     tag,
					"content": contents,
					"total":   total,
					"limit":   limit,
					"offset":  offset,
				},
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode public tag response: %v", err)
	}
}