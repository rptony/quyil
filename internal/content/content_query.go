package content

import (
	"database/sql"
	"fmt"
	"log"
	"strings"
)

// GetContentByID retrieves content by ID
func (s *Service) GetContentByID(id string) (*Content, error) {
	query := `
		SELECT id, title, slug, markdown, html, type, author_id, published, 
			route_path, template_name, show_in_nav, nav_order, nav_parent_id,
			is_homepage, is_listing_page, listing_type, listing_limit, 
			featured_image_id, canonical_url, is_syndicated, original_source_url, 
			meta_robots, created_at, updated_at
		FROM content 
		WHERE id = $1`

	var content Content
	var routePath, templateName, navParentID, listingType, featuredImageID, canonicalURL, originalSourceURL sql.NullString
	var listingLimit sql.NullInt64

	err := s.db.QueryRow(query, id).Scan(
		&content.ID, &content.Title, &content.Slug, &content.Markdown, &content.HTML,
		&content.Type, &content.AuthorID, &content.Published, &routePath, &templateName,
		&content.ShowInNav, &content.NavOrder, &navParentID, &content.IsHomepage,
		&content.IsListingPage, &listingType, &listingLimit, &featuredImageID,
		&canonicalURL, &content.IsSyndicated, &originalSourceURL, &content.MetaRobots,
		&content.CreatedAt, &content.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get content: %w", err)
	}

	// Handle nullable fields
	if routePath.Valid {
		content.RoutePath = &routePath.String
	}
	if templateName.Valid {
		content.TemplateName = &templateName.String
	}
	if navParentID.Valid {
		content.NavParentID = &navParentID.String
	}
	if listingType.Valid {
		content.ListingType = &listingType.String
	}
	if listingLimit.Valid {
		intVal := int(listingLimit.Int64)
		content.ListingLimit = &intVal
	}
	if featuredImageID.Valid {
		content.FeaturedImageID = &featuredImageID.String
	}
	if canonicalURL.Valid {
		content.CanonicalURL = &canonicalURL.String
	}
	if originalSourceURL.Valid {
		content.OriginalSourceURL = &originalSourceURL.String
	}

	// Load categories and tags
	if err := s.loadContentRelations(&content); err != nil {
		log.Printf("Failed to load content relations: %v", err)
	}

	return &content, nil
}

// GetContentBySlug retrieves content by slug
func (s *Service) GetContentBySlug(slug string) (*Content, error) {
	query := `
		SELECT id, title, slug, markdown, html, type, author_id, published, 
			route_path, template_name, show_in_nav, nav_order, nav_parent_id,
			is_homepage, is_listing_page, listing_type, listing_limit, 
			featured_image_id, canonical_url, is_syndicated, original_source_url, 
			meta_robots, created_at, updated_at
		FROM content 
		WHERE slug = $1`

	var content Content
	var routePath, templateName, navParentID, listingType, featuredImageID, canonicalURL, originalSourceURL sql.NullString
	var listingLimit sql.NullInt64

	err := s.db.QueryRow(query, slug).Scan(
		&content.ID, &content.Title, &content.Slug, &content.Markdown, &content.HTML,
		&content.Type, &content.AuthorID, &content.Published, &routePath, &templateName,
		&content.ShowInNav, &content.NavOrder, &navParentID, &content.IsHomepage,
		&content.IsListingPage, &listingType, &listingLimit, &featuredImageID,
		&canonicalURL, &content.IsSyndicated, &originalSourceURL, &content.MetaRobots,
		&content.CreatedAt, &content.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get content: %w", err)
	}

	// Handle nullable fields
	if routePath.Valid {
		content.RoutePath = &routePath.String
	}
	if templateName.Valid {
		content.TemplateName = &templateName.String
	}
	if navParentID.Valid {
		content.NavParentID = &navParentID.String
	}
	if listingType.Valid {
		content.ListingType = &listingType.String
	}
	if listingLimit.Valid {
		intVal := int(listingLimit.Int64)
		content.ListingLimit = &intVal
	}
	if featuredImageID.Valid {
		content.FeaturedImageID = &featuredImageID.String
	}
	if canonicalURL.Valid {
		content.CanonicalURL = &canonicalURL.String
	}
	if originalSourceURL.Valid {
		content.OriginalSourceURL = &originalSourceURL.String
	}

	// Load categories and tags
	if err := s.loadContentRelations(&content); err != nil {
		log.Printf("Failed to load content relations: %v", err)
	}

	return &content, nil
}

// GetContentByRoute retrieves content by route path
func (s *Service) GetContentByRoute(path string) (*Content, error) {
	query := `
		SELECT id, title, slug, markdown, html, type, author_id, published, 
			route_path, template_name, show_in_nav, nav_order, nav_parent_id,
			is_homepage, is_listing_page, listing_type, listing_limit, 
			featured_image_id, canonical_url, is_syndicated, original_source_url, 
			meta_robots, created_at, updated_at
		FROM content 
		WHERE route_path = $1 AND published = true`

	var content Content
	var routePath, templateName, navParentID, listingType, featuredImageID, canonicalURL, originalSourceURL sql.NullString
	var listingLimit sql.NullInt64

	err := s.db.QueryRow(query, path).Scan(
		&content.ID, &content.Title, &content.Slug, &content.Markdown, &content.HTML,
		&content.Type, &content.AuthorID, &content.Published, &routePath, &templateName,
		&content.ShowInNav, &content.NavOrder, &navParentID, &content.IsHomepage,
		&content.IsListingPage, &listingType, &listingLimit, &featuredImageID,
		&canonicalURL, &content.IsSyndicated, &originalSourceURL, &content.MetaRobots,
		&content.CreatedAt, &content.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get content: %w", err)
	}

	// Handle nullable fields
	if routePath.Valid {
		content.RoutePath = &routePath.String
	}
	if templateName.Valid {
		content.TemplateName = &templateName.String
	}
	if navParentID.Valid {
		content.NavParentID = &navParentID.String
	}
	if listingType.Valid {
		content.ListingType = &listingType.String
	}
	if listingLimit.Valid {
		intVal := int(listingLimit.Int64)
		content.ListingLimit = &intVal
	}
	if featuredImageID.Valid {
		content.FeaturedImageID = &featuredImageID.String
	}
	if canonicalURL.Valid {
		content.CanonicalURL = &canonicalURL.String
	}
	if originalSourceURL.Valid {
		content.OriginalSourceURL = &originalSourceURL.String
	}

	// Load categories and tags
	if err := s.loadContentRelations(&content); err != nil {
		log.Printf("Failed to load content relations: %v", err)
	}

	return &content, nil
}

// GetHomepage retrieves the homepage content
func (s *Service) GetHomepage() (*Content, error) {
	query := `
		SELECT id, title, slug, markdown, html, type, author_id, published, 
			route_path, template_name, show_in_nav, nav_order, nav_parent_id,
			is_homepage, is_listing_page, listing_type, listing_limit, 
			featured_image_id, canonical_url, is_syndicated, original_source_url, 
			meta_robots, created_at, updated_at
		FROM content 
		WHERE is_homepage = true AND published = true 
		LIMIT 1`

	var content Content
	var routePath, templateName, navParentID, listingType, featuredImageID, canonicalURL, originalSourceURL sql.NullString
	var listingLimit sql.NullInt64

	err := s.db.QueryRow(query).Scan(
		&content.ID, &content.Title, &content.Slug, &content.Markdown, &content.HTML,
		&content.Type, &content.AuthorID, &content.Published, &routePath, &templateName,
		&content.ShowInNav, &content.NavOrder, &navParentID, &content.IsHomepage,
		&content.IsListingPage, &listingType, &listingLimit, &featuredImageID,
		&canonicalURL, &content.IsSyndicated, &originalSourceURL, &content.MetaRobots,
		&content.CreatedAt, &content.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get homepage: %w", err)
	}

	// Handle nullable fields
	if routePath.Valid {
		content.RoutePath = &routePath.String
	}
	if templateName.Valid {
		content.TemplateName = &templateName.String
	}
	if navParentID.Valid {
		content.NavParentID = &navParentID.String
	}
	if listingType.Valid {
		content.ListingType = &listingType.String
	}
	if listingLimit.Valid {
		intVal := int(listingLimit.Int64)
		content.ListingLimit = &intVal
	}
	if featuredImageID.Valid {
		content.FeaturedImageID = &featuredImageID.String
	}
	if canonicalURL.Valid {
		content.CanonicalURL = &canonicalURL.String
	}
	if originalSourceURL.Valid {
		content.OriginalSourceURL = &originalSourceURL.String
	}

	// Load categories and tags
	if err := s.loadContentRelations(&content); err != nil {
		log.Printf("Failed to load content relations: %v", err)
	}

	return &content, nil
}

// GetNavigationItems retrieves navigation items
func (s *Service) GetNavigationItems() ([]Content, error) {
	query := `
		SELECT id, title, slug, markdown, html, type, author_id, published, 
			route_path, template_name, show_in_nav, nav_order, nav_parent_id,
			is_homepage, is_listing_page, listing_type, listing_limit, 
			featured_image_id, canonical_url, is_syndicated, original_source_url, 
			meta_robots, created_at, updated_at
		FROM content 
		WHERE show_in_nav = true AND published = true
		ORDER BY nav_order ASC, title ASC`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get navigation items: %w", err)
	}
	defer rows.Close()

	var contents []Content
	for rows.Next() {
		var content Content
		var routePath, templateName, navParentID, listingType, featuredImageID, canonicalURL, originalSourceURL sql.NullString
		var listingLimit sql.NullInt64

		err := rows.Scan(
			&content.ID, &content.Title, &content.Slug, &content.Markdown, &content.HTML,
			&content.Type, &content.AuthorID, &content.Published, &routePath, &templateName,
			&content.ShowInNav, &content.NavOrder, &navParentID, &content.IsHomepage,
			&content.IsListingPage, &listingType, &listingLimit, &featuredImageID,
			&canonicalURL, &content.IsSyndicated, &originalSourceURL, &content.MetaRobots,
			&content.CreatedAt, &content.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan navigation content: %w", err)
		}

		// Handle nullable fields
		if routePath.Valid {
			content.RoutePath = &routePath.String
		}
		if templateName.Valid {
			content.TemplateName = &templateName.String
		}
		if navParentID.Valid {
			content.NavParentID = &navParentID.String
		}
		if listingType.Valid {
			content.ListingType = &listingType.String
		}
		if listingLimit.Valid {
			intVal := int(listingLimit.Int64)
			content.ListingLimit = &intVal
		}
		if featuredImageID.Valid {
			content.FeaturedImageID = &featuredImageID.String
		}
		if canonicalURL.Valid {
			content.CanonicalURL = &canonicalURL.String
		}
		if originalSourceURL.Valid {
			content.OriginalSourceURL = &originalSourceURL.String
		}

		contents = append(contents, content)
	}

	return contents, rows.Err()
}

// ListContent lists content based on request criteria
func (s *Service) ListContent(req ListContentRequest) ([]Content, int, error) {
	baseQuery := `
		SELECT c.id, c.title, c.slug, c.markdown, c.html, c.type, c.author_id, c.published, 
			c.route_path, c.template_name, c.show_in_nav, c.nav_order, c.nav_parent_id,
			c.is_homepage, c.is_listing_page, c.listing_type, c.listing_limit, 
			c.featured_image_id, c.canonical_url, c.is_syndicated, c.original_source_url, 
			c.meta_robots, c.created_at, c.updated_at
		FROM content c`

	countQuery := "SELECT COUNT(*) FROM content c"

	whereConditions := []string{}
	args := []interface{}{}
	argIndex := 1

	// Type filter
	if req.Type != "" {
		whereConditions = append(whereConditions, fmt.Sprintf("c.type = $%d", argIndex))
		args = append(args, req.Type)
		argIndex++
	}

	// Published filter
	if req.Published != nil {
		whereConditions = append(whereConditions, fmt.Sprintf("c.published = $%d", argIndex))
		args = append(args, *req.Published)
		argIndex++
	}

	// Category filters
	if len(req.CategoryIDs) > 0 {
		placeholders := make([]string, len(req.CategoryIDs))
		for i, categoryID := range req.CategoryIDs {
			placeholders[i] = fmt.Sprintf("$%d", argIndex)
			args = append(args, categoryID)
			argIndex++
		}
		baseQuery += " INNER JOIN content_categories cc ON c.id = cc.content_id"
		countQuery += " INNER JOIN content_categories cc ON c.id = cc.content_id"
		whereConditions = append(whereConditions, fmt.Sprintf("cc.category_id IN (%s)", strings.Join(placeholders, ",")))
	}

	if req.CategorySlug != "" {
		baseQuery += " INNER JOIN content_categories cc ON c.id = cc.content_id INNER JOIN categories cat ON cc.category_id = cat.id"
		countQuery += " INNER JOIN content_categories cc ON c.id = cc.content_id INNER JOIN categories cat ON cc.category_id = cat.id"
		whereConditions = append(whereConditions, fmt.Sprintf("cat.slug = $%d", argIndex))
		args = append(args, req.CategorySlug)
		argIndex++
	}

	// Tag filters
	if len(req.TagIDs) > 0 {
		placeholders := make([]string, len(req.TagIDs))
		for i, tagID := range req.TagIDs {
			placeholders[i] = fmt.Sprintf("$%d", argIndex)
			args = append(args, tagID)
			argIndex++
		}
		baseQuery += " INNER JOIN content_tags ct ON c.id = ct.content_id"
		countQuery += " INNER JOIN content_tags ct ON c.id = ct.content_id"
		whereConditions = append(whereConditions, fmt.Sprintf("ct.tag_id IN (%s)", strings.Join(placeholders, ",")))
	}

	if req.TagSlug != "" {
		baseQuery += " INNER JOIN content_tags ct ON c.id = ct.content_id INNER JOIN tags t ON ct.tag_id = t.id"
		countQuery += " INNER JOIN content_tags ct ON c.id = ct.content_id INNER JOIN tags t ON ct.tag_id = t.id"
		whereConditions = append(whereConditions, fmt.Sprintf("t.slug = $%d", argIndex))
		args = append(args, req.TagSlug)
		argIndex++
	}

	// Build WHERE clause
	if len(whereConditions) > 0 {
		whereClause := " WHERE " + strings.Join(whereConditions, " AND ")
		baseQuery += whereClause
		countQuery += whereClause
	}

	// Get total count
	var total int
	err := s.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get content count: %w", err)
	}

	// Add ordering and pagination
	baseQuery += " ORDER BY c.created_at DESC"
	if req.Limit > 0 {
		baseQuery += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, req.Limit)
		argIndex++
	}
	if req.Offset > 0 {
		baseQuery += fmt.Sprintf(" OFFSET $%d", argIndex)
		args = append(args, req.Offset)
		argIndex++
	}

	// Execute query
	rows, err := s.db.Query(baseQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list content: %w", err)
	}
	defer rows.Close()

	var contents []Content
	for rows.Next() {
		var content Content
		var routePath, templateName, navParentID, listingType, featuredImageID, canonicalURL, originalSourceURL sql.NullString
		var listingLimit sql.NullInt64

		err := rows.Scan(
			&content.ID, &content.Title, &content.Slug, &content.Markdown, &content.HTML,
			&content.Type, &content.AuthorID, &content.Published, &routePath, &templateName,
			&content.ShowInNav, &content.NavOrder, &navParentID, &content.IsHomepage,
			&content.IsListingPage, &listingType, &listingLimit, &featuredImageID,
			&canonicalURL, &content.IsSyndicated, &originalSourceURL, &content.MetaRobots,
			&content.CreatedAt, &content.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan content: %w", err)
		}

		// Handle nullable fields
		if routePath.Valid {
			content.RoutePath = &routePath.String
		}
		if templateName.Valid {
			content.TemplateName = &templateName.String
		}
		if navParentID.Valid {
			content.NavParentID = &navParentID.String
		}
		if listingType.Valid {
			content.ListingType = &listingType.String
		}
		if listingLimit.Valid {
			intVal := int(listingLimit.Int64)
			content.ListingLimit = &intVal
		}
		if featuredImageID.Valid {
			content.FeaturedImageID = &featuredImageID.String
		}
		if canonicalURL.Valid {
			content.CanonicalURL = &canonicalURL.String
		}
		if originalSourceURL.Valid {
			content.OriginalSourceURL = &originalSourceURL.String
		}

		contents = append(contents, content)
	}

	return contents, total, rows.Err()
}

// loadContentRelations loads categories and tags for content
func (s *Service) loadContentRelations(content *Content) error {
	// Load categories
	categoryQuery := `
		SELECT c.id, c.name, c.slug, c.description, c.parent_id, c.color, c.created_at, c.updated_at
		FROM categories c
		INNER JOIN content_categories cc ON c.id = cc.category_id
		WHERE cc.content_id = $1`

	categoryRows, err := s.db.Query(categoryQuery, content.ID)
	if err != nil {
		return fmt.Errorf("failed to load categories: %w", err)
	}
	defer categoryRows.Close()

	var categories []Category
	for categoryRows.Next() {
		var category Category
		var description, parentID, color sql.NullString

		err := categoryRows.Scan(
			&category.ID, &category.Name, &category.Slug, &description, &parentID, &color,
			&category.CreatedAt, &category.UpdatedAt,
		)
		if err != nil {
			return fmt.Errorf("failed to scan category: %w", err)
		}

		if description.Valid {
			category.Description = &description.String
		}
		if parentID.Valid {
			category.ParentID = &parentID.String
		}
		if color.Valid {
			category.Color = &color.String
		}

		categories = append(categories, category)
	}
	content.Categories = categories

	// Load tags
	tagQuery := `
		SELECT t.id, t.name, t.slug, t.description, t.color, t.created_at, t.updated_at
		FROM tags t
		INNER JOIN content_tags ct ON t.id = ct.tag_id
		WHERE ct.content_id = $1`

	tagRows, err := s.db.Query(tagQuery, content.ID)
	if err != nil {
		return fmt.Errorf("failed to load tags: %w", err)
	}
	defer tagRows.Close()

	var tags []Tag
	for tagRows.Next() {
		var tag Tag
		var description, color sql.NullString

		err := tagRows.Scan(
			&tag.ID, &tag.Name, &tag.Slug, &description, &color,
			&tag.CreatedAt, &tag.UpdatedAt,
		)
		if err != nil {
			return fmt.Errorf("failed to scan tag: %w", err)
		}

		if description.Valid {
			tag.Description = &description.String
		}
		if color.Valid {
			tag.Color = &color.String
		}

		tags = append(tags, tag)
	}
	content.Tags = tags

	return nil
}