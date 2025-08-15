package server

import (
	"encoding/xml"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/rptony/quyil/internal/sitemap"
)

// handleSitemap generates and serves the main sitemap.xml
func (s *Server) handleSitemap(w http.ResponseWriter, r *http.Request) {
	// Check if we should use sitemap index
	useIndex, err := s.sitemap.ShouldUseSitemapIndex()
	if err != nil {
		log.Printf("Failed to determine sitemap strategy: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/xml")

	if useIndex {
		// Generate sitemap index
		sitemapIndex, err := s.sitemap.GenerateSitemapIndex()
		if err != nil {
			log.Printf("Failed to generate sitemap index: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		// Write XML header and sitemap index
		w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>` + "\n"))
		if err := xml.NewEncoder(w).Encode(sitemapIndex); err != nil {
			log.Printf("Failed to encode sitemap index: %v", err)
		}
	} else {
		// Generate single sitemap
		urlSet, err := s.sitemap.GenerateMainSitemap()
		if err != nil {
			log.Printf("Failed to generate main sitemap: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		// Write XML header and sitemap
		w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>` + "\n"))
		if err := xml.NewEncoder(w).Encode(urlSet); err != nil {
			log.Printf("Failed to encode sitemap: %v", err)
		}
	}
}

// handleSitemapByType generates and serves type-specific sitemaps
func (s *Server) handleSitemapByType(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sitemapType := vars["type"]

	var urlSet *sitemap.URLSet
	var err error

	switch sitemapType {
	case "blog":
		urlSet, err = s.sitemap.GenerateBlogSitemap()
	case "pages":
		urlSet, err = s.sitemap.GeneratePageSitemap()
	default:
		http.Error(w, "Invalid sitemap type", http.StatusNotFound)
		return
	}

	if err != nil {
		log.Printf("Failed to generate %s sitemap: %v", sitemapType, err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/xml")
	w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>` + "\n"))
	if err := xml.NewEncoder(w).Encode(urlSet); err != nil {
		log.Printf("Failed to encode %s sitemap: %v", sitemapType, err)
	}
}

// handleRobotsTxt generates and serves robots.txt
func (s *Server) handleRobotsTxt(w http.ResponseWriter, r *http.Request) {
	// Get custom robots.txt rules from settings
	robotsRules, err := s.settings.Get("robots_txt_rules")
	if err != nil {
		log.Printf("Failed to get robots.txt rules: %v", err)
		// Continue with defaults
	}

	w.Header().Set("Content-Type", "text/plain")

	// Write default robots.txt
	robotsContent := "User-agent: *\n"

	if robotsRules != "" {
		// Add custom rules
		robotsContent += robotsRules + "\n"
	} else {
		// Default rules
		robotsContent += "Allow: /\n"
		robotsContent += "Disallow: /api/\n"
		robotsContent += "Disallow: /admin/\n"
	}

	// Add sitemap reference
	robotsContent += fmt.Sprintf("\nSitemap: %s/sitemap.xml\n", s.config.MCP.BaseURL)

	w.Write([]byte(robotsContent))
}

// ===== RSS FEED HANDLERS =====

// handleFeed generates and serves the main RSS feed
func (s *Server) handleFeed(w http.ResponseWriter, r *http.Request) {
	// Get site title and description
	siteTitle := s.config.Site.Title
	if siteTitle == "" {
		siteTitle = "My Website"
	}
	siteDescription := s.config.Site.Description
	if siteDescription == "" {
		siteDescription = "Content from " + siteTitle
	}

	// Generate the main feed
	rssFeed, err := s.feed.GenerateMainFeed(siteTitle, siteDescription)
	if err != nil {
		log.Printf("Failed to generate main feed: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>` + "\n"))
	if err := xml.NewEncoder(w).Encode(rssFeed); err != nil {
		log.Printf("Failed to encode RSS feed: %v", err)
	}
}

// handleBlogFeed generates and serves the blog-specific RSS feed
func (s *Server) handleBlogFeed(w http.ResponseWriter, r *http.Request) {
	// Get site title and description
	siteTitle := s.config.Site.Title
	if siteTitle == "" {
		siteTitle = "My Website"
	}
	siteDescription := s.config.Site.Description
	if siteDescription == "" {
		siteDescription = "Blog posts from " + siteTitle
	}

	// Generate the blog feed
	rssFeed, err := s.feed.GenerateBlogFeed(siteTitle, siteDescription)
	if err != nil {
		log.Printf("Failed to generate blog feed: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>` + "\n"))
	if err := xml.NewEncoder(w).Encode(rssFeed); err != nil {
		log.Printf("Failed to encode blog RSS feed: %v", err)
	}
}

// handleCategoryFeed generates and serves a category-specific RSS feed
func (s *Server) handleCategoryFeed(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	categorySlug := vars["slug"]

	// Get category details
	category, err := s.content.GetCategoryBySlug(categorySlug)
	if err != nil {
		log.Printf("Category not found: %s", categorySlug)
		http.Error(w, "Category not found", http.StatusNotFound)
		return
	}

	// Get site title
	siteTitle := s.config.Site.Title
	if siteTitle == "" {
		siteTitle = "My Website"
	}

	// Generate the category feed
	rssFeed, err := s.feed.GenerateCategoryFeed(categorySlug, category.Name, siteTitle)
	if err != nil {
		log.Printf("Failed to generate category feed: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>` + "\n"))
	if err := xml.NewEncoder(w).Encode(rssFeed); err != nil {
		log.Printf("Failed to encode category RSS feed: %v", err)
	}
}