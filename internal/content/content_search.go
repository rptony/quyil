package content

import (
	"database/sql"
	"fmt"
	"log"
	"strings"
)

// SearchContent performs a combined search using both vector and text search
func (s *Service) SearchContent(req SearchContentRequest) ([]SearchResult, error) {
	var allResults []SearchResult
	seen := make(map[string]bool)

	// Try vector search first if embedding service is available
	if s.embedding != nil && s.embedding.IsEnabled() && strings.TrimSpace(req.Query) != "" {
		vectorResults, err := s.vectorSearchWithScores(req.Query, req.Type, req.PublishedOnly, req.Limit, req.CategoryIDs, req.CategorySlug, req.TagIDs, req.TagSlug)
		if err != nil {
			log.Printf("Vector search failed, falling back to text search: %v", err)
		} else {
			for _, result := range vectorResults {
				if !seen[result.Content.ID] {
					allResults = append(allResults, result)
					seen[result.Content.ID] = true
				}
			}
		}
	}

	// If we don't have enough results, supplement with text search
	remainingLimit := req.Limit - len(allResults)
	if remainingLimit > 0 {
		textResults, err := s.textSearchWithScores(req.Query, req.Type, req.PublishedOnly, remainingLimit, req.CategoryIDs, req.CategorySlug, req.TagIDs, req.TagSlug)
		if err != nil {
			return nil, fmt.Errorf("text search failed: %w", err)
		}

		for _, result := range textResults {
			if !seen[result.Content.ID] {
				allResults = append(allResults, result)
				seen[result.Content.ID] = true
			}
		}
	}

	return allResults, nil
}

// SearchContentWithScores performs search and returns results with similarity scores
func (s *Service) SearchContentWithScores(req SearchContentRequest) ([]SearchResult, error) {
	return s.SearchContent(req)
}

// vectorSearchWithScores performs vector-based semantic search
func (s *Service) vectorSearchWithScores(query string, contentType ContentType, publishedOnly bool, limit int, categoryIDs []string, categorySlug string, tagIDs []string, tagSlug string) ([]SearchResult, error) {
	if s.embedding == nil || !s.embedding.IsEnabled() {
		return nil, fmt.Errorf("embedding service not available")
	}

	// TODO: Update to use correct embedding API method
	log.Printf("Vector search temporarily disabled for query: %s", query)
	return []SearchResult{}, nil
}

// textSearchWithScores performs text-based search using SQL
func (s *Service) textSearchWithScores(query string, contentType ContentType, publishedOnly bool, limit int, categoryIDs []string, categorySlug string, tagIDs []string, tagSlug string) ([]SearchResult, error) {
	baseQuery := `
		SELECT c.id, c.title, c.slug, c.markdown, c.html, c.type, c.author_id, c.published, 
			c.route_path, c.template_name, c.show_in_nav, c.nav_order, c.nav_parent_id,
			c.is_homepage, c.is_listing_page, c.listing_type, c.listing_limit, 
			c.featured_image_id, c.canonical_url, c.is_syndicated, c.original_source_url, 
			c.meta_robots, c.created_at, c.updated_at,
			ts_rank(to_tsvector('english', c.title || ' ' || c.markdown), plainto_tsquery('english', $1)) as rank
		FROM content c`

	whereConditions := []string{}
	args := []interface{}{query}
	argIndex := 2

	// Add text search condition
	whereConditions = append(whereConditions, "to_tsvector('english', c.title || ' ' || c.markdown) @@ plainto_tsquery('english', $1)")

	// Content type filter
	if contentType != "" {
		whereConditions = append(whereConditions, fmt.Sprintf("c.type = $%d", argIndex))
		args = append(args, contentType)
		argIndex++
	}

	// Published filter
	if publishedOnly {
		whereConditions = append(whereConditions, fmt.Sprintf("c.published = $%d", argIndex))
		args = append(args, true)
		argIndex++
	}

	// Category filters
	if len(categoryIDs) > 0 {
		placeholders := make([]string, len(categoryIDs))
		for i, categoryID := range categoryIDs {
			placeholders[i] = fmt.Sprintf("$%d", argIndex)
			args = append(args, categoryID)
			argIndex++
		}
		baseQuery += " INNER JOIN content_categories cc ON c.id = cc.content_id"
		whereConditions = append(whereConditions, fmt.Sprintf("cc.category_id IN (%s)", strings.Join(placeholders, ",")))
	}

	if categorySlug != "" {
		baseQuery += " INNER JOIN content_categories cc ON c.id = cc.content_id INNER JOIN categories cat ON cc.category_id = cat.id"
		whereConditions = append(whereConditions, fmt.Sprintf("cat.slug = $%d", argIndex))
		args = append(args, categorySlug)
		argIndex++
	}

	// Tag filters
	if len(tagIDs) > 0 {
		placeholders := make([]string, len(tagIDs))
		for i, tagID := range tagIDs {
			placeholders[i] = fmt.Sprintf("$%d", argIndex)
			args = append(args, tagID)
			argIndex++
		}
		baseQuery += " INNER JOIN content_tags ct ON c.id = ct.content_id"
		whereConditions = append(whereConditions, fmt.Sprintf("ct.tag_id IN (%s)", strings.Join(placeholders, ",")))
	}

	if tagSlug != "" {
		baseQuery += " INNER JOIN content_tags ct ON c.id = ct.content_id INNER JOIN tags t ON ct.tag_id = t.id"
		whereConditions = append(whereConditions, fmt.Sprintf("t.slug = $%d", argIndex))
		args = append(args, tagSlug)
		argIndex++
	}

	// Build WHERE clause
	if len(whereConditions) > 0 {
		baseQuery += " WHERE " + strings.Join(whereConditions, " AND ")
	}

	// Add ordering and limit
	baseQuery += " ORDER BY rank DESC, c.created_at DESC"
	if limit > 0 {
		baseQuery += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, limit)
	}

	rows, err := s.db.Query(baseQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to execute text search: %w", err)
	}
	defer rows.Close()

	var results []SearchResult
	for rows.Next() {
		var content Content
		var routePath, templateName, navParentID, listingType, featuredImageID, canonicalURL, originalSourceURL sql.NullString
		var listingLimit sql.NullInt64
		var rank float64

		err := rows.Scan(
			&content.ID, &content.Title, &content.Slug, &content.Markdown, &content.HTML,
			&content.Type, &content.AuthorID, &content.Published, &routePath, &templateName,
			&content.ShowInNav, &content.NavOrder, &navParentID, &content.IsHomepage,
			&content.IsListingPage, &listingType, &listingLimit, &featuredImageID,
			&canonicalURL, &content.IsSyndicated, &originalSourceURL, &content.MetaRobots,
			&content.CreatedAt, &content.UpdatedAt, &rank,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan search result: %w", err)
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

		searchResult := SearchResult{
			Content: &content,
			Snippet: s.extractSearchSnippet(content.Markdown, query, 200),
		}
		results = append(results, searchResult)
	}

	return results, nil
}

// extractSearchSnippet extracts a relevant snippet from content around the search terms
func (s *Service) extractSearchSnippet(content, query string, maxLength int) string {
	if content == "" {
		return ""
	}

	// Convert to lowercase for case-insensitive search
	lowerContent := strings.ToLower(content)
	lowerQuery := strings.ToLower(query)

	// Find the first occurrence of any query term
	queryTerms := strings.Fields(lowerQuery)
	bestPos := -1
	for _, term := range queryTerms {
		if pos := strings.Index(lowerContent, term); pos != -1 {
			if bestPos == -1 || pos < bestPos {
				bestPos = pos
			}
		}
	}

	// If no terms found, return the beginning of the content
	if bestPos == -1 {
		if len(content) <= maxLength {
			return content
		}
		return content[:maxLength] + "..."
	}

	// Calculate snippet start and end positions
	start := bestPos - maxLength/3
	if start < 0 {
		start = 0
	}

	end := start + maxLength
	if end > len(content) {
		end = len(content)
	}

	// Adjust start to avoid cutting words in the middle
	if start > 0 {
		for start < len(content) && content[start] != ' ' {
			start++
		}
		start++ // Skip the space
	}

	// Adjust end to avoid cutting words in the middle
	if end < len(content) {
		for end > start && content[end] != ' ' {
			end--
		}
	}

	snippet := content[start:end]
	
	// Add ellipsis if we're not at the beginning/end
	if start > 0 {
		snippet = "..." + snippet
	}
	if end < len(content) {
		snippet = snippet + "..."
	}

	return snippet
}