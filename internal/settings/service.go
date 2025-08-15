package settings

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

// Get retrieves a setting value by key
func (s *Service) Get(key string) (string, error) {
	var value sql.NullString
	err := s.db.QueryRow(`
		SELECT value FROM site_settings WHERE key = $1
	`, key).Scan(&value)
	
	if err == sql.ErrNoRows {
		return "", nil // Return empty string for non-existent keys
	}
	if err != nil {
		return "", fmt.Errorf("failed to get setting %s: %w", key, err)
	}
	
	return value.String, nil
}

// Set updates or inserts a setting value
func (s *Service) Set(key, value string) error {
	var sqlValue sql.NullString
	if value != "" {
		sqlValue = sql.NullString{String: value, Valid: true}
	}
	
	_, err := s.db.Exec(`
		INSERT INTO site_settings (key, value) 
		VALUES ($1, $2)
		ON CONFLICT (key) 
		DO UPDATE SET value = EXCLUDED.value, updated_at = CURRENT_TIMESTAMP
	`, key, sqlValue)
	
	if err != nil {
		return fmt.Errorf("failed to set setting %s: %w", key, err)
	}
	
	return nil
}

// GetDefaultOGImageID retrieves the default OG image media ID
func (s *Service) GetDefaultOGImageID() (string, error) {
	return s.Get("default_og_image_id")
}

// SetDefaultOGImageID updates the default OG image media ID
func (s *Service) SetDefaultOGImageID(mediaID string) error {
	return s.Set("default_og_image_id", mediaID)
}

// GetActiveTemplate retrieves the currently active template name
func (s *Service) GetActiveTemplate() (string, error) {
	template, err := s.Get("active_template")
	if err != nil || template == "" {
		return "default", nil // Default template if none set
	}
	return template, nil
}

// SetActiveTemplate updates the active template
func (s *Service) SetActiveTemplate(templateName string) error {
	return s.Set("active_template", templateName)
}

// GetBaseURL retrieves the base URL from database
func (s *Service) GetBaseURL() (string, error) {
	baseURL, err := s.Get("base_url")
	if err != nil || baseURL == "" {
		return "http://localhost:8080", nil // Default if none set
	}
	return baseURL, nil
}

// SetBaseURL updates the base URL
func (s *Service) SetBaseURL(baseURL string) error {
	return s.Set("base_url", baseURL)
}

// GetTemplateMappings retrieves the template mappings from database
func (s *Service) GetTemplateMappings() (map[string]string, error) {
	mappingsJSON, err := s.Get("template_mappings")
	if err != nil {
		return nil, fmt.Errorf("failed to get template mappings: %w", err)
	}
	
	// Return default mappings if none set
	if mappingsJSON == "" {
		return map[string]string{
			"home":        "home.html",
			"blog":        "blog.html", 
			"page":        "page.html",
			"contact":     "contact.html",
			"blog_single": "blog-single.html",
		}, nil
	}
	
	var mappings map[string]string
	if err := json.Unmarshal([]byte(mappingsJSON), &mappings); err != nil {
		return nil, fmt.Errorf("failed to parse template mappings JSON: %w", err)
	}
	
	return mappings, nil
}

// SetTemplateMappings updates the template mappings in database
func (s *Service) SetTemplateMappings(mappings map[string]string) error {
	mappingsJSON, err := json.Marshal(mappings)
	if err != nil {
		return fmt.Errorf("failed to marshal template mappings: %w", err)
	}
	
	return s.Set("template_mappings", string(mappingsJSON))
}

// ListAvailableTemplates lists all template directories
func (s *Service) ListAvailableTemplates(templateBaseDir string) ([]string, error) {
	var templates []string
	
	entries, err := os.ReadDir(templateBaseDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read template directory: %w", err)
	}
	
	for _, entry := range entries {
		if entry.IsDir() {
			// Check if this directory contains HTML templates
			templatePath := filepath.Join(templateBaseDir, entry.Name())
			htmlFiles, _ := filepath.Glob(filepath.Join(templatePath, "*.html"))
			if len(htmlFiles) > 0 {
				templates = append(templates, entry.Name())
			}
		}
	}
	
	return templates, nil
}

// ===== ANALYTICS CONFIGURATION =====

// AnalyticsConfig represents analytics configuration
type AnalyticsConfig struct {
	GoogleAnalyticsID  string `json:"google_analytics_id,omitempty"`
	GoogleTagManagerID string `json:"google_tag_manager_id,omitempty"`
	PlausibleDomain    string `json:"plausible_domain,omitempty"`
	PlausibleSrc       string `json:"plausible_src,omitempty"`
	FathomSiteID       string `json:"fathom_site_id,omitempty"`
	FathomSrc          string `json:"fathom_src,omitempty"`
	CustomHeadScript   string `json:"custom_head_script,omitempty"`
	CustomBodyScript   string `json:"custom_body_script,omitempty"`
	Enabled            bool   `json:"enabled"`
}

// GetAnalyticsConfig retrieves the analytics configuration
func (s *Service) GetAnalyticsConfig() (*AnalyticsConfig, error) {
	configJSON, err := s.Get("analytics_config")
	if err != nil {
		return nil, fmt.Errorf("failed to get analytics config: %w", err)
	}
	
	// Return default config if none set
	if configJSON == "" {
		return &AnalyticsConfig{Enabled: false}, nil
	}
	
	var config AnalyticsConfig
	if err := json.Unmarshal([]byte(configJSON), &config); err != nil {
		return nil, fmt.Errorf("failed to parse analytics config JSON: %w", err)
	}
	
	return &config, nil
}

// SetAnalyticsConfig updates the analytics configuration
func (s *Service) SetAnalyticsConfig(config *AnalyticsConfig) error {
	configJSON, err := json.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal analytics config: %w", err)
	}
	
	return s.Set("analytics_config", string(configJSON))
}

// GetGoogleAnalyticsID retrieves Google Analytics ID
func (s *Service) GetGoogleAnalyticsID() (string, error) {
	config, err := s.GetAnalyticsConfig()
	if err != nil {
		return "", err
	}
	return config.GoogleAnalyticsID, nil
}

// SetGoogleAnalyticsID sets Google Analytics ID
func (s *Service) SetGoogleAnalyticsID(gaID string) error {
	config, err := s.GetAnalyticsConfig()
	if err != nil {
		config = &AnalyticsConfig{}
	}
	
	config.GoogleAnalyticsID = gaID
	config.Enabled = gaID != "" || config.GoogleTagManagerID != "" || config.PlausibleDomain != "" || config.FathomSiteID != ""
	
	return s.SetAnalyticsConfig(config)
}

// GetGoogleTagManagerID retrieves Google Tag Manager ID
func (s *Service) GetGoogleTagManagerID() (string, error) {
	config, err := s.GetAnalyticsConfig()
	if err != nil {
		return "", err
	}
	return config.GoogleTagManagerID, nil
}

// SetGoogleTagManagerID sets Google Tag Manager ID
func (s *Service) SetGoogleTagManagerID(gtmID string) error {
	config, err := s.GetAnalyticsConfig()
	if err != nil {
		config = &AnalyticsConfig{}
	}
	
	config.GoogleTagManagerID = gtmID
	config.Enabled = gtmID != "" || config.GoogleAnalyticsID != "" || config.PlausibleDomain != "" || config.FathomSiteID != ""
	
	return s.SetAnalyticsConfig(config)
}