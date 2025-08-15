package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/rptony/quyil/internal/content"
	"github.com/rptony/quyil/internal/template"
)

// handleCategoryBrowse handles browsing content by category
func (s *Server) handleCategoryBrowse(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	slug := vars["slug"]

	if slug == "" {
		http.Error(w, "Category slug is required", http.StatusBadRequest)
		return
	}

	// Get the category
	category, err := s.content.GetCategoryBySlug(slug)
	if err != nil {
		http.Error(w, "Category not found", http.StatusNotFound)
		return
	}

	// Parse query parameters for pagination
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

	// Get content for this category
	published := true
	req := content.ListContentRequest{
		Published:    &published,
		CategorySlug: slug,
		Limit:        limit,
		Offset:       offset,
	}

	contents, total, err := s.content.ListContent(req)
	if err != nil {
		log.Printf("Failed to list content for category %s: %v", slug, err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Check if this is an API request (JSON response)
	if r.Header.Get("Accept") == "application/json" || r.URL.Query().Get("format") == "json" {
		response := map[string]any{
			"category": category,
			"content":  contents,
			"total":    total,
			"limit":    limit,
			"offset":   offset,
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			log.Printf("Failed to encode category browse response: %v", err)
		}
		return
	}

	// Render HTML page
	if s.template == nil {
		http.Error(w, "Template service not available", http.StatusInternalServerError)
		return
	}

	// Create a virtual content item for the category page
	virtualContent := &content.Content{
		ID:       category.ID,
		Title:    category.Name,
		Slug:     category.Slug,
		Type:     content.ContentTypePage,
		HTML:     fmt.Sprintf("<p>%s</p>", *category.Description),
		Markdown: fmt.Sprintf("%s", *category.Description),
	}

	// Convert contents to BlogPostData for template
	blogPosts := make([]template.BlogPostData, len(contents))
	for i, c := range contents {
		blogPosts[i] = template.BlogPostData{
			Content:     &c,
			Snippet:     s.extractSnippet(c.Markdown, 200),
			AuthorName:  "Author", // TODO: Get from user service
			ReadingTime: s.calculateReadingTime(c.Markdown),
		}
	}

	// Build page data
	pageData := template.PageData{
		Site: template.SiteData{
			Title:       s.config.Site.Title,
			Description: s.config.Site.Description,
			BaseURL:     "", // TODO: Add BaseURL to config if needed
		},
		Content:       virtualContent,
		BlogPosts:     blogPosts,
		HasPagination: total > limit,
		Meta: template.MetaData{
			Title:       fmt.Sprintf("%s | %s", category.Name, s.config.Site.Title),
			Description: fmt.Sprintf("Browse content in %s category", category.Name),
		},
	}
	_ = pageData // Use pageData if needed for template rendering

	// Use category-list template if available, otherwise fall back to blog-list
	templateName := "category-list"
	if _, exists := s.template.GetTemplateInfo(templateName); !exists {
		templateName = "blog-list"
	}

	if err := s.template.RenderWithTemplate(w, virtualContent, templateName); err != nil {
		log.Printf("Failed to render category page: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

// handleTagBrowse handles browsing content by tag
func (s *Server) handleTagBrowse(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	slug := vars["slug"]

	if slug == "" {
		http.Error(w, "Tag slug is required", http.StatusBadRequest)
		return
	}

	// Get the tag
	tag, err := s.content.GetTagBySlug(slug)
	if err != nil {
		http.Error(w, "Tag not found", http.StatusNotFound)
		return
	}

	// Parse query parameters for pagination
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

	// Get content for this tag
	published := true
	req := content.ListContentRequest{
		Published: &published,
		TagSlug:   slug,
		Limit:     limit,
		Offset:    offset,
	}

	contents, total, err := s.content.ListContent(req)
	if err != nil {
		log.Printf("Failed to list content for tag %s: %v", slug, err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Check if this is an API request (JSON response)
	if r.Header.Get("Accept") == "application/json" || r.URL.Query().Get("format") == "json" {
		response := map[string]any{
			"tag":     tag,
			"content": contents,
			"total":   total,
			"limit":   limit,
			"offset":  offset,
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			log.Printf("Failed to encode tag browse response: %v", err)
		}
		return
	}

	// Render HTML page
	if s.template == nil {
		http.Error(w, "Template service not available", http.StatusInternalServerError)
		return
	}

	// Create a virtual content item for the tag page
	virtualContent := &content.Content{
		ID:       tag.ID,
		Title:    fmt.Sprintf("#%s", tag.Name),
		Slug:     tag.Slug,
		Type:     content.ContentTypePage,
		HTML:     fmt.Sprintf("<p>%s</p>", *tag.Description),
		Markdown: fmt.Sprintf("%s", *tag.Description),
	}

	// Convert contents to BlogPostData for template
	blogPosts := make([]template.BlogPostData, len(contents))
	for i, c := range contents {
		blogPosts[i] = template.BlogPostData{
			Content:     &c,
			Snippet:     s.extractSnippet(c.Markdown, 200),
			AuthorName:  "Author", // TODO: Get from user service
			ReadingTime: s.calculateReadingTime(c.Markdown),
		}
	}

	// Build page data
	pageData := template.PageData{
		Site: template.SiteData{
			Title:       s.config.Site.Title,
			Description: s.config.Site.Description,
			BaseURL:     "", // TODO: Add BaseURL to config if needed
		},
		Content:       virtualContent,
		BlogPosts:     blogPosts,
		HasPagination: total > limit,
		Meta: template.MetaData{
			Title:       fmt.Sprintf("#%s | %s", tag.Name, s.config.Site.Title),
			Description: fmt.Sprintf("Browse content tagged with %s", tag.Name),
		},
	}
	_ = pageData // Use pageData if needed for template rendering

	// Use tag-list template if available, otherwise fall back to blog-list
	templateName := "tag-list"
	if _, exists := s.template.GetTemplateInfo(templateName); !exists {
		templateName = "blog-list"
	}

	if err := s.template.RenderWithTemplate(w, virtualContent, templateName); err != nil {
		log.Printf("Failed to render tag page: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}