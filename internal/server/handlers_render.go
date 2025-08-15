package server

import (
	"log"
	"net/http"
	"strings"

	"github.com/gorilla/mux"
)

// handleRenderPage renders a specific page by slug
func (s *Server) handleRenderPage(w http.ResponseWriter, r *http.Request) {
	if s.template == nil {
		http.Error(w, "Template service not available", http.StatusInternalServerError)
		return
	}

	vars := mux.Vars(r)
	slug := vars["slug"]
	if slug == "" {
		http.Error(w, "Page slug is required", http.StatusBadRequest)
		return
	}

	// Get the page content
	content, err := s.content.GetContentBySlug(slug)
	if err != nil {
		log.Printf("Failed to get page content: %v", err)
		http.Error(w, "Page not found", http.StatusNotFound)
		return
	}

	// Only show published content to public (unless development mode)
	if !content.Published && s.config.Environment != "development" {
		http.Error(w, "Page not found", http.StatusNotFound)
		return
	}

	// Only render pages, not blogs
	if content.Type != "page" {
		http.Error(w, "Content is not a page", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.template.RenderPage(w, content); err != nil {
		log.Printf("Failed to render page: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

// handleRenderBlog renders a specific blog post by slug
func (s *Server) handleRenderBlog(w http.ResponseWriter, r *http.Request) {
	if s.template == nil {
		http.Error(w, "Template service not available", http.StatusInternalServerError)
		return
	}

	vars := mux.Vars(r)
	slug := vars["slug"]
	if slug == "" {
		http.Error(w, "Blog slug is required", http.StatusBadRequest)
		return
	}

	// Get the blog content
	content, err := s.content.GetContentBySlug(slug)
	if err != nil {
		log.Printf("Failed to get blog content: %v", err)
		http.Error(w, "Blog post not found", http.StatusNotFound)
		return
	}

	// Only show published content to public (unless development mode)
	if !content.Published && s.config.Environment != "development" {
		http.Error(w, "Blog post not found", http.StatusNotFound)
		return
	}

	// Only render blogs, not pages
	if content.Type != "blog" {
		http.Error(w, "Content is not a blog post", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.template.RenderBlog(w, content); err != nil {
		log.Printf("Failed to render blog: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

// handleDynamicRoute handles all dynamic content routes
func (s *Server) handleDynamicRoute(w http.ResponseWriter, r *http.Request) {
	if s.template == nil {
		http.Error(w, "Template service not available", http.StatusInternalServerError)
		return
	}

	path := r.URL.Path
	
	// Skip known routes that should be handled by specific handlers
	if path == "/blog" {
		http.NotFound(w, r)
		return
	}

	// Try to find content by route path
	content, err := s.content.GetContentByRoute(path)
	if err != nil {
		// If root path and no content found, try to get homepage
		if path == "/" {
			content, err = s.content.GetHomepage()
			if err != nil {
				http.Error(w, "Homepage not found", http.StatusNotFound)
				return
			}
		} else {
			// Try slug-based fallback for backward compatibility
			slug := strings.TrimPrefix(path, "/")
			if slug != "" {
				content, err = s.content.GetContentBySlug(slug)
				if err != nil {
					http.Error(w, "Page not found", http.StatusNotFound)
					return
				}
			} else {
				http.Error(w, "Page not found", http.StatusNotFound)
				return
			}
		}
	}

	// Only show published content to public (unless development mode)
	if !content.Published && s.config.Environment != "development" {
		http.Error(w, "Page not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	// Check if this is a listing page
	if content.IsListingPage {
		if err := s.template.RenderListingPage(w, content); err != nil {
			log.Printf("Failed to render listing page: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		return
	}

	// Determine template to use for regular content
	var templateName string
	if content.TemplateName != nil && *content.TemplateName != "" {
		// Use explicit template name from content
		templateName = *content.TemplateName
	} else {
		// Use template mapping based on content type
		switch content.Type {
		case "blog":
			templateName = "blog"
		case "page":
			if content.IsHomepage {
				templateName = "home"
			} else {
				templateName = "page"
			}
		default:
			templateName = "page"
		}
	}

	if err := s.template.RenderWithTemplate(w, content, templateName); err != nil {
		log.Printf("Failed to render content with template %s: %v", templateName, err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}