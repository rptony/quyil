package content

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// CreateTag creates a new tag
func (s *Service) CreateTag(name, slug, description, color string) (*Tag, error) {
	// Generate slug if not provided
	if slug == "" {
		slug = s.generateSlug(name)
	}

	// Ensure slug is unique
	uniqueSlug, err := s.ensureUniqueTagSlug(slug, "")
	if err != nil {
		return nil, fmt.Errorf("failed to ensure unique slug: %w", err)
	}

	// Generate tag ID
	tagID := fmt.Sprintf("tag_%d", time.Now().UnixNano())

	// Insert tag
	query := `
		INSERT INTO tags (id, name, slug, description, color, created_at, updated_at) 
		VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
		RETURNING id, name, slug, description, color, created_at, updated_at`

	var tag Tag
	var desc, col sql.NullString

	// Handle optional fields
	var descPtr, colorPtr interface{}
	if description != "" {
		descPtr = description
	} else {
		descPtr = nil
	}
	if color != "" {
		colorPtr = color
	} else {
		colorPtr = nil
	}

	err = s.db.QueryRow(query, tagID, name, uniqueSlug, descPtr, colorPtr).Scan(
		&tag.ID, &tag.Name, &tag.Slug, &desc, &col,
		&tag.CreatedAt, &tag.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create tag: %w", err)
	}

	// Handle nullable fields
	if desc.Valid {
		tag.Description = &desc.String
	}
	if col.Valid {
		tag.Color = &col.String
	}

	return &tag, nil
}

// GetTagByID retrieves a tag by ID
func (s *Service) GetTagByID(id string) (*Tag, error) {
	query := `
		SELECT id, name, slug, description, color, created_at, updated_at
		FROM tags 
		WHERE id = $1`

	var tag Tag
	var description, color sql.NullString

	err := s.db.QueryRow(query, id).Scan(
		&tag.ID, &tag.Name, &tag.Slug, &description, &color,
		&tag.CreatedAt, &tag.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get tag: %w", err)
	}

	// Handle nullable fields
	if description.Valid {
		tag.Description = &description.String
	}
	if color.Valid {
		tag.Color = &color.String
	}

	return &tag, nil
}

// GetTagBySlug retrieves a tag by slug
func (s *Service) GetTagBySlug(slug string) (*Tag, error) {
	query := `
		SELECT id, name, slug, description, color, created_at, updated_at
		FROM tags 
		WHERE slug = $1`

	var tag Tag
	var description, color sql.NullString

	err := s.db.QueryRow(query, slug).Scan(
		&tag.ID, &tag.Name, &tag.Slug, &description, &color,
		&tag.CreatedAt, &tag.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get tag: %w", err)
	}

	// Handle nullable fields
	if description.Valid {
		tag.Description = &description.String
	}
	if color.Valid {
		tag.Color = &color.String
	}

	return &tag, nil
}

// ListTags lists tags with optional filters
func (s *Service) ListTags(limit, offset int) ([]Tag, error) {
	baseQuery := `
		SELECT id, name, slug, description, color, created_at, updated_at
		FROM tags
		ORDER BY name ASC`

	args := []interface{}{}
	argIndex := 1

	// Add pagination
	if limit > 0 {
		baseQuery += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, limit)
		argIndex++
	}
	if offset > 0 {
		baseQuery += fmt.Sprintf(" OFFSET $%d", argIndex)
		args = append(args, offset)
	}

	rows, err := s.db.Query(baseQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list tags: %w", err)
	}
	defer rows.Close()

	var tags []Tag
	for rows.Next() {
		var tag Tag
		var description, color sql.NullString

		err := rows.Scan(
			&tag.ID, &tag.Name, &tag.Slug, &description, &color,
			&tag.CreatedAt, &tag.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan tag: %w", err)
		}

		// Handle nullable fields
		if description.Valid {
			tag.Description = &description.String
		}
		if color.Valid {
			tag.Color = &color.String
		}

		tags = append(tags, tag)
	}

	return tags, rows.Err()
}

// UpdateTag updates a tag
func (s *Service) UpdateTag(id, name, slug, description, color string) (*Tag, error) {
	// Build dynamic update query
	setParts := []string{}
	args := []interface{}{}
	argIndex := 1

	if name != "" {
		setParts = append(setParts, fmt.Sprintf("name = $%d", argIndex))
		args = append(args, name)
		argIndex++
	}

	if slug != "" {
		uniqueSlug, err := s.ensureUniqueTagSlug(slug, id)
		if err != nil {
			return nil, fmt.Errorf("failed to ensure unique slug: %w", err)
		}
		setParts = append(setParts, fmt.Sprintf("slug = $%d", argIndex))
		args = append(args, uniqueSlug)
		argIndex++
	}

	// Handle description (empty string means set to NULL)
	setParts = append(setParts, fmt.Sprintf("description = $%d", argIndex))
	if description == "" {
		args = append(args, nil)
	} else {
		args = append(args, description)
	}
	argIndex++

	// Handle color (empty string means set to NULL)
	setParts = append(setParts, fmt.Sprintf("color = $%d", argIndex))
	if color == "" {
		args = append(args, nil)
	} else {
		args = append(args, color)
	}
	argIndex++

	if len(setParts) == 0 {
		return s.GetTagByID(id)
	}

	// Add updated_at
	setParts = append(setParts, "updated_at = NOW()")

	// Add WHERE clause
	args = append(args, id)
	whereClause := fmt.Sprintf("id = $%d", argIndex)

	query := fmt.Sprintf("UPDATE tags SET %s WHERE %s", strings.Join(setParts, ", "), whereClause)

	_, err := s.db.Exec(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to update tag: %w", err)
	}

	return s.GetTagByID(id)
}

// DeleteTag deletes a tag
func (s *Service) DeleteTag(id string) error {
	// First, remove tag from all content
	_, err := s.db.Exec("DELETE FROM content_tags WHERE tag_id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to remove tag from content: %w", err)
	}

	// Delete the tag
	result, err := s.db.Exec("DELETE FROM tags WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete tag: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check deletion result: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("tag not found")
	}

	return nil
}

// GetTagsForContent retrieves all tags for a specific content item
func (s *Service) GetTagsForContent(contentID string) ([]Tag, error) {
	query := `
		SELECT t.id, t.name, t.slug, t.description, t.color, t.created_at, t.updated_at
		FROM tags t
		INNER JOIN content_tags ct ON t.id = ct.tag_id
		WHERE ct.content_id = $1
		ORDER BY t.name ASC`

	rows, err := s.db.Query(query, contentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tags for content: %w", err)
	}
	defer rows.Close()

	var tags []Tag
	for rows.Next() {
		var tag Tag
		var description, color sql.NullString

		err := rows.Scan(
			&tag.ID, &tag.Name, &tag.Slug, &description, &color,
			&tag.CreatedAt, &tag.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan tag: %w", err)
		}

		// Handle nullable fields
		if description.Valid {
			tag.Description = &description.String
		}
		if color.Valid {
			tag.Color = &color.String
		}

		tags = append(tags, tag)
	}

	return tags, rows.Err()
}

// GetContentCountByTag returns the number of content items for each tag
func (s *Service) GetContentCountByTag() (map[string]int, error) {
	query := `
		SELECT t.id, COUNT(ct.content_id) as content_count
		FROM tags t
		LEFT JOIN content_tags ct ON t.id = ct.tag_id
		GROUP BY t.id`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get content count by tag: %w", err)
	}
	defer rows.Close()

	counts := make(map[string]int)
	for rows.Next() {
		var tagID string
		var count int

		err := rows.Scan(&tagID, &count)
		if err != nil {
			return nil, fmt.Errorf("failed to scan tag count: %w", err)
		}

		counts[tagID] = count
	}

	return counts, rows.Err()
}

// GetPopularTags returns the most popular tags by content count
func (s *Service) GetPopularTags(limit int) ([]Tag, error) {
	query := `
		SELECT t.id, t.name, t.slug, t.description, t.color, t.created_at, t.updated_at,
			COUNT(ct.content_id) as content_count
		FROM tags t
		LEFT JOIN content_tags ct ON t.id = ct.tag_id
		LEFT JOIN content c ON ct.content_id = c.id AND c.published = true
		GROUP BY t.id, t.name, t.slug, t.description, t.color, t.created_at, t.updated_at
		ORDER BY content_count DESC, t.name ASC`

	args := []interface{}{}
	if limit > 0 {
		query += " LIMIT $1"
		args = append(args, limit)
	}

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get popular tags: %w", err)
	}
	defer rows.Close()

	var tags []Tag
	for rows.Next() {
		var tag Tag
		var description, color sql.NullString
		var contentCount int

		err := rows.Scan(
			&tag.ID, &tag.Name, &tag.Slug, &description, &color,
			&tag.CreatedAt, &tag.UpdatedAt, &contentCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan popular tag: %w", err)
		}

		// Handle nullable fields
		if description.Valid {
			tag.Description = &description.String
		}
		if color.Valid {
			tag.Color = &color.String
		}

		tags = append(tags, tag)
	}

	return tags, rows.Err()
}

// ensureUniqueTagSlug ensures the tag slug is unique in the database
func (s *Service) ensureUniqueTagSlug(slug string, excludeID string) (string, error) {
	baseSlug := slug
	counter := 1

	for {
		var exists bool
		var query string
		var args []interface{}

		if excludeID != "" {
			query = "SELECT EXISTS(SELECT 1 FROM tags WHERE slug = $1 AND id != $2)"
			args = []interface{}{slug, excludeID}
		} else {
			query = "SELECT EXISTS(SELECT 1 FROM tags WHERE slug = $1)"
			args = []interface{}{slug}
		}

		err := s.db.QueryRow(query, args...).Scan(&exists)
		if err != nil {
			return "", fmt.Errorf("failed to check tag slug uniqueness: %w", err)
		}

		if !exists {
			return slug, nil
		}

		counter++
		slug = fmt.Sprintf("%s-%d", baseSlug, counter)
	}
}