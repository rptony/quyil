package mcp

import (
	"fmt"
	"strings"

	"github.com/rptony/quyil/internal/content"
)

// CreateCategory creates a new category
func (s *Service) CreateCategory(req CreateCategoryRequest) (*content.Category, error) {
	if s.content == nil {
		return nil, fmt.Errorf("content service not available")
	}

	// Auto-generate slug if not provided
	slug := req.Slug
	if slug == "" {
		slug = strings.ToLower(strings.ReplaceAll(req.Name, " ", "-"))
	}

	var description string
	if req.Description != nil {
		description = *req.Description
	}

	var parentID string
	if req.ParentID != nil {
		parentID = *req.ParentID
	}

	var color string
	if req.Color != nil {
		color = *req.Color
	}

	return s.content.CreateCategory(req.Name, slug, description, parentID, color)
}

// ListCategories lists all categories
func (s *Service) ListCategories(req ListCategoriesRequest) ([]content.Category, error) {
	if s.content == nil {
		return nil, fmt.Errorf("content service not available")
	}

	limit := req.Limit
	if limit <= 0 {
		limit = 50
	}

	return s.content.ListCategories(req.ParentID, limit, req.Offset)
}

// GetCategory gets a category by ID or slug
func (s *Service) GetCategory(req GetCategoryRequest) (*content.Category, error) {
	if s.content == nil {
		return nil, fmt.Errorf("content service not available")
	}

	if req.ID != "" {
		return s.content.GetCategoryByID(req.ID)
	} else if req.Slug != "" {
		return s.content.GetCategoryBySlug(req.Slug)
	}

	return nil, fmt.Errorf("either id or slug must be provided")
}

// UpdateCategory updates an existing category
func (s *Service) UpdateCategory(req UpdateCategoryRequest) (*content.Category, error) {
	if s.content == nil {
		return nil, fmt.Errorf("content service not available")
	}

	var name string
	if req.Name != nil {
		name = *req.Name
	}

	var slug string
	if req.Slug != nil {
		slug = *req.Slug
	}

	var description string
	if req.Description != nil {
		description = *req.Description
	}

	var parentID string
	if req.ParentID != nil {
		parentID = *req.ParentID
	}

	var color string
	if req.Color != nil {
		color = *req.Color
	}

	return s.content.UpdateCategory(req.ID, name, slug, description, parentID, color)
}

// DeleteCategory deletes a category
func (s *Service) DeleteCategory(req DeleteCategoryRequest) error {
	if s.content == nil {
		return fmt.Errorf("content service not available")
	}

	return s.content.DeleteCategory(req.ID)
}

// AssignContentCategories assigns categories to content
func (s *Service) AssignContentCategories(req AssignContentCategoriesRequest) error {
	if s.content == nil {
		return fmt.Errorf("content service not available")
	}

	// We need to use the unexported method, so we'll update the content instead
	updateReq := content.UpdateContentRequest{
		CategoryIDs: &req.CategoryIDs,
	}

	_, err := s.content.UpdateContent(req.ContentID, updateReq)
	return err
}

// SuggestCategories suggests categories based on content analysis
func (s *Service) SuggestCategories(req SuggestCategoriesRequest) ([]content.Category, error) {
	if s.content == nil {
		return nil, fmt.Errorf("content service not available")
	}

	// Get all available categories
	categories, err := s.content.ListCategories(nil, 100, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get categories: %w", err)
	}

	// For now, return all categories as suggestions
	// In a real implementation, you'd use AI/ML to analyze the content
	// and suggest the most relevant categories
	return categories, nil
}