package mcp

import (
	"fmt"
	"path/filepath"

	"github.com/rptony/quyil/internal/template"
)

// ListTemplates returns the currently active template from database (not file system scan)
func (s *Service) ListTemplates() ([]TemplateInfo, error) {
	if s.settings == nil {
		return nil, fmt.Errorf("settings service not available")
	}

	// Get currently active template from database
	activeTemplate, err := s.settings.GetActiveTemplate()
	if err != nil {
		return nil, fmt.Errorf("failed to get active template from database: %w", err)
	}

	// Return only the active template (database-driven approach)
	templateInfos := []TemplateInfo{
		{
			Name:   activeTemplate,
			Active: true,
			Path:   filepath.Join(s.config.TemplateDir, activeTemplate),
		},
	}

	return templateInfos, nil
}

// GetActiveTemplate returns the currently active template
func (s *Service) GetActiveTemplate() (string, error) {
	if s.settings == nil {
		return "", fmt.Errorf("settings service not available")
	}

	return s.settings.GetActiveTemplate()
}

// SetActiveTemplate sets the active template
func (s *Service) SetActiveTemplate(templateName string) error {
	if s.settings == nil {
		return fmt.Errorf("settings service not available")
	}

	// Check if template exists
	templates, err := s.settings.ListAvailableTemplates(s.config.TemplateDir)
	if err != nil {
		return fmt.Errorf("failed to list templates: %w", err)
	}

	templateExists := false
	for _, tmpl := range templates {
		if tmpl == templateName {
			templateExists = true
			break
		}
	}

	if !templateExists {
		return fmt.Errorf("template '%s' does not exist", templateName)
	}

	// Set the active template
	if err := s.settings.SetActiveTemplate(templateName); err != nil {
		return fmt.Errorf("failed to set active template: %w", err)
	}

	// Reload templates in the template service if available (with new hot reload)
	if s.templateSvc != nil {
		if err := s.templateSvc.ReloadTemplateMappings(); err != nil {
			return fmt.Errorf("failed to reload templates: %w", err)
		}
	}

	return nil
}

// GetTemplateMappings returns the current template mappings
func (s *Service) GetTemplateMappings() (map[string]string, error) {
	if s.settings == nil {
		return nil, fmt.Errorf("settings service not available")
	}

	mappings, err := s.settings.GetTemplateMappings()
	if err != nil {
		return nil, fmt.Errorf("failed to get template mappings: %w", err)
	}

	return mappings, nil
}

// SetTemplateMappings updates the template mappings
func (s *Service) SetTemplateMappings(req SetTemplateMappingsRequest) error {
	if s.settings == nil {
		return fmt.Errorf("settings service not available")
	}

	if req.Mappings == nil || len(req.Mappings) == 0 {
		return fmt.Errorf("template mappings are required")
	}

	// Validate mappings - ensure all keys and values are non-empty
	for key, value := range req.Mappings {
		if key == "" || value == "" {
			return fmt.Errorf("template mapping keys and values cannot be empty")
		}
	}

	// Set the template mappings
	if err := s.settings.SetTemplateMappings(req.Mappings); err != nil {
		return fmt.Errorf("failed to set template mappings: %w", err)
	}

	// Hot reload templates if template service is available
	if s.templateSvc != nil {
		if err := s.templateSvc.ReloadTemplateMappings(); err != nil {
			return fmt.Errorf("failed to hot reload templates: %w", err)
		}
	}

	return nil
}

// HotReloadTemplates triggers a hot reload of all templates and mappings
func (s *Service) HotReloadTemplates() error {
	if s.templateSvc == nil {
		return fmt.Errorf("template service not available")
	}

	if err := s.templateSvc.ReloadTemplateMappings(); err != nil {
		return fmt.Errorf("failed to hot reload templates: %w", err)
	}

	return nil
}

// GetTemplateSystemStatus returns comprehensive template system status
func (s *Service) GetTemplateSystemStatus() (*TemplateSystemStatus, error) {
	if s.settings == nil {
		return nil, fmt.Errorf("settings service not available")
	}

	// Get active template
	activeTemplate, err := s.settings.GetActiveTemplate()
	if err != nil {
		activeTemplate = "default"
	}

	// Get template mappings
	_, err = s.settings.GetTemplateMappings()
	if err != nil {
		// Handle error if needed
	}

	// Get available templates
	availableTemplates, err := s.settings.ListAvailableTemplates(s.config.TemplateDir)
	if err != nil {
		availableTemplates = []string{}
	}

	// Check if template service has templates loaded
	hasTemplates := false
	if s.templateSvc != nil {
		hasTemplates = s.templateSvc.HasTemplates()
	}

	// Get template analysis if available
	var analysis *template.TemplateMap
	if s.templateSvc != nil {
		analysis = s.templateSvc.GetTemplateAnalysis()
	}

	status := &TemplateSystemStatus{
		TemplateCount:  len(availableTemplates),
		ActiveTemplate: activeTemplate,
		TemplateDir:    s.config.TemplateDir,
		LastReloaded:   "N/A", // TODO: Track reload timestamps
		Analysis:       analysis,
		HasTemplates:   hasTemplates,
	}

	return status, nil
}