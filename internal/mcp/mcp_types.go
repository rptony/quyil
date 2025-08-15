package mcp

import (
	"github.com/rptony/quyil/internal/template"
)

// Template file management types

// UploadTemplateFileRequest represents a request to upload a single template file
type UploadTemplateFileRequest struct {
	FileName string `json:"file_name"`
	Content  string `json:"content"`
	Encoding string `json:"encoding"` // "base64" or "text"
}

// UploadTemplateZipRequest represents a request to upload a template zip file
type UploadTemplateZipRequest struct {
	ZipData     string `json:"zip_data,omitempty"`     // base64 encoded zip file
	DownloadURL string `json:"download_url,omitempty"` // URL to download zip file from
	Encoding    string `json:"encoding"`               // "base64" or "url"
	Replace     bool   `json:"replace"`                // replace existing templates
}

// TemplateListResponse represents the list of templates response
type TemplateListResponse struct {
	Templates    []TemplateFileInfo    `json:"templates"`
	Analysis     *template.TemplateMap `json:"analysis"`
	TotalFiles   int                   `json:"total_files"`
	HTMLFiles    int                   `json:"html_files"`
	BaseCount    int                   `json:"base_templates"`
	ContentCount int                   `json:"content_templates"`
	Themes       map[string]int        `json:"themes"`
	FileTypes    map[string]int        `json:"file_types"`
}

// TemplateFileInfo represents information about a template file
type TemplateFileInfo struct {
	Name         string `json:"name"`
	Path         string `json:"path"`
	Size         int64  `json:"size"`
	IsBase       bool   `json:"is_base"`
	RequiresNav  bool   `json:"requires_nav"`
	LastModified string `json:"last_modified"`
	Theme        string `json:"theme,omitempty"`
	FileType     string `json:"file_type"`
}

// Category management types

// CreateCategoryRequest represents a request to create a category
type CreateCategoryRequest struct {
	Name        string  `json:"name"`
	Slug        string  `json:"slug,omitempty"`
	Description *string `json:"description,omitempty"`
	ParentID    *string `json:"parent_id,omitempty"`
	Color       *string `json:"color,omitempty"`
}

// ListCategoriesRequest represents a request to list categories
type ListCategoriesRequest struct {
	ParentID *string `json:"parent_id,omitempty"` // Filter by parent ID, null for root categories
	Limit    int     `json:"limit,omitempty"`
	Offset   int     `json:"offset,omitempty"`
}

// GetCategoryRequest represents a request to get a category
type GetCategoryRequest struct {
	ID   string `json:"id,omitempty"`
	Slug string `json:"slug,omitempty"`
}

// UpdateCategoryRequest represents a request to update a category
type UpdateCategoryRequest struct {
	ID          string  `json:"id"`
	Name        *string `json:"name,omitempty"`
	Slug        *string `json:"slug,omitempty"`
	Description *string `json:"description,omitempty"`
	ParentID    *string `json:"parent_id,omitempty"`
	Color       *string `json:"color,omitempty"`
}

// DeleteCategoryRequest represents a request to delete a category
type DeleteCategoryRequest struct {
	ID string `json:"id"`
}

// Tag management types

// CreateTagRequest represents a request to create a tag
type CreateTagRequest struct {
	Name        string  `json:"name"`
	Slug        string  `json:"slug,omitempty"`
	Description *string `json:"description,omitempty"`
	Color       *string `json:"color,omitempty"`
}

// ListTagsRequest represents a request to list tags
type ListTagsRequest struct {
	Limit  int `json:"limit,omitempty"`
	Offset int `json:"offset,omitempty"`
}

// GetTagRequest represents a request to get a tag
type GetTagRequest struct {
	ID   string `json:"id,omitempty"`
	Slug string `json:"slug,omitempty"`
}

// UpdateTagRequest represents a request to update a tag
type UpdateTagRequest struct {
	ID          string  `json:"id"`
	Name        *string `json:"name,omitempty"`
	Slug        *string `json:"slug,omitempty"`
	Description *string `json:"description,omitempty"`
	Color       *string `json:"color,omitempty"`
}

// DeleteTagRequest represents a request to delete a tag
type DeleteTagRequest struct {
	ID string `json:"id"`
}

// Content assignment types

// AssignContentCategoriesRequest represents a request to assign categories to content
type AssignContentCategoriesRequest struct {
	ContentID   string   `json:"content_id"`
	CategoryIDs []string `json:"category_ids"`
}

// AssignContentTagsRequest represents a request to assign tags to content
type AssignContentTagsRequest struct {
	ContentID string   `json:"content_id"`
	TagIDs    []string `json:"tag_ids"`
}

// Suggestion types

// SuggestCategoriesRequest represents a request to suggest categories based on content
type SuggestCategoriesRequest struct {
	ContentTitle string `json:"content_title"`
	ContentBody  string `json:"content_body"`
	Limit        int    `json:"limit,omitempty"`
}

// SuggestTagsRequest represents a request to suggest tags based on content
type SuggestTagsRequest struct {
	ContentTitle string `json:"content_title"`
	ContentBody  string `json:"content_body"`
	Limit        int    `json:"limit,omitempty"`
}

// Template system management types

// TemplateInfo represents basic template information
type TemplateInfo struct {
	Name   string `json:"name"`
	Active bool   `json:"active"`
	Path   string `json:"path"`
}

// TemplateManagerRequest represents a general template manager request
type TemplateManagerRequest struct {
	Action string `json:"action"` // "list", "activate", "deactivate"
}

// GetTemplateMappingsRequest represents a request to get template mappings
type GetTemplateMappingsRequest struct {
	// No specific fields needed - this is just for method signature consistency
}

// SetTemplateMappingsRequest represents a request to set template mappings
type SetTemplateMappingsRequest struct {
	Mappings map[string]string `json:"mappings"`
}

// HotReloadTemplatesRequest represents a request to hot reload templates
type HotReloadTemplatesRequest struct {
	// No specific fields needed - this triggers a template reload
}

// GetTemplateSystemStatusRequest represents a request to get template system status
type GetTemplateSystemStatusRequest struct {
	// No specific fields needed
}

// TemplateSystemStatus represents the status of the template system
type TemplateSystemStatus struct {
	TemplateCount  int                   `json:"template_count"`
	ActiveTemplate string                `json:"active_template"`
	TemplateDir    string                `json:"template_dir"`
	LastReloaded   string                `json:"last_reloaded"`
	Analysis       *template.TemplateMap `json:"analysis,omitempty"`
	HasTemplates   bool                  `json:"has_templates"`
}