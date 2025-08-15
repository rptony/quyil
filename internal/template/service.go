package template

import (
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/rptony/quyil/internal/content"
)

// NewService creates a new template service
func NewService(templateDir string, siteData SiteData) (*Service, error) {
	// Determine the active template directory
	activeTemplateDir := templateDir
	
	// Check if templates exist directly in the specified directory
	directTemplateFiles, _ := filepath.Glob(filepath.Join(templateDir, "*.html"))
	
	// If no direct templates, search recursively for any HTML files
	var recursiveTemplateFiles []string
	if len(directTemplateFiles) == 0 {
		err := filepath.WalkDir(templateDir, func(path string, d os.DirEntry, err error) error {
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
			// Found templates recursively - use the specified directory as-is
			directTemplateFiles = recursiveTemplateFiles
		}
	}
	
	if len(directTemplateFiles) == 0 {
		// No templates found at all - use default subdirectory for template creation
		activeTemplateDir = filepath.Join(templateDir, "default")
	}
	// If direct templates exist, use templateDir as-is

	s := &Service{
		templateDir:       templateDir,
		activeTemplateDir: activeTemplateDir,
		siteData:          siteData,
		analyzer:          NewTemplateAnalyzer(activeTemplateDir),
	}

	// Don't load templates yet - wait for SetSettingsService to determine the active template
	// Only load if we're in a simple setup without database-driven template selection

	return s, nil
}

// GetTemplateDir returns the template directory path
func (s *Service) GetTemplateDir() string {
	return s.templateDir
}

// GetActiveTemplateDir returns the active template directory path
func (s *Service) GetActiveTemplateDir() string {
	return s.activeTemplateDir
}

// GetTemplateInfo returns information about a specific template
func (s *Service) GetTemplateInfo(templateName string) (TemplateInfo, bool) {
	return s.analyzer.GetTemplateInfo(templateName)
}

// GetTemplateMap returns the complete template analysis map
func (s *Service) GetTemplateMap() *TemplateMap {
	return s.analyzer.GetTemplateMap()
}

// AnalyzeTemplates re-analyzes all templates and returns the map
func (s *Service) AnalyzeTemplates() (*TemplateMap, error) {
	return s.analyzer.AnalyzeTemplates()
}

// SetContentService sets the content service (called after both services are created)
func (s *Service) SetContentService(contentSvc ContentService) {
	s.contentSvc = contentSvc
}

// SetSchemaService sets the schema service (called after both services are created)
func (s *Service) SetSchemaService(schemaSvc SchemaService) {
	s.schemaSvc = schemaSvc
}

// SetAuthService sets the auth service (called after both services are created)
func (s *Service) SetAuthService(authSvc AuthService) {
	s.authSvc = authSvc
}

// SetSettingsService sets the settings service (called after both services are created)
func (s *Service) SetSettingsService(settingsSvc SettingsService) {
	s.settingsSvc = settingsSvc
	
	// Load template mappings from database
	if mappings, err := settingsSvc.GetTemplateMappings(); err == nil {
		s.templateMappings = mappings
	} else {
		fmt.Printf("Warning: Failed to load template mappings, using defaults: %v\n", err)
		// Set default mappings
		s.templateMappings = map[string]string{
			"home":        "home.html",
			"blog":        "blog.html", 
			"page":        "page.html",
			"contact":     "contact.html",
			"blog_single": "blog-single.html",
		}
	}
	
	// Update active template directory if settings service is available
	templatesLoaded := false
	if activeTemplate, err := settingsSvc.GetActiveTemplate(); err == nil && activeTemplate != "" {
		// Only use settings-based template if it's different from "default"
		// This allows explicit template directories to work while still supporting database-stored template selection
		if activeTemplate != "default" {
			newActiveDir := filepath.Join(s.templateDir, activeTemplate)
			s.activeTemplateDir = newActiveDir
			s.analyzer = NewTemplateAnalyzer(s.activeTemplateDir)
			
			// Load templates for the first time with the correct directory
			if err := s.analyzeAndLoadTemplates(); err != nil {
				fmt.Printf("Warning: Failed to load templates: %v\n", err)
			} else {
				templatesLoaded = true
			}
		}
	}
	
	// If no active template was set from database, load templates from the initial directory
	if !templatesLoaded {
		if err := s.analyzeAndLoadTemplates(); err != nil {
			fmt.Printf("Warning: Failed to load templates from default directory: %v\n", err)
		}
	}
}

// analyzeAndLoadTemplates analyzes template structure and loads templates
func (s *Service) analyzeAndLoadTemplates() error {
	// First analyze the template structure
	_, err := s.analyzer.AnalyzeTemplates()
	if err != nil {
		return fmt.Errorf("failed to analyze templates: %w", err)
	}

	// Then load the templates
	return s.loadTemplates()
}

// loadTemplates loads all templates from the active template directory
func (s *Service) loadTemplates() error {
	// Check if active template directory has any HTML files (direct or recursive)
	pattern := filepath.Join(s.activeTemplateDir, "*.html")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return fmt.Errorf("failed to list template files: %w", err)
	}
	
	// If no direct templates, search recursively
	if len(matches) == 0 {
		err := filepath.WalkDir(s.activeTemplateDir, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return nil // Skip errors, continue walking
			}
			if !d.IsDir() && strings.HasSuffix(strings.ToLower(d.Name()), ".html") {
				// Exclude default templates created by our system
				if !strings.Contains(path, "/default/") {
					matches = append(matches, path)
				}
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("failed to walk template directory: %w", err)
		}
	}
	
	// If no templates found, create an empty template set
	if len(matches) == 0 {
		fmt.Printf("No templates found in %s. Template service initialized without templates.\n", s.activeTemplateDir)
		s.templates = template.New("")
		return nil
	}

	// Define template functions
	funcs := template.FuncMap{
		"safeHTML": func(html string) template.HTML {
			return template.HTML(html)
		},
		"safeJS": func(js string) template.JS {
			return template.JS(js)
		},
		"formatDate": func(t time.Time) string {
			return t.Format("January 2, 2006")
		},
		"formatDateTime": func(t time.Time) string {
			return t.Format("January 2, 2006 at 3:04 PM")
		},
		// SEO-specific template functions
		"seoTitle": func(title, siteTitle string) string {
			if title == "" {
				return siteTitle
			}
			if title == siteTitle {
				return title
			}
			return title + " | " + siteTitle
		},
		"seoDescription": func(content string, maxLength int) string {
			if len(content) <= maxLength {
				return content
			}
			// Find last space before maxLength
			if lastSpace := strings.LastIndex(content[:maxLength], " "); lastSpace > maxLength/2 {
				return content[:lastSpace] + "..."
			}
			return content[:maxLength] + "..."
		},
		"buildCanonicalURL": func(baseURL, routePath, slug string) string {
			if routePath != "" {
				return baseURL + routePath
			}
			return baseURL + "/" + slug
		},
		"joinKeywords": func(categories []content.Category, tags []content.Tag) string {
			var keywords []string
			for _, cat := range categories {
				keywords = append(keywords, cat.Name)
			}
			for _, tag := range tags {
				keywords = append(keywords, tag.Name)
			}
			return strings.Join(keywords, ", ")
		},
		"join": func(items []string, separator string) string {
			return strings.Join(items, separator)
		},
	}

	// Parse all template files
	tmpl := template.New("").Funcs(funcs)
	
	for _, templateFile := range matches {
		// Get the base filename without path for the template name
		baseName := filepath.Base(templateFile)
		
		// Read the template content
		content, err := os.ReadFile(templateFile)
		if err != nil {
			return fmt.Errorf("failed to read template %s: %w", templateFile, err)
		}
		
		// Parse the template with the base name (e.g., "base.html" becomes "base.html")
		// but also create an alias without the extension for templates that reference "base"
		_, err = tmpl.New(baseName).Parse(string(content))
		if err != nil {
			return fmt.Errorf("failed to parse template %s: %w", templateFile, err)
		}
		
		// Create aliases for common template references (without .html extension)
		aliasName := strings.TrimSuffix(baseName, ".html")
		if aliasName != baseName { // Only create alias if it's different (i.e., had .html extension)
			_, err = tmpl.New(aliasName).Parse(string(content))
			if err != nil {
				return fmt.Errorf("failed to create alias '%s' for %s: %w", aliasName, templateFile, err)
			}
		}
	}

	s.templates = tmpl
	return nil
}

// GetTemplateAnalysis returns the template analysis
func (s *Service) GetTemplateAnalysis() *TemplateMap {
	if s.analyzer == nil {
		return nil
	}
	return s.analyzer.GetTemplateMap()
}

// ReloadTemplates reloads all templates
func (s *Service) ReloadTemplates() error {
	return s.analyzeAndLoadTemplates()
}

// ReloadTemplateMappings reloads template mappings from settings
func (s *Service) ReloadTemplateMappings() error {
	if s.settingsSvc == nil {
		return fmt.Errorf("settings service not available")
	}
	
	// Load template mappings from database
	mappings, err := s.settingsSvc.GetTemplateMappings()
	if err != nil {
		return fmt.Errorf("failed to load template mappings: %w", err)
	}
	
	s.templateMappings = mappings
	return nil
}

// HasTemplates returns true if templates are loaded
func (s *Service) HasTemplates() bool {
	return s.templates != nil
}