package mcp

import (
	"fmt"
	"strings"

	"github.com/rptony/quyil/internal/content"
)

// CreateTag creates a new tag
func (s *Service) CreateTag(req CreateTagRequest) (*content.Tag, error) {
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

	var color string
	if req.Color != nil {
		color = *req.Color
	}

	return s.content.CreateTag(req.Name, slug, description, color)
}

// ListTags lists all tags
func (s *Service) ListTags(req ListTagsRequest) ([]content.Tag, error) {
	if s.content == nil {
		return nil, fmt.Errorf("content service not available")
	}

	limit := req.Limit
	if limit <= 0 {
		limit = 50
	}

	return s.content.ListTags(limit, req.Offset)
}

// GetTag gets a tag by ID or slug
func (s *Service) GetTag(req GetTagRequest) (*content.Tag, error) {
	if s.content == nil {
		return nil, fmt.Errorf("content service not available")
	}

	if req.ID != "" {
		return s.content.GetTagByID(req.ID)
	} else if req.Slug != "" {
		return s.content.GetTagBySlug(req.Slug)
	}

	return nil, fmt.Errorf("either id or slug must be provided")
}

// UpdateTag updates an existing tag
func (s *Service) UpdateTag(req UpdateTagRequest) (*content.Tag, error) {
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

	var color string
	if req.Color != nil {
		color = *req.Color
	}

	return s.content.UpdateTag(req.ID, name, slug, description, color)
}

// DeleteTag deletes a tag
func (s *Service) DeleteTag(req DeleteTagRequest) error {
	if s.content == nil {
		return fmt.Errorf("content service not available")
	}

	return s.content.DeleteTag(req.ID)
}

// AssignContentTags assigns tags to content
func (s *Service) AssignContentTags(req AssignContentTagsRequest) error {
	if s.content == nil {
		return fmt.Errorf("content service not available")
	}

	// We need to use the unexported method, so we'll update the content instead
	updateReq := content.UpdateContentRequest{
		TagIDs: &req.TagIDs,
	}

	_, err := s.content.UpdateContent(req.ContentID, updateReq)
	return err
}

// SuggestTags suggests tags based on content analysis
func (s *Service) SuggestTags(req SuggestTagsRequest) ([]content.Tag, error) {
	if s.content == nil {
		return nil, fmt.Errorf("content service not available")
	}

	// Get all available tags
	tags, err := s.content.ListTags(100, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get tags: %w", err)
	}

	// For now, return all tags as suggestions
	// In a real implementation, you'd use AI/ML to analyze the content
	// and suggest the most relevant tags
	return tags, nil
}