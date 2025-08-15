package server

import (
	"encoding/json"
	"net/http"
)

// setupRoutes configures all HTTP routes for the server
func (s *Server) setupRoutes() {
	s.router.Use(s.loggingMiddleware)
	s.router.Use(s.corsMiddleware)

	// Static files
	s.router.PathPrefix("/static/").Handler(s.staticFileHandler())
	
	// Media files
	s.router.PathPrefix("/media/").Handler(
		http.StripPrefix("/media/", http.FileServer(http.Dir("media"))),
	)

	// MCP manifest
	s.router.HandleFunc("/.well-known/mcp.json", s.handleMCPManifest).Methods("GET")

	// SEO and Discovery routes
	s.router.HandleFunc("/sitemap.xml", s.handleSitemap).Methods("GET")
	s.router.HandleFunc("/sitemap-{type}.xml", s.handleSitemapByType).Methods("GET")
	s.router.HandleFunc("/robots.txt", s.handleRobotsTxt).Methods("GET")
	s.router.HandleFunc("/feed.xml", s.handleFeed).Methods("GET")
	s.router.HandleFunc("/blog/feed.xml", s.handleBlogFeed).Methods("GET")
	s.router.HandleFunc("/category/{slug}/feed.xml", s.handleCategoryFeed).Methods("GET")

	// API routes
	api := s.router.PathPrefix("/api").Subrouter()
	api.Use(s.jsonMiddleware)

	// Auth endpoints
	api.HandleFunc("/auth/login", s.handleLogin).Methods("POST")
	api.HandleFunc("/auth/logout", s.handleLogout).Methods("POST")
	api.HandleFunc("/auth/2fa/setup", s.auth.RequireAuth(s.handle2FASetup)).Methods("POST")
	api.HandleFunc("/auth/2fa/verify", s.handle2FAVerify).Methods("POST")

	// Public content discovery endpoints (at root level)
	s.router.HandleFunc("/content", s.handleListContent).Methods("GET")
	s.router.HandleFunc("/content/{id}", s.handleGetContent).Methods("GET")
	s.router.HandleFunc("/blog", s.handleListBlogs).Methods("GET")
	s.router.HandleFunc("/blog/{slug}", s.handleGetBlogBySlug).Methods("GET")
	
	// Debug endpoint
	s.router.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status": "ok",
			"message": "Test endpoint working",
			"path": r.URL.Path,
		})
	}).Methods("GET")

	// Category and tag browse pages
	s.router.HandleFunc("/category/{slug}", s.handleCategoryBrowse).Methods("GET")
	s.router.HandleFunc("/tag/{slug}", s.handleTagBrowse).Methods("GET")

	// Private content management endpoints (under /api)
	api.HandleFunc("/content", s.auth.RequireAuth(s.handleCreateContent)).Methods("POST")
	api.HandleFunc("/content/{id}", s.auth.RequireAuth(s.handleUpdateContent)).Methods("PUT")
	api.HandleFunc("/content/{id}", s.auth.RequireAuth(s.handleDeleteContent)).Methods("DELETE")

	// Category management endpoints (under /api)
	api.HandleFunc("/categories", s.handleListCategories).Methods("GET")   // Public listing
	api.HandleFunc("/categories/{id}", s.handleGetCategory).Methods("GET") // Public get
	api.HandleFunc("/categories", s.auth.RequireAuth(s.handleCreateCategory)).Methods("POST")
	api.HandleFunc("/categories/{id}", s.auth.RequireAuth(s.handleUpdateCategory)).Methods("PUT")
	api.HandleFunc("/categories/{id}", s.auth.RequireAuth(s.handleDeleteCategory)).Methods("DELETE")

	// Tag management endpoints (under /api)
	api.HandleFunc("/tags", s.handleListTags).Methods("GET")    // Public listing
	api.HandleFunc("/tags/{id}", s.handleGetTag).Methods("GET") // Public get
	api.HandleFunc("/tags", s.auth.RequireAuth(s.handleCreateTag)).Methods("POST")
	api.HandleFunc("/tags/{id}", s.auth.RequireAuth(s.handleUpdateTag)).Methods("PUT")
	api.HandleFunc("/tags/{id}", s.auth.RequireAuth(s.handleDeleteTag)).Methods("DELETE")

	// Search endpoint
	api.HandleFunc("/search", s.handleSearch).Methods("POST")

	// Notifications stub endpoint (to reduce log noise from external tools)
	api.HandleFunc("/notifications", s.handleNotifications).Methods("GET", "POST")

	// Public content discovery endpoint (no authentication required)
	api.HandleFunc("/public/content", s.handlePublicContentDiscovery).Methods("POST")

	// Template upload endpoint (authentication required)
	api.HandleFunc("/upload-template", s.auth.RequireAuth(s.handleTemplateUpload)).Methods("POST")
	
	// Template management endpoints (authentication required)
	api.HandleFunc("/templates/active", s.auth.RequireAuth(s.handleGetActiveTemplate)).Methods("GET")
	api.HandleFunc("/templates/active", s.auth.RequireAuth(s.handleSetActiveTemplate)).Methods("PUT")
	api.HandleFunc("/templates/mappings", s.auth.RequireAuth(s.handleGetTemplateMappings)).Methods("GET")
	api.HandleFunc("/templates/mappings", s.auth.RequireAuth(s.handleSetTemplateMappings)).Methods("PUT")
	api.HandleFunc("/templates/reload", s.auth.RequireAuth(s.handleReloadTemplates)).Methods("POST")
	
	// Base URL management endpoints (authentication required)
	api.HandleFunc("/base-url", s.auth.RequireAuth(s.handleGetBaseURL)).Methods("GET")
	api.HandleFunc("/base-url", s.auth.RequireAuth(s.handleSetBaseURL)).Methods("PUT")
	
	// Media upload endpoint (authentication required)
	api.HandleFunc("/media/upload", s.handleMediaUpload).Methods("POST")

	// MCP tool execution endpoints (with authentication)
	mcpAPI := api.PathPrefix("/mcp/tools").Subrouter()
	mcpAPI.Use(s.mcpAuthMiddleware)

	// Consolidated MCP endpoints matching the manifest
	mcpAPI.HandleFunc("/content", s.handleMCPContent).Methods("POST")
	mcpAPI.HandleFunc("/content.navigation", s.handleMCPContentNavigation).Methods("POST")
	mcpAPI.HandleFunc("/content.taxonomy", s.handleMCPContentTaxonomy).Methods("POST")
	mcpAPI.HandleFunc("/template", s.handleMCPTemplate).Methods("POST")
	mcpAPI.HandleFunc("/category", s.handleMCPCategory).Methods("POST")
	mcpAPI.HandleFunc("/tag", s.handleMCPTag).Methods("POST")
	mcpAPI.HandleFunc("/media", s.handleMCPMedia).Methods("POST")
	mcpAPI.HandleFunc("/settings", s.handleMCPSettings).Methods("POST")
	mcpAPI.HandleFunc("/seo", s.handleMCPSEO).Methods("POST")
	mcpAPI.HandleFunc("/user", s.handleMCPUser).Methods("POST")

	// Health check (must come before catch-all)
	s.router.HandleFunc("/health", s.handleHealth).Methods("GET")

	// HTML rendering - Dynamic routes (must be last to avoid conflicts)
	s.router.HandleFunc("/page/{slug}", s.handleRenderPage).Methods("GET")
	s.router.HandleFunc("/blog/{slug}", s.handleRenderBlog).Methods("GET")

	// Catch-all dynamic route handler (must be absolutely last)
	s.router.PathPrefix("/").HandlerFunc(s.handleDynamicRoute).Methods("GET")
}