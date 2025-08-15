package template

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// TemplateInfo contains analysis results for a template file
type TemplateInfo struct {
	Name               string   `json:"name"`
	Path               string   `json:"path"`
	Theme              string   `json:"theme,omitempty"`
	Category           string   `json:"category,omitempty"` // layout, partial, page, etc.
	IsBaseTemplate     bool     `json:"is_base_template"`
	HasHTMLStructure   bool     `json:"has_html_structure"`
	ContentBlocks      []string `json:"content_blocks"`
	RequiresNavigation bool     `json:"requires_navigation"`
	ExtendsTemplate    string   `json:"extends_template"`
	DefinesBlocks      []string `json:"defines_blocks"`
}

// TemplateMap contains the analyzed template structure
type TemplateMap struct {
	BaseTemplates    []TemplateInfo          `json:"base_templates"`
	ContentTemplates []TemplateInfo          `json:"content_templates"`
	TemplatesByName  map[string]TemplateInfo `json:"templates_by_name"`
	Dependencies     map[string]string       `json:"dependencies"` // template -> base template
	Themes           map[string]*ThemeInfo   `json:"themes"`
}

// ThemeInfo contains information about a template theme
type ThemeInfo struct {
	Name         string   `json:"name"`
	BaseTemplate string   `json:"base_template"`
	HasLayouts   bool     `json:"has_layouts"`
	HasPartials  bool     `json:"has_partials"`
	HasPages     bool     `json:"has_pages"`
	HasStatic    bool     `json:"has_static"`
	FileCount    int      `json:"file_count"`
	Templates    []string `json:"templates"`
}

// TemplateAnalyzer analyzes template structure and relationships
type TemplateAnalyzer struct {
	templateDir string
	templateMap TemplateMap
}

// NewTemplateAnalyzer creates a new template analyzer
func NewTemplateAnalyzer(templateDir string) *TemplateAnalyzer {
	return &TemplateAnalyzer{
		templateDir: templateDir,
		templateMap: TemplateMap{
			TemplatesByName: make(map[string]TemplateInfo),
			Dependencies:    make(map[string]string),
		},
	}
}

// AnalyzeTemplates scans and analyzes all templates in the directory
func (ta *TemplateAnalyzer) AnalyzeTemplates() (*TemplateMap, error) {
	
	// Reset template map
	ta.templateMap = TemplateMap{
		TemplatesByName: make(map[string]TemplateInfo),
		Dependencies:    make(map[string]string),
		Themes:          make(map[string]*ThemeInfo),
	}

	// Check if template directory exists
	if _, err := os.Stat(ta.templateDir); os.IsNotExist(err) {
		// Return empty template map for non-existent directory
		return &ta.templateMap, nil
	}

	// First pass: identify themes and collect file structure
	themes := make(map[string]*ThemeInfo)
	
	err := filepath.WalkDir(ta.templateDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Get relative path
		relPath, err := filepath.Rel(ta.templateDir, path)
		if err != nil {
			return err
		}

		// Skip hidden files and directories
		if strings.HasPrefix(filepath.Base(path), ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// Identify theme from directory structure
		pathParts := strings.Split(relPath, string(filepath.Separator))
		if len(pathParts) > 0 && pathParts[0] != "." {
			themeName := pathParts[0]
			
			// Initialize theme info if not exists
			if _, exists := themes[themeName]; !exists {
				themes[themeName] = &ThemeInfo{
					Name:      themeName,
					Templates: []string{},
				}
			}
			
			theme := themes[themeName]
			
			// Check directory structure
			if len(pathParts) > 1 {
				switch strings.ToLower(pathParts[1]) {
				case "layout", "layouts":
					theme.HasLayouts = true
				case "partial", "partials":
					theme.HasPartials = true
				case "page", "pages":
					theme.HasPages = true
				case "static", "assets", "css", "js", "images":
					theme.HasStatic = true
				}
			}
			
			if !d.IsDir() {
				theme.FileCount++
			}
		}

		// Only process .html files for template analysis
		if d.IsDir() || !strings.HasSuffix(path, ".html") {
			return nil
		}

		// Analyze individual template file
		info, err := ta.analyzeTemplateFile(path)
		if err != nil {
			fmt.Printf("Warning: Failed to analyze template %s: %v\n", path, err)
			return nil // Continue processing other files
		}

		// Add to template map
		ta.templateMap.TemplatesByName[info.Name] = info

		// Categorize template
		if info.IsBaseTemplate {
			ta.templateMap.BaseTemplates = append(ta.templateMap.BaseTemplates, info)
		} else {
			ta.templateMap.ContentTemplates = append(ta.templateMap.ContentTemplates, info)
		}

		// Track template in theme
		if info.Theme != "" && themes[info.Theme] != nil {
			themes[info.Theme].Templates = append(themes[info.Theme].Templates, info.Name)
			
			// If this is a base template in layout directory, mark it as theme's base
			if info.IsBaseTemplate && info.Category == "layout" && themes[info.Theme].BaseTemplate == "" {
				themes[info.Theme].BaseTemplate = info.Name
			}
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk template directory: %w", err)
	}

	// Add themes to template map
	ta.templateMap.Themes = themes

	// Build dependencies
	ta.buildDependencies()

	return &ta.templateMap, nil
}

// analyzeTemplateFile analyzes a single template file
func (ta *TemplateAnalyzer) analyzeTemplateFile(filePath string) (TemplateInfo, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return TemplateInfo{}, fmt.Errorf("failed to read template file: %w", err)
	}

	templateContent := string(content)
	
	// Get relative path for theme and category identification
	relPath, err := filepath.Rel(ta.templateDir, filePath)
	if err != nil {
		relPath = filePath
	}
	
	// Extract theme and category from path
	pathParts := strings.Split(relPath, string(filepath.Separator))
	var theme, category string
	
	if len(pathParts) > 0 {
		// First directory is the theme
		theme = pathParts[0]
		
		// Second directory (if exists) is the category
		if len(pathParts) > 1 {
			category = strings.ToLower(pathParts[1])
			// Normalize category names
			switch category {
			case "layout", "layouts":
				category = "layout"
			case "partial", "partials":
				category = "partial"
			case "page", "pages":
				category = "page"
			}
		}
	}

	// Determine template name - use just filename for structured themes
	templateName := relPath
	if category != "" {
		// For structured themes with categories, use just the filename
		templateName = filepath.Base(filePath)
	}
	
	info := TemplateInfo{
		Name:     templateName,
		Path:     filePath,
		Theme:    theme,
		Category: category,
	}

	// Check if it's a base template (has full HTML structure or is in layout category)
	info.HasHTMLStructure = ta.hasHTMLStructure(templateContent)
	info.IsBaseTemplate = (info.HasHTMLStructure && !ta.extendsOtherTemplate(templateContent)) || 
		category == "layout"

	// Find content blocks this template expects
	info.ContentBlocks = ta.findContentBlocks(templateContent)

	// Check if template requires navigation
	info.RequiresNavigation = ta.requiresNavigation(templateContent)

	// Find which template this extends (if any)
	info.ExtendsTemplate = ta.findExtendsTemplate(templateContent)

	// Find blocks this template defines
	info.DefinesBlocks = ta.findDefinedBlocks(templateContent)

	return info, nil
}

// hasHTMLStructure checks if template has full HTML document structure
func (ta *TemplateAnalyzer) hasHTMLStructure(content string) bool {
	hasHTML := strings.Contains(content, "<html") || strings.Contains(content, "<!DOCTYPE")
	hasHead := strings.Contains(content, "<head>") || strings.Contains(content, "<head ")
	hasBody := strings.Contains(content, "<body>") || strings.Contains(content, "<body ")

	return hasHTML && hasHead && hasBody
}

// extendsOtherTemplate checks if template extends another template
func (ta *TemplateAnalyzer) extendsOtherTemplate(content string) bool {
	// Look for template extension patterns (not content inclusion)
	// A template extends another if it calls a template that provides the HTML structure
	patterns := []string{
		`{{extends\s+"[^"]+"}}`} // Only explicit extends patterns

	for _, pattern := range patterns {
		matched, _ := regexp.MatchString(pattern, content)
		if matched {
			return true
		}
	}

	// Check if this template calls another template that likely provides HTML structure
	// but exclude content blocks which are the opposite (base calling content)
	templatePattern := `{{template\s+"([^"]+)"\s+\.}}`
	re := regexp.MustCompile(templatePattern)
	matches := re.FindAllStringSubmatch(content, -1)

	for _, match := range matches {
		if len(match) > 1 {
			templateName := match[1]
			// Skip content blocks - these indicate a base template including content
			if !ta.isContentBlock(templateName) {
				// This might be extending a layout/base template
				return true
			}
		}
	}

	return false
}

// findContentBlocks finds content blocks this template expects
func (ta *TemplateAnalyzer) findContentBlocks(content string) []string {
	var blocks []string

	// Common content block patterns
	patterns := []string{
		`{{template\s+"([^"]+)"\s+\.}}`,
		`{{\s*template\s+"([^"]+)"\s+\.\s*}}`,
		`{{block\s+"([^"]+)"\s+\.}}`,
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindAllStringSubmatch(content, -1)
		for _, match := range matches {
			if len(match) > 1 {
				blockName := match[1]
				// Common content block names
				if ta.isContentBlock(blockName) {
					blocks = append(blocks, blockName)
				}
			}
		}
	}

	return ta.removeDuplicates(blocks)
}

// isContentBlock checks if a block name indicates content
func (ta *TemplateAnalyzer) isContentBlock(blockName string) bool {
	contentBlocks := []string{
		"content", "main", "body", "page", "article",
		"post", "blog", "text", "markdown", "html",
	}

	blockLower := strings.ToLower(blockName)
	for _, cb := range contentBlocks {
		if strings.Contains(blockLower, cb) {
			return true
		}
	}

	return false
}

// requiresNavigation checks if template expects navigation data
func (ta *TemplateAnalyzer) requiresNavigation(content string) bool {
	navPatterns := []string{
		`\.Navigation`,
		`\.Nav`,
		`\.Menu`,
		`\.Site\.Navigation`,
		`navigation`,
		`nav-menu`,
		`menu-items`,
	}

	contentLower := strings.ToLower(content)
	for _, pattern := range navPatterns {
		if strings.Contains(contentLower, strings.ToLower(pattern)) {
			return true
		}
	}

	return false
}

// findExtendsTemplate finds which template this one extends
func (ta *TemplateAnalyzer) findExtendsTemplate(content string) string {
	patterns := []string{
		`{{template\s+"([^"]+)"\s+\.}}`,
		`{{\s*template\s+"([^"]+)"\s+\.\s*}}`,
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(content)
		if len(matches) > 1 {
			return matches[1]
		}
	}

	return ""
}

// findDefinedBlocks finds blocks this template defines
func (ta *TemplateAnalyzer) findDefinedBlocks(content string) []string {
	var blocks []string

	// Find {{define "blockname"}} patterns
	pattern := `{{define\s+"([^"]+)"}}`
	re := regexp.MustCompile(pattern)
	matches := re.FindAllStringSubmatch(content, -1)

	for _, match := range matches {
		if len(match) > 1 {
			blocks = append(blocks, match[1])
		}
	}

	return blocks
}

// buildDependencies builds template dependency relationships
func (ta *TemplateAnalyzer) buildDependencies() {
	for _, template := range ta.templateMap.TemplatesByName {
		if template.ExtendsTemplate != "" {
			ta.templateMap.Dependencies[template.Name] = template.ExtendsTemplate
		}
	}
}

// removeDuplicates removes duplicate strings from slice
func (ta *TemplateAnalyzer) removeDuplicates(slice []string) []string {
	keys := make(map[string]bool)
	var result []string

	for _, item := range slice {
		if !keys[item] {
			keys[item] = true
			result = append(result, item)
		}
	}

	return result
}

// GetTemplateInfo returns information about a specific template
func (ta *TemplateAnalyzer) GetTemplateInfo(templateName string) (TemplateInfo, bool) {
	info, exists := ta.templateMap.TemplatesByName[templateName]
	return info, exists
}

// GetBaseTemplate finds the best base template for a given content template
func (ta *TemplateAnalyzer) GetBaseTemplate(templateName string) string {
	// If template has explicit dependency, use it
	if baseTemplate, exists := ta.templateMap.Dependencies[templateName]; exists {
		return baseTemplate
	}

	// Otherwise, find the most suitable base template
	for _, baseTemplate := range ta.templateMap.BaseTemplates {
		// Prefer templates with similar names or that require navigation
		if strings.Contains(baseTemplate.Name, "base") ||
			strings.Contains(baseTemplate.Name, "layout") ||
			strings.Contains(baseTemplate.Name, "main") {
			return baseTemplate.Name
		}
	}

	// Fallback to first base template found
	if len(ta.templateMap.BaseTemplates) > 0 {
		return ta.templateMap.BaseTemplates[0].Name
	}

	return ""
}

// GetTemplateMap returns the current template map
func (ta *TemplateAnalyzer) GetTemplateMap() *TemplateMap {
	return &ta.templateMap
}
