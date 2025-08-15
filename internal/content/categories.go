package content

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// CreateCategory creates a new category
func (s *Service) CreateCategory(name, slug, description, parentID, color string) (*Category, error) {
	// Generate slug if not provided
	if slug == "" {
		slug = s.generateSlug(name)
	}

	// Ensure slug is unique
	uniqueSlug, err := s.ensureUniqueCategorySlug(slug, "")
	if err != nil {
		return nil, fmt.Errorf("failed to ensure unique slug: %w", err)
	}

	// Generate category ID
	categoryID := fmt.Sprintf("category_%d", time.Now().UnixNano())

	// Insert category
	query := `
		INSERT INTO categories (id, name, slug, description, parent_id, color, created_at, updated_at) 
		VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
		RETURNING id, name, slug, description, parent_id, color, created_at, updated_at`

	var category Category
	var desc, parent, col sql.NullString

	// Handle optional fields
	var descPtr, parentPtr, colorPtr interface{}
	if description != "" {
		descPtr = description
	} else {
		descPtr = nil
	}
	if parentID != "" {
		parentPtr = parentID
	} else {
		parentPtr = nil
	}
	if color != "" {
		colorPtr = color
	} else {
		colorPtr = nil
	}

	err = s.db.QueryRow(query, categoryID, name, uniqueSlug, descPtr, parentPtr, colorPtr).Scan(
		&category.ID, &category.Name, &category.Slug, &desc, &parent, &col,
		&category.CreatedAt, &category.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create category: %w", err)
	}

	// Handle nullable fields
	if desc.Valid {
		category.Description = &desc.String
	}
	if parent.Valid {
		category.ParentID = &parent.String
	}
	if col.Valid {
		category.Color = &col.String
	}

	return &category, nil
}

// GetCategoryByID retrieves a category by ID
func (s *Service) GetCategoryByID(id string) (*Category, error) {
	query := `
		SELECT id, name, slug, description, parent_id, color, created_at, updated_at
		FROM categories 
		WHERE id = $1`

	var category Category
	var description, parentID, color sql.NullString

	err := s.db.QueryRow(query, id).Scan(
		&category.ID, &category.Name, &category.Slug, &description, &parentID, &color,
		&category.CreatedAt, &category.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get category: %w", err)
	}

	// Handle nullable fields
	if description.Valid {
		category.Description = &description.String
	}
	if parentID.Valid {
		category.ParentID = &parentID.String
	}
	if color.Valid {
		category.Color = &color.String
	}

	// Load children if requested
	children, err := s.getChildCategories(category.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to load child categories: %w", err)
	}
	category.Children = children

	return &category, nil
}

// GetCategoryBySlug retrieves a category by slug
func (s *Service) GetCategoryBySlug(slug string) (*Category, error) {
	query := `
		SELECT id, name, slug, description, parent_id, color, created_at, updated_at
		FROM categories 
		WHERE slug = $1`

	var category Category
	var description, parentID, color sql.NullString

	err := s.db.QueryRow(query, slug).Scan(
		&category.ID, &category.Name, &category.Slug, &description, &parentID, &color,
		&category.CreatedAt, &category.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get category: %w", err)
	}

	// Handle nullable fields
	if description.Valid {
		category.Description = &description.String
	}
	if parentID.Valid {
		category.ParentID = &parentID.String
	}
	if color.Valid {
		category.Color = &color.String
	}

	// Load children if requested
	children, err := s.getChildCategories(category.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to load child categories: %w", err)
	}
	category.Children = children

	return &category, nil
}

// ListCategories lists categories with optional parent filter
func (s *Service) ListCategories(parentID *string, limit, offset int) ([]Category, error) {
	baseQuery := `
		SELECT id, name, slug, description, parent_id, color, created_at, updated_at
		FROM categories`

	args := []interface{}{}
	argIndex := 1

	// Parent filter
	if parentID != nil {
		if *parentID == "" {
			baseQuery += " WHERE parent_id IS NULL"
		} else {
			baseQuery += fmt.Sprintf(" WHERE parent_id = $%d", argIndex)
			args = append(args, *parentID)
			argIndex++
		}
	}

	// Add ordering
	baseQuery += " ORDER BY name ASC"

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
		return nil, fmt.Errorf("failed to list categories: %w", err)
	}
	defer rows.Close()

	var categories []Category
	for rows.Next() {
		var category Category
		var description, parentIDVal, color sql.NullString

		err := rows.Scan(
			&category.ID, &category.Name, &category.Slug, &description, &parentIDVal, &color,
			&category.CreatedAt, &category.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan category: %w", err)
		}

		// Handle nullable fields
		if description.Valid {
			category.Description = &description.String
		}
		if parentIDVal.Valid {
			category.ParentID = &parentIDVal.String
		}
		if color.Valid {
			category.Color = &color.String
		}

		categories = append(categories, category)
	}

	return categories, rows.Err()
}

// UpdateCategory updates a category
func (s *Service) UpdateCategory(id, name, slug, description, parentID, color string) (*Category, error) {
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
		uniqueSlug, err := s.ensureUniqueCategorySlug(slug, id)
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

	// Handle parent_id (empty string means set to NULL)
	setParts = append(setParts, fmt.Sprintf("parent_id = $%d", argIndex))
	if parentID == "" {
		args = append(args, nil)
	} else {
		args = append(args, parentID)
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
		return s.GetCategoryByID(id)
	}

	// Add updated_at
	setParts = append(setParts, "updated_at = NOW()")

	// Add WHERE clause
	args = append(args, id)
	whereClause := fmt.Sprintf("id = $%d", argIndex)

	query := fmt.Sprintf("UPDATE categories SET %s WHERE %s", strings.Join(setParts, ", "), whereClause)

	_, err := s.db.Exec(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to update category: %w", err)
	}

	return s.GetCategoryByID(id)
}

// DeleteCategory deletes a category
func (s *Service) DeleteCategory(id string) error {
	// First, remove category from all content
	_, err := s.db.Exec("DELETE FROM content_categories WHERE category_id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to remove category from content: %w", err)
	}

	// Delete the category
	result, err := s.db.Exec("DELETE FROM categories WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete category: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check deletion result: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("category not found")
	}

	return nil
}

// getChildCategories retrieves child categories for a parent category
func (s *Service) getChildCategories(parentID string) ([]Category, error) {
	query := `
		SELECT id, name, slug, description, parent_id, color, created_at, updated_at
		FROM categories 
		WHERE parent_id = $1 
		ORDER BY name ASC`

	rows, err := s.db.Query(query, parentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get child categories: %w", err)
	}
	defer rows.Close()

	var children []Category
	for rows.Next() {
		var category Category
		var description, parentIDVal, color sql.NullString

		err := rows.Scan(
			&category.ID, &category.Name, &category.Slug, &description, &parentIDVal, &color,
			&category.CreatedAt, &category.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan child category: %w", err)
		}

		// Handle nullable fields
		if description.Valid {
			category.Description = &description.String
		}
		if parentIDVal.Valid {
			category.ParentID = &parentIDVal.String
		}
		if color.Valid {
			category.Color = &color.String
		}

		children = append(children, category)
	}

	return children, rows.Err()
}

// ensureUniqueCategorySlug ensures the category slug is unique in the database
func (s *Service) ensureUniqueCategorySlug(slug string, excludeID string) (string, error) {
	baseSlug := slug
	counter := 1

	for {
		var exists bool
		var query string
		var args []interface{}

		if excludeID != "" {
			query = "SELECT EXISTS(SELECT 1 FROM categories WHERE slug = $1 AND id != $2)"
			args = []interface{}{slug, excludeID}
		} else {
			query = "SELECT EXISTS(SELECT 1 FROM categories WHERE slug = $1)"
			args = []interface{}{slug}
		}

		err := s.db.QueryRow(query, args...).Scan(&exists)
		if err != nil {
			return "", fmt.Errorf("failed to check category slug uniqueness: %w", err)
		}

		if !exists {
			return slug, nil
		}

		counter++
		slug = fmt.Sprintf("%s-%d", baseSlug, counter)
	}
}