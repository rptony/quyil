package mcp

import (
	"fmt"

	"github.com/rptony/quyil/internal/content"
)

// SEOUpdateRequest represents a request to update SEO settings for content
type SEOUpdateRequest struct {
	ContentID         string `json:"content_id"`
	CanonicalURL      string `json:"canonical_url,omitempty"`
	IsSyndicated      *bool  `json:"is_syndicated,omitempty"`
	OriginalSourceURL string `json:"original_source_url,omitempty"`
	MetaRobots        string `json:"meta_robots,omitempty"`
}

// SEOBulkUpdateRequest represents a request to bulk update SEO settings
type SEOBulkUpdateRequest struct {
	ContentIDs       []string `json:"content_ids,omitempty"`
	FilterType       string   `json:"filter_type,omitempty"`       // "blog", "page", "all"
	FilterPublished  *bool    `json:"filter_published,omitempty"`  // filter by published status
	CanonicalURL     string   `json:"canonical_url,omitempty"`
	IsSyndicated     *bool    `json:"is_syndicated,omitempty"`
	MetaRobots       string   `json:"meta_robots,omitempty"`
}

// SEOStatusResponse represents SEO status information for content
type SEOStatusResponse struct {
	Content          []ContentSEOInfo `json:"content"`
	Total            int              `json:"total"`
	SyndicatedCount  int              `json:"syndicated_count"`
	NoIndexCount     int              `json:"noindex_count"`
	CustomCanonical  int              `json:"custom_canonical_count"`
}

// ContentSEOInfo represents SEO information for a single content item
type ContentSEOInfo struct {
	ID                string  `json:"id"`
	Title             string  `json:"title"`
	Slug              string  `json:"slug"`
	Type              string  `json:"type"`
	Published         bool    `json:"published"`
	CanonicalURL      *string `json:"canonical_url"`
	IsSyndicated      bool    `json:"is_syndicated"`
	OriginalSourceURL *string `json:"original_source_url"`
	MetaRobots        string  `json:"meta_robots"`
	CreatedAt         string  `json:"created_at"`
	UpdatedAt         string  `json:"updated_at"`
}

// SetCanonicalURL sets the canonical URL for a content item
func (s *Service) SetCanonicalURL(contentID, canonicalURL string) error {
	// Validate content exists
	_, err := s.content.GetContentByID(contentID)
	if err != nil {
		return fmt.Errorf("content not found: %w", err)
	}

	// Update SEO fields
	updateReq := content.UpdateContentRequest{
		ID:           contentID,
		CanonicalURL: &canonicalURL,
	}

	_, err = s.content.UpdateContent(contentID, updateReq)
	if err != nil {
		return fmt.Errorf("failed to set canonical URL: %w", err)
	}

	return nil
}

// MarkAsSyndicated marks content as syndicated and optionally sets the original source URL
func (s *Service) MarkAsSyndicated(contentID string, isSyndicated bool, originalSourceURL string) error {
	// Validate content exists
	_, err := s.content.GetContentByID(contentID)
	if err != nil {
		return fmt.Errorf("content not found: %w", err)
	}

	// Update SEO fields
	updateReq := content.UpdateContentRequest{
		ID:           contentID,
		IsSyndicated: &isSyndicated,
	}

	if originalSourceURL != "" {
		updateReq.OriginalSourceURL = &originalSourceURL
	}

	_, err = s.content.UpdateContent(contentID, updateReq)
	if err != nil {
		return fmt.Errorf("failed to mark as syndicated: %w", err)
	}

	return nil
}

// SetRobotsDirective sets the robots meta directive for content
func (s *Service) SetRobotsDirective(contentID, metaRobots string) error {
	// Validate content exists
	_, err := s.content.GetContentByID(contentID)
	if err != nil {
		return fmt.Errorf("content not found: %w", err)
	}

	// Validate robots directive
	validDirectives := map[string]bool{
		"index,follow":    true,
		"noindex,follow":  true,
		"index,nofollow":  true,
		"noindex,nofollow": true,
	}

	if !validDirectives[metaRobots] {
		return fmt.Errorf("invalid robots directive: %s", metaRobots)
	}

	// Update SEO fields
	updateReq := content.UpdateContentRequest{
		ID:         contentID,
		MetaRobots: &metaRobots,
	}

	_, err = s.content.UpdateContent(contentID, updateReq)
	if err != nil {
		return fmt.Errorf("failed to set robots directive: %w", err)
	}

	return nil
}

// GetSEOStatus returns SEO status information for content
func (s *Service) GetSEOStatus(filterType string, filterPublished *bool, limit, offset int) (*SEOStatusResponse, error) {
	// Build list request
	listReq := content.ListContentRequest{
		Limit:  limit,
		Offset: offset,
	}

	// Apply type filter
	if filterType != "" && filterType != "all" {
		switch filterType {
		case "blog":
			listReq.Type = content.ContentTypeBlog
		case "page":
			listReq.Type = content.ContentTypePage
		default:
			return nil, fmt.Errorf("invalid filter type: %s", filterType)
		}
	}

	// Apply published filter
	if filterPublished != nil {
		listReq.Published = filterPublished
	}

	// Get content list
	items, total, err := s.content.ListContent(listReq)
	if err != nil {
		return nil, fmt.Errorf("failed to get content list: %w", err)
	}

	// Build response
	response := &SEOStatusResponse{
		Content: make([]ContentSEOInfo, len(items)),
		Total:   total,
	}

	for i, item := range items {
		response.Content[i] = ContentSEOInfo{
			ID:                item.ID,
			Title:             item.Title,
			Slug:              item.Slug,
			Type:              string(item.Type),
			Published:         item.Published,
			CanonicalURL:      item.CanonicalURL,
			IsSyndicated:      item.IsSyndicated,
			OriginalSourceURL: item.OriginalSourceURL,
			MetaRobots:        item.MetaRobots,
			CreatedAt:         item.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			UpdatedAt:         item.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}

		// Count statistics
		if item.IsSyndicated {
			response.SyndicatedCount++
		}
		if item.MetaRobots == "noindex,follow" || item.MetaRobots == "noindex,nofollow" {
			response.NoIndexCount++
		}
		if item.CanonicalURL != nil && *item.CanonicalURL != "" {
			response.CustomCanonical++
		}
	}

	return response, nil
}

// BulkUpdateSEO performs bulk SEO updates on multiple content items
func (s *Service) BulkUpdateSEO(req SEOBulkUpdateRequest) error {
	var contentIDs []string

	// If specific content IDs are provided, use those
	if len(req.ContentIDs) > 0 {
		contentIDs = req.ContentIDs
	} else {
		// Otherwise, get content IDs based on filters
		listReq := content.ListContentRequest{
			Limit:  1000, // Large limit for bulk operations
			Offset: 0,
		}

		// Apply type filter
		if req.FilterType != "" && req.FilterType != "all" {
			switch req.FilterType {
			case "blog":
				listReq.Type = content.ContentTypeBlog
			case "page":
				listReq.Type = content.ContentTypePage
			default:
				return fmt.Errorf("invalid filter type: %s", req.FilterType)
			}
		}

		// Apply published filter
		if req.FilterPublished != nil {
			listReq.Published = req.FilterPublished
		}

		// Get content list
		items, _, err := s.content.ListContent(listReq)
		if err != nil {
			return fmt.Errorf("failed to get content list for bulk update: %w", err)
		}

		contentIDs = make([]string, len(items))
		for i, item := range items {
			contentIDs[i] = item.ID
		}
	}

	// Perform bulk update
	updateReq := content.UpdateContentRequest{
		IDs: contentIDs,
	}

	// Set fields to update
	if req.CanonicalURL != "" {
		updateReq.CanonicalURL = &req.CanonicalURL
	}
	if req.IsSyndicated != nil {
		updateReq.IsSyndicated = req.IsSyndicated
	}
	if req.MetaRobots != "" {
		// Validate robots directive
		validDirectives := map[string]bool{
			"index,follow":    true,
			"noindex,follow":  true,
			"index,nofollow":  true,
			"noindex,nofollow": true,
		}

		if !validDirectives[req.MetaRobots] {
			return fmt.Errorf("invalid robots directive: %s", req.MetaRobots)
		}

		updateReq.MetaRobots = &req.MetaRobots
	}

	// For now, update each content individually
	// In a real implementation, you'd want a proper bulk update method
	for _, contentID := range contentIDs {
		if _, err := s.content.UpdateContent(contentID, updateReq); err != nil {
			return fmt.Errorf("failed to update content %s: %w", contentID, err)
		}
	}

	return nil
}