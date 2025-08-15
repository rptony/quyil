package content

import (
	"fmt"
	"log"
	"time"
)

// CreateContent creates a new content item
func (s *Service) CreateContent(req CreateContentRequest) (*Content, error) {
	// Generate slug if not provided
	slug := req.Slug
	if slug == "" {
		slug = s.generateSlug(req.Title)
	}

	// Ensure slug is unique
	uniqueSlug, err := s.ensureUniqueSlug(slug, "")
	if err != nil {
		return nil, fmt.Errorf("failed to ensure unique slug: %w", err)
	}

	// Clear existing homepage if this is set as homepage
	if req.IsHomepage {
		if err := s.clearExistingHomepage(); err != nil {
			return nil, fmt.Errorf("failed to clear existing homepage: %w", err)
		}
	}

	// Convert markdown to HTML
	html, _ := s.markdown.ToHTML(req.Content)

	// Generate content ID
	contentID := fmt.Sprintf("content_%d", time.Now().UnixNano())

	// Insert content
	query := `
		INSERT INTO content (
			id, title, slug, markdown, html, type, author_id, published, 
			route_path, template_name, show_in_nav, nav_order, nav_parent_id, 
			is_homepage, is_listing_page, listing_type, listing_limit, 
			featured_image_id, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, NOW(), NOW()
		)
		RETURNING id, created_at, updated_at`

	var content Content
	err = s.db.QueryRow(query,
		contentID, req.Title, uniqueSlug, req.Content, html, req.Type, req.AuthorID, req.Published,
		req.RoutePath, req.TemplateName, req.ShowInNav, req.NavOrder, req.NavParentID,
		req.IsHomepage, req.IsListingPage, req.ListingType, req.ListingLimit, req.FeaturedImageID,
	).Scan(&content.ID, &content.CreatedAt, &content.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create content: %w", err)
	}

	// Populate the content struct
	content.Title = req.Title
	content.Slug = uniqueSlug
	content.Markdown = req.Content
	content.HTML = html
	content.Type = req.Type
	content.AuthorID = req.AuthorID
	content.Published = req.Published
	content.RoutePath = req.RoutePath
	content.TemplateName = req.TemplateName
	content.ShowInNav = req.ShowInNav
	content.NavOrder = req.NavOrder
	content.NavParentID = req.NavParentID
	content.IsHomepage = req.IsHomepage
	content.IsListingPage = req.IsListingPage
	content.ListingType = req.ListingType
	content.ListingLimit = req.ListingLimit
	content.FeaturedImageID = req.FeaturedImageID

	// Assign categories and tags if provided
	if len(req.CategoryIDs) > 0 {
		if err := s.assignContentCategories(content.ID, req.CategoryIDs); err != nil {
			log.Printf("Failed to assign categories: %v", err)
		}
	}

	if len(req.TagIDs) > 0 {
		if err := s.assignContentTags(content.ID, req.TagIDs); err != nil {
			log.Printf("Failed to assign tags: %v", err)
		}
	}

	// Generate embedding if service is available and content is published
	if s.embedding != nil && s.embedding.IsEnabled() && req.Published {
		// TODO: Generate embeddings when embedding service API is clarified
		log.Printf("Embedding generation skipped for content %s - embedding API needs update", content.ID)
	}

	return &content, nil
}

// UpdateContent updates an existing content item
func (s *Service) UpdateContent(id string, req UpdateContentRequest) (*Content, error) {
	// Build dynamic update query
	setParts := []string{}
	args := []interface{}{}
	argIndex := 1

	if req.Title != nil {
		setParts = append(setParts, fmt.Sprintf("title = $%d", argIndex))
		args = append(args, *req.Title)
		argIndex++
	}

	if req.Content != nil {
		html, _ := s.markdown.ToHTML(*req.Content)
		setParts = append(setParts, fmt.Sprintf("markdown = $%d, html = $%d", argIndex, argIndex+1))
		args = append(args, *req.Content, html)
		argIndex += 2
	}

	if req.Type != nil {
		setParts = append(setParts, fmt.Sprintf("type = $%d", argIndex))
		args = append(args, *req.Type)
		argIndex++
	}

	if req.Slug != nil {
		uniqueSlug, err := s.ensureUniqueSlug(*req.Slug, id)
		if err != nil {
			return nil, fmt.Errorf("failed to ensure unique slug: %w", err)
		}
		setParts = append(setParts, fmt.Sprintf("slug = $%d", argIndex))
		args = append(args, uniqueSlug)
		argIndex++
	}

	if req.Published != nil {
		setParts = append(setParts, fmt.Sprintf("published = $%d", argIndex))
		args = append(args, *req.Published)
		argIndex++
	}

	if req.IsHomepage != nil && *req.IsHomepage {
		if err := s.clearExistingHomepage(); err != nil {
			return nil, fmt.Errorf("failed to clear existing homepage: %w", err)
		}
	}

	// Add other fields...
	if req.IsHomepage != nil {
		setParts = append(setParts, fmt.Sprintf("is_homepage = $%d", argIndex))
		args = append(args, *req.IsHomepage)
		argIndex++
	}

	if len(setParts) == 0 {
		return s.GetContentByID(id)
	}

	// Add updated_at
	setParts = append(setParts, "updated_at = NOW()")

	// Add WHERE clause
	args = append(args, id)
	whereClause := fmt.Sprintf("id = $%d", argIndex)

	query := fmt.Sprintf("UPDATE content SET %s WHERE %s", 
		fmt.Sprintf("%s", setParts[0]), whereClause)

	for i := 1; i < len(setParts); i++ {
		query = fmt.Sprintf("UPDATE content SET %s, %s WHERE %s", 
			setParts[0], setParts[i], whereClause)
	}

	_, err := s.db.Exec(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to update content: %w", err)
	}

	// Handle category and tag updates
	if req.CategoryIDs != nil {
		// Remove existing categories
		_, err := s.db.Exec("DELETE FROM content_categories WHERE content_id = $1", id)
		if err != nil {
			return nil, fmt.Errorf("failed to remove existing categories: %w", err)
		}
		
		// Assign new categories
		if len(*req.CategoryIDs) > 0 {
			if err := s.assignContentCategories(id, *req.CategoryIDs); err != nil {
				return nil, fmt.Errorf("failed to assign categories: %w", err)
			}
		}
	}

	if req.TagIDs != nil {
		// Remove existing tags
		_, err := s.db.Exec("DELETE FROM content_tags WHERE content_id = $1", id)
		if err != nil {
			return nil, fmt.Errorf("failed to remove existing tags: %w", err)
		}
		
		// Assign new tags
		if len(*req.TagIDs) > 0 {
			if err := s.assignContentTags(id, *req.TagIDs); err != nil {
				return nil, fmt.Errorf("failed to assign tags: %w", err)
			}
		}
	}

	// Regenerate embedding if content was updated and published
	if s.embedding != nil && s.embedding.IsEnabled() && req.Content != nil {
		// TODO: Regenerate embeddings when embedding service API is clarified
		log.Printf("Embedding regeneration skipped for content %s - embedding API needs update", id)
	}

	return s.GetContentByID(id)
}

// DeleteContent deletes content by ID
func (s *Service) DeleteContent(id string) error {
	// Delete associated embeddings first
	if s.embedding != nil && s.embedding.IsEnabled() {
		if err := s.embedding.DeleteContentEmbedding(id); err != nil {
			log.Printf("Failed to delete embedding for content %s: %v", id, err)
		}
	}

	// Delete content categories and tags
	_, err := s.db.Exec("DELETE FROM content_categories WHERE content_id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete content categories: %w", err)
	}

	_, err = s.db.Exec("DELETE FROM content_tags WHERE content_id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete content tags: %w", err)
	}

	// Delete content
	result, err := s.db.Exec("DELETE FROM content WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete content: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check deletion result: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("content not found")
	}

	return nil
}

// assignContentCategories assigns categories to content
func (s *Service) assignContentCategories(contentID string, categoryIDs []string) error {
	for _, categoryID := range categoryIDs {
		_, err := s.db.Exec("INSERT INTO content_categories (content_id, category_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", 
			contentID, categoryID)
		if err != nil {
			return fmt.Errorf("failed to assign category %s to content %s: %w", categoryID, contentID, err)
		}
	}
	return nil
}

// assignContentTags assigns tags to content
func (s *Service) assignContentTags(contentID string, tagIDs []string) error {
	for _, tagID := range tagIDs {
		_, err := s.db.Exec("INSERT INTO content_tags (content_id, tag_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", 
			contentID, tagID)
		if err != nil {
			return fmt.Errorf("failed to assign tag %s to content %s: %w", tagID, contentID, err)
		}
	}
	return nil
}