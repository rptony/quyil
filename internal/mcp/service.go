package mcp

import (
	"github.com/rptony/quyil/internal/auth"
	"github.com/rptony/quyil/internal/config"
	"github.com/rptony/quyil/internal/content"
	"github.com/rptony/quyil/internal/downloader"
	"github.com/rptony/quyil/internal/media"
	"github.com/rptony/quyil/internal/settings"
	"github.com/rptony/quyil/internal/template"
)

// Service provides MCP (Model Context Protocol) functionality
type Service struct {
	config      *config.Config
	siteData    config.SiteConfig
	templateSvc *template.Service
	content     *content.Service
	media       *media.Service
	auth        *auth.Service
	settings    *settings.Service
	downloader  *downloader.Service
}

// NewService creates a new MCP service instance
func NewService(cfg *config.Config, siteData config.SiteConfig, templateService *template.Service, contentService *content.Service, mediaService *media.Service, authService *auth.Service, settingsService *settings.Service) *Service {
	return &Service{
		config:      cfg,
		siteData:    siteData,
		templateSvc: templateService,
		content:     contentService,
		media:       mediaService,
		auth:        authService,
		settings:    settingsService,
		downloader:  downloader.NewService(),
	}
}

