package server

import (
	"context"
	"crypto/tls"
	"database/sql"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gorilla/mux"
	"github.com/rptony/quyil/internal/auth"
	"github.com/rptony/quyil/internal/config"
	"github.com/rptony/quyil/internal/content"
	"github.com/rptony/quyil/internal/embedding"
	"github.com/rptony/quyil/internal/feed"
	"github.com/rptony/quyil/internal/mcp"
	"github.com/rptony/quyil/internal/media"
	"github.com/rptony/quyil/internal/schema"
	"github.com/rptony/quyil/internal/settings"
	"github.com/rptony/quyil/internal/sitemap"
	"github.com/rptony/quyil/internal/template"
	"golang.org/x/crypto/acme/autocert"
)

type Server struct {
	config     *config.Config
	db         *sql.DB
	router     *mux.Router
	auth       *auth.Service
	content    *content.Service
	mcp        *mcp.Service
	template   *template.Service
	media      *media.Service
	settings   *settings.Service
	sitemap    *sitemap.Service
	feed       *feed.Service
	schema     *schema.Service
	httpServer *http.Server
	tlsServer  *http.Server
}

func New(cfg *config.Config, db *sql.DB) (*Server, error) {
	// Validate directory paths for security (allow absolute paths for template dir since it can be user-specified)
	if err := validateTemplateDirectoryPath(cfg.TemplateDir); err != nil {
		log.Fatalf("Invalid template directory path: %v", err)
	}
	if err := validateDirectoryPath(cfg.MediaDir); err != nil {
		log.Fatalf("Invalid media directory path: %v", err)
	}
	if err := validateDirectoryPath(cfg.StaticDir); err != nil {
		log.Fatalf("Invalid static directory path: %v", err)
	}

	// Ensure required directories exist
	requiredDirs := []string{
		cfg.TemplateDir,
		cfg.MediaDir,
		cfg.StaticDir,
		filepath.Join(cfg.MediaDir, "image"),
		filepath.Join(cfg.MediaDir, "video"),
		filepath.Join(cfg.MediaDir, "document"),
		filepath.Join(cfg.MediaDir, "audio"),
	}
	
	for _, dir := range requiredDirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Printf("Warning: Failed to create directory %s: %v", dir, err)
		}
	}

	// Check if templates exist directly in the specified directory or recursively in subdirectories
	directTemplateFiles, _ := filepath.Glob(filepath.Join(cfg.TemplateDir, "*.html"))
	
	// If no direct templates, search recursively for any HTML files
	var recursiveTemplateFiles []string
	if len(directTemplateFiles) == 0 {
		err := filepath.WalkDir(cfg.TemplateDir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil // Skip errors, continue walking
			}
			if !d.IsDir() && strings.HasSuffix(strings.ToLower(d.Name()), ".html") {
				// Exclude default templates created by our system
				if !strings.Contains(path, "/default/") {
					recursiveTemplateFiles = append(recursiveTemplateFiles, path)
				}
			}
			return nil
		})
		if err == nil && len(recursiveTemplateFiles) > 0 {
			log.Printf("Found %d template files recursively in %s, using as active template directory", len(recursiveTemplateFiles), cfg.TemplateDir)
			directTemplateFiles = recursiveTemplateFiles // Treat as "direct" for the logic below
		}
	}
	
	if len(directTemplateFiles) > 0 {
		// Templates found directly or recursively in the specified directory - use it as the active template
		log.Printf("Using %s as active template directory", cfg.TemplateDir)
	} else {
		// No direct templates found - check if this is a base directory with subdirectories
		subdirTemplates := false
		if entries, err := os.ReadDir(cfg.TemplateDir); err == nil {
			for _, entry := range entries {
				if entry.IsDir() {
					subTemplateFiles, _ := filepath.Glob(filepath.Join(cfg.TemplateDir, entry.Name(), "*.html"))
					if len(subTemplateFiles) > 0 {
						subdirTemplates = true
						log.Printf("Found template subdirectory: %s with %d templates", entry.Name(), len(subTemplateFiles))
					}
				}
			}
		}
		
		// If no templates found anywhere, create defaults
		if !subdirTemplates {
			log.Printf("No templates found in %s. Creating default templates...", cfg.TemplateDir)
			if err := template.CreateDefaultTemplates(cfg.TemplateDir); err != nil {
				log.Printf("Warning: Failed to create default templates: %v", err)
				log.Printf("To get started, either:")
				log.Printf("  1. Upload templates via the API: POST /api/upload-template")
				log.Printf("  2. Copy template files manually to: %s", cfg.TemplateDir)
			} else {
				log.Printf("Default templates created successfully in %s", filepath.Join(cfg.TemplateDir, "default"))
				log.Printf("You can now customize these templates or upload new ones via the API")
			}
		}
	}

	// Initialize services
	settingsService := settings.NewService(db)
	
	// Initialize base URL from config if set
	if cfg.MCP.BaseURL != "" {
		if err := settingsService.SetBaseURL(cfg.MCP.BaseURL); err != nil {
			log.Printf("Warning: Failed to set base URL from config: %v", err)
		}
	}
	
	embeddingService, err := embedding.NewService(db, cfg.Embedding)
	if err != nil {
		return nil, fmt.Errorf("failed to create embedding service: %w", err)
	}

	// Initialize template service with site data from config
	siteTitle := cfg.Site.Title
	if siteTitle == "" {
		siteTitle = "My Website" // Default if not set
	}
	siteDescription := cfg.Site.Description
	if siteDescription == "" {
		siteDescription = "Content management and publishing platform" // Default if not set
	}

	// Initialize content and media services first
	contentService, err := content.NewService(db, embeddingService)
	if err != nil {
		return nil, fmt.Errorf("failed to create content service: %w", err)
	}
	mediaService, err := media.NewService(cfg.MediaDir, cfg.MCP.BaseURL, db)
	if err != nil {
		return nil, fmt.Errorf("failed to create media service: %w", err)
	}
	sitemapService, err := sitemap.NewService(db, cfg.MCP.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to create sitemap service: %w", err)
	}
	feedService, err := feed.NewService(db, cfg.MCP.BaseURL, settingsService)
	if err != nil {
		return nil, fmt.Errorf("failed to create feed service: %w", err)
	}
	schemaService := schema.NewService(cfg.MCP.BaseURL)

	// Load default OG image from settings
	var defaultOGImage *content.FeaturedImageData
	defaultOGImageID, _ := settingsService.GetDefaultOGImageID()
	if defaultOGImageID != "" {
		if mediaFile, err := mediaService.GetMediaByID(defaultOGImageID); err == nil {
			defaultOGImage = &content.FeaturedImageData{
				ID:         mediaFile.ID,
				URL:        mediaFile.URL,
				AltText:    mediaFile.AltText,
				Caption:    mediaFile.Caption,
				Width:      mediaFile.Width,
				Height:     mediaFile.Height,
				Thumbnails: mediaFile.Thumbnails,
			}
		}
	}

	// Get analytics configuration
	var analyticsData *template.AnalyticsData
	if analyticsConfig, err := settingsService.GetAnalyticsConfig(); err == nil && analyticsConfig.Enabled {
		analyticsData = &template.AnalyticsData{
			GoogleAnalyticsID:  analyticsConfig.GoogleAnalyticsID,
			GoogleTagManagerID: analyticsConfig.GoogleTagManagerID,
			PlausibleDomain:    analyticsConfig.PlausibleDomain,
			PlausibleSrc:       analyticsConfig.PlausibleSrc,
			FathomSiteID:       analyticsConfig.FathomSiteID,
			FathomSrc:          analyticsConfig.FathomSrc,
			CustomHeadScript:   analyticsConfig.CustomHeadScript,
			CustomBodyScript:   analyticsConfig.CustomBodyScript,
			Enabled:            analyticsConfig.Enabled,
		}
	}

	siteData := template.SiteData{
		Title:          siteTitle,
		Description:    siteDescription,
		BaseURL:        cfg.MCP.BaseURL,
		DefaultOGImage: defaultOGImage,
		Analytics:      analyticsData,
	}

	templateService, err := template.NewService(cfg.TemplateDir, siteData)
	if err != nil {
		log.Printf("Failed to initialize template service: %v", err)
		// Continue without templates for now
	}

	// Set up circular dependencies between template and other services
	if templateService != nil {
		templateService.SetContentService(contentService)
		templateService.SetSchemaService(schemaService)
		authForTemplate, err := auth.NewService(db, cfg.Auth)
		if err != nil {
			return nil, fmt.Errorf("failed to create auth service for template: %w", err)
		}
		templateService.SetAuthService(authForTemplate)
		templateService.SetSettingsService(settingsService)
	}

	authService, err := auth.NewService(db, cfg.Auth)
	if err != nil {
		return nil, fmt.Errorf("failed to create auth service: %w", err)
	}

	s := &Server{
		config:   cfg,
		db:       db,
		router:   mux.NewRouter(),
		auth:     authService,
		content:  contentService,
		template: templateService,
		media:    mediaService,
		settings: settingsService,
		sitemap:  sitemapService,
		feed:     feedService,
		schema:   schemaService,
		mcp: mcp.NewService(cfg, config.SiteConfig{
			Title:       siteTitle,
			Description: siteDescription,
		}, templateService, contentService, mediaService, authService, settingsService),
	}

	s.setupRoutes()
	return s, nil
}

// staticFileHandler creates a custom handler that serves static files from the active template directory
func (s *Server) staticFileHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get the requested file path (removing /static/ prefix)
		requestPath := strings.TrimPrefix(r.URL.Path, "/static/")
		
		// Try to serve from active template directory first
		if s.template != nil {
			activeTemplateDir := s.template.GetActiveTemplateDir()
			templateStaticPath := filepath.Join(activeTemplateDir, "static", requestPath)
			
			if _, err := os.Stat(templateStaticPath); err == nil {
				// Set proper content type based on file extension
				ext := filepath.Ext(requestPath)
				switch ext {
				case ".css":
					w.Header().Set("Content-Type", "text/css")
				case ".js":
					w.Header().Set("Content-Type", "application/javascript")
				case ".png":
					w.Header().Set("Content-Type", "image/png")
				case ".jpg", ".jpeg":
					w.Header().Set("Content-Type", "image/jpeg")
				case ".svg":
					w.Header().Set("Content-Type", "image/svg+xml")
				case ".ico":
					w.Header().Set("Content-Type", "image/x-icon")
				}
				
				http.ServeFile(w, r, templateStaticPath)
				return
			}
		}
		
		// Fallback to global static directory
		globalStaticPath := filepath.Join("static", requestPath)
		if _, err := os.Stat(globalStaticPath); err == nil {
			http.ServeFile(w, r, globalStaticPath)
			return
		}
		
		// File not found
		http.NotFound(w, r)
	})
}

func (s *Server) Start() error {
	if s.config.Server.TLS.Enabled {
		// Start HTTP server for redirect to HTTPS
		if s.config.Environment == "production" {
			go s.startHTTPRedirect()
		}

		if s.config.Server.TLS.AutoCert {
			return s.startWithLetsEncrypt()
		}
		return s.startWithManualCert()
	}

	s.httpServer = &http.Server{
		Addr:    s.config.Server.Address,
		Handler: s.router,
	}
	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	log.Println("Shutting down server...")

	var err error

	// Shutdown HTTP server if running
	if s.httpServer != nil {
		if shutdownErr := s.httpServer.Shutdown(ctx); shutdownErr != nil {
			log.Printf("HTTP server shutdown error: %v", shutdownErr)
			err = shutdownErr
		}
	}

	// Shutdown TLS server if running
	if s.tlsServer != nil {
		if shutdownErr := s.tlsServer.Shutdown(ctx); shutdownErr != nil {
			log.Printf("TLS server shutdown error: %v", shutdownErr)
			err = shutdownErr
		}
	}

	// Close database connection
	if s.db != nil {
		if closeErr := s.db.Close(); closeErr != nil {
			log.Printf("Database close error: %v", closeErr)
			err = closeErr
		}
	}

	return err
}

func (s *Server) startHTTPRedirect() {
	httpAddr := s.config.Server.HTTPAddress
	if httpAddr == "" {
		httpAddr = ":80"
	}

	httpServer := &http.Server{
		Addr: httpAddr,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			target := "https://" + r.Host + r.URL.Path
			if r.URL.RawQuery != "" {
				target += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, target, http.StatusMovedPermanently)
		}),
	}

	log.Printf("Starting HTTP redirect server on %s", httpAddr)
	if err := httpServer.ListenAndServe(); err != nil {
		log.Printf("HTTP redirect server error: %v", err)
	}
}

func (s *Server) startWithLetsEncrypt() error {
	cacheDir := s.config.Server.TLS.CacheDir
	if cacheDir == "" {
		cacheDir = "certs"
	}

	m := &autocert.Manager{
		Cache:      autocert.DirCache(cacheDir),
		Prompt:     autocert.AcceptTOS,
		HostPolicy: autocert.HostWhitelist(s.config.Server.TLS.Domains...),
	}

	tlsConfig := &tls.Config{
		GetCertificate: m.GetCertificate,
		MinVersion:     tls.VersionTLS12,
	}

	s.tlsServer = &http.Server{
		Addr:      s.config.Server.TLSAddress,
		Handler:   s.router,
		TLSConfig: tlsConfig,
	}

	log.Printf("Starting HTTPS server with Let's Encrypt on %s", s.config.Server.TLSAddress)
	return s.tlsServer.ListenAndServeTLS("", "")
}

func (s *Server) startWithManualCert() error {
	addr := s.config.Server.TLSAddress
	if addr == "" {
		addr = s.config.Server.Address
	}

	s.tlsServer = &http.Server{
		Addr:    addr,
		Handler: s.router,
		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
		},
	}

	log.Printf("Starting HTTPS server with manual certificates on %s", addr)
	return s.tlsServer.ListenAndServeTLS(
		s.config.Server.TLS.CertFile,
		s.config.Server.TLS.KeyFile,
	)
}

// Route setup moved to routes.go

// All handlers moved to dedicated handler files
