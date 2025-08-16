package content

import (
	"database/sql"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/rptony/quyil/internal/database"
	"github.com/rptony/quyil/internal/embedding"
	"github.com/rptony/quyil/internal/markdown"
)

type ContentType string

const (
	ContentTypePage ContentType = "page"
	ContentTypeBlog ContentType = "blog"
)

// Category represents a content category
type Category struct {
	ID          string     `json:"id" db:"id"`
	Name        string     `json:"name" db:"name"`
	Slug        string     `json:"slug" db:"slug"`
	Description *string    `json:"description" db:"description"`
	ParentID    *string    `json:"parent_id" db:"parent_id"`
	Color       *string    `json:"color" db:"color"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
	Children    []Category `json:"children,omitempty"` // Populated when needed
}

// Tag represents a content tag
type Tag struct {
	ID          string    `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Slug        string    `json:"slug" db:"slug"`
	Description *string   `json:"description" db:"description"`
	Color       *string   `json:"color" db:"color"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// FeaturedImageData represents the featured image information
type FeaturedImageData struct {
	ID           string            `json:"id"`
	OriginalName string            `json:"original_name"`
	FileName     string            `json:"file_name"`
	FilePath     string            `json:"file_path"`
	URL          string            `json:"url"`
	MediaType    string            `json:"media_type"`
	MimeType     string            `json:"mime_type"`
	FileSize     int64             `json:"file_size"`
	Width        *int              `json:"width,omitempty"`
	Height       *int              `json:"height,omitempty"`
	AltText      string            `json:"alt_text"`
	Caption      string            `json:"caption"`
	CreatedAt    string            `json:"created_at"`
	UpdatedAt    string            `json:"updated_at"`
	Thumbnails   map[string]string `json:"thumbnails,omitempty"`
}

type Content struct {
	ID                string      `json:"id" db:"id"`
	Title             string      `json:"title" db:"title"`
	Slug              string      `json:"slug" db:"slug"`
	Markdown          string      `json:"markdown" db:"markdown"`
	HTML              string      `json:"html" db:"html"`
	Type              ContentType `json:"type" db:"type"`
	AuthorID          string      `json:"author_id" db:"author_id"`
	Published         bool        `json:"published" db:"published"`
	RoutePath         *string     `json:"route_path" db:"route_path"`
	TemplateName      *string     `json:"template_name" db:"template_name"`
	ShowInNav         bool        `json:"show_in_nav" db:"show_in_nav"`
	NavOrder          int         `json:"nav_order" db:"nav_order"`
	NavParentID       *string     `json:"nav_parent_id" db:"nav_parent_id"`
	IsHomepage        bool        `json:"is_homepage" db:"is_homepage"`
	IsListingPage     bool        `json:"is_listing_page" db:"is_listing_page"`
	ListingType       *string     `json:"listing_type" db:"listing_type"`   // "blog", "page", "all"
	ListingLimit      *int        `json:"listing_limit" db:"listing_limit"` // How many items to show
	FeaturedImageID   *string     `json:"featured_image_id" db:"featured_image_id"`
	CanonicalURL      *string     `json:"canonical_url" db:"canonical_url"`
	IsSyndicated      bool        `json:"is_syndicated" db:"is_syndicated"`
	OriginalSourceURL *string     `json:"original_source_url" db:"original_source_url"`
	MetaRobots        string      `json:"meta_robots" db:"meta_robots"`
	CreatedAt         time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time   `json:"updated_at" db:"updated_at"`

	// Relationships (populated when needed)
	Categories    []Category         `json:"categories,omitempty"`
	Tags          []Tag              `json:"tags,omitempty"`
	FeaturedImage *FeaturedImageData `json:"featured_image,omitempty"` // Will be populated from media service
}

type CreateContentRequest struct {
	Title           string      `json:"title"`
	Content         string      `json:"content"` // Markdown content
	Type            ContentType `json:"type"`
	Slug            string      `json:"slug"`
	Published       bool        `json:"published"`
	AuthorID        string      `json:"author_id"`
	RoutePath       *string     `json:"route_path,omitempty"`
	TemplateName    *string     `json:"template_name,omitempty"`
	ShowInNav       bool        `json:"show_in_nav"`
	NavOrder        int         `json:"nav_order"`
	NavParentID     *string     `json:"nav_parent_id,omitempty"`
	IsHomepage      bool        `json:"is_homepage"`
	IsListingPage   bool        `json:"is_listing_page"`
	ListingType     *string     `json:"listing_type,omitempty"`
	ListingLimit    *int        `json:"listing_limit,omitempty"`
	FeaturedImageID *string     `json:"featured_image_id,omitempty"`
	CategoryIDs     []string    `json:"category_ids,omitempty"`
	TagIDs          []string    `json:"tag_ids,omitempty"`
}

type UpdateContentRequest struct {
	ID                string       `json:"id,omitempty"`            // Single content ID
	IDs               []string     `json:"ids,omitempty"`           // Multiple content IDs for bulk operations
	Title             *string      `json:"title,omitempty"`
	Content           *string      `json:"content,omitempty"` // Markdown content
	Type              *ContentType `json:"type,omitempty"`
	Slug              *string      `json:"slug,omitempty"`
	Published         *bool        `json:"published,omitempty"`
	RoutePath         *string      `json:"route_path,omitempty"`
	TemplateName      *string      `json:"template_name,omitempty"`
	ShowInNav         *bool        `json:"show_in_nav,omitempty"`
	NavOrder          *int         `json:"nav_order,omitempty"`
	NavParentID       *string      `json:"nav_parent_id,omitempty"`
	IsHomepage        *bool        `json:"is_homepage,omitempty"`
	IsListingPage     *bool        `json:"is_listing_page,omitempty"`
	ListingType       *string      `json:"listing_type,omitempty"`
	ListingLimit      *int         `json:"listing_limit,omitempty"`
	FeaturedImageID   *string      `json:"featured_image_id,omitempty"`
	CanonicalURL      *string      `json:"canonical_url,omitempty"`
	IsSyndicated      *bool        `json:"is_syndicated,omitempty"`
	OriginalSourceURL *string      `json:"original_source_url,omitempty"`
	MetaRobots        *string      `json:"meta_robots,omitempty"`
	CategoryIDs       *[]string    `json:"category_ids,omitempty"`
	TagIDs            *[]string    `json:"tag_ids,omitempty"`
}

type ListContentRequest struct {
	Type         ContentType `json:"type"`
	Published    *bool       `json:"published,omitempty"`
	Limit        int         `json:"limit"`
	Offset       int         `json:"offset"`
	CategoryIDs  []string    `json:"category_ids,omitempty"`
	CategorySlug string      `json:"category_slug,omitempty"`
	TagIDs       []string    `json:"tag_ids,omitempty"`
	TagSlug      string      `json:"tag_slug,omitempty"`
}

type SearchContentRequest struct {
	Query         string      `json:"query"`
	Type          ContentType `json:"type"`
	PublishedOnly bool        `json:"published_only"`
	Limit         int         `json:"limit"`
	CategoryIDs   []string    `json:"category_ids,omitempty"`
	CategorySlug  string      `json:"category_slug,omitempty"`
	TagIDs        []string    `json:"tag_ids,omitempty"`
	TagSlug       string      `json:"tag_slug,omitempty"`
}

type SearchResult struct {
	Content    *Content `json:"content"`
	Similarity float32  `json:"similarity,omitempty"` // Only populated for vector search
	Snippet    string   `json:"snippet,omitempty"`    // Search snippet
}

type Service struct {
	db              *sql.DB
	markdown        *markdown.Service
	embedding       *embedding.Service
	contentQueries  *database.ContentQueries
	categoryQueries *database.CategoryQueries
	tagQueries      *database.TagQueries
}

func NewService(db *sql.DB, embeddingService *embedding.Service) (*Service, error) {
	// Load and prepare queries
	q, err := database.NewQueries()
	if err != nil {
		return nil, fmt.Errorf("failed to load queries: %w", err)
	}
	
	contentQueries, err := q.GetContentQueries(db)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare content queries: %w", err)
	}
	
	categoryQueries, err := q.GetCategoryQueries(db)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare category queries: %w", err)
	}
	
	tagQueries, err := q.GetTagQueries(db)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare tag queries: %w", err)
	}

	return &Service{
		db:              db,
		markdown:        markdown.NewService(),
		embedding:       embeddingService,
		contentQueries:  contentQueries,
		categoryQueries: categoryQueries,
		tagQueries:      tagQueries,
	}, nil
}

// generateSlug creates a URL-friendly slug from a title
func (s *Service) generateSlug(title string) string {
	// Convert to lowercase
	slug := strings.ToLower(title)
	
	// Replace spaces with hyphens
	slug = strings.ReplaceAll(slug, " ", "-")
	
	// Remove special characters except hyphens and alphanumeric
	reg := regexp.MustCompile(`[^a-z0-9\-]`)
	slug = reg.ReplaceAllString(slug, "")
	
	// Remove consecutive hyphens
	reg = regexp.MustCompile(`-+`)
	slug = reg.ReplaceAllString(slug, "-")
	
	// Trim leading and trailing hyphens
	slug = strings.Trim(slug, "-")
	
	return slug
}

// clearExistingHomepage removes homepage flag from existing content
func (s *Service) clearExistingHomepage() error {
	_, err := s.contentQueries.ClearHomepage.Exec()
	return err
}

// ensureUniqueSlug ensures the slug is unique in the database
func (s *Service) ensureUniqueSlug(slug string, excludeID string) (string, error) {
	baseSlug := slug
	counter := 1
	
	for {
		var exists bool
		var err error
		
		if excludeID != "" {
			err = s.contentQueries.CheckSlugExists.QueryRow(slug, excludeID).Scan(&exists)
		} else {
			err = s.contentQueries.CheckSlugExists.QueryRow(slug, "").Scan(&exists)
		}
		
		if err != nil {
			return "", fmt.Errorf("failed to check slug uniqueness: %w", err)
		}
		
		if !exists {
			return slug, nil
		}
		
		counter++
		slug = fmt.Sprintf("%s-%d", baseSlug, counter)
	}
}

// ReprocessAllHTML re-generates HTML for all content from their markdown
func (s *Service) ReprocessAllHTML() (int, error) {
	rows, err := s.contentQueries.ReprocessGetAll.Query()
	if err != nil {
		return 0, fmt.Errorf("failed to query content: %w", err)
	}
	defer rows.Close()

	var processed int
	for rows.Next() {
		var id, markdown string
		if err := rows.Scan(&id, &markdown); err != nil {
			return processed, fmt.Errorf("failed to scan content: %w", err)
		}

		// Convert markdown to HTML
		html, _ := s.markdown.ToHTML(markdown)

		// Update the content using prepared statement
		_, err := s.contentQueries.ReprocessUpdateHTML.Exec(html, id)
		if err != nil {
			return processed, fmt.Errorf("failed to update content %s: %w", id, err)
		}
		processed++
	}

	return processed, rows.Err()
}