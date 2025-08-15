package feed

import (
	"database/sql"
	"encoding/xml"
	"fmt"
	"html/template"
	"regexp"
	"strings"
	"time"

	"github.com/rptony/quyil/internal/content"
	"github.com/rptony/quyil/internal/settings"
)

type Service struct {
	db       *sql.DB
	baseURL  string
	settings *settings.Service
}

func NewService(db *sql.DB, baseURL string, settings *settings.Service) *Service {
	return &Service{
		db:       db,
		baseURL:  baseURL,
		settings: settings,
	}
}

// RSS represents the RSS feed structure
type RSS struct {
	XMLName xml.Name `xml:"rss"`
	Version string   `xml:"version,attr"`
	Xmlns   string   `xml:"xmlns:content,attr"`
	Channel Channel  `xml:"channel"`
}

// Channel represents the RSS channel
type Channel struct {
	Title          string        `xml:"title"`
	Link           string        `xml:"link"`
	Description    string        `xml:"description"`
	Language       string        `xml:"language"`
	LastBuildDate  string        `xml:"lastBuildDate"`
	Generator      string        `xml:"generator"`
	WebMaster      string        `xml:"webMaster,omitempty"`
	ManagingEditor string        `xml:"managingEditor,omitempty"`
	Items          []Item        `xml:"item"`
}

// Item represents an RSS feed item
type Item struct {
	Title       string     `xml:"title"`
	Link        string     `xml:"link"`
	Description string     `xml:"description"`
	Author      string     `xml:"author,omitempty"`
	Categories  []Category `xml:"category,omitempty"`
	GUID        GUID       `xml:"guid"`
	PubDate     string     `xml:"pubDate"`
	Content     string     `xml:"content:encoded,omitempty"`
	Enclosure   *Enclosure `xml:"enclosure,omitempty"`
}

// Category represents an RSS category
type Category struct {
	Value string `xml:",chardata"`
}

// GUID represents the globally unique identifier for an item
type GUID struct {
	Value       string `xml:",chardata"`
	IsPermaLink bool   `xml:"isPermaLink,attr"`
}

// Enclosure represents media attachments (like featured images)
type Enclosure struct {
	URL    string `xml:"url,attr"`
	Type   string `xml:"type,attr"`
	Length int64  `xml:"length,attr"`
}

// GenerateMainFeed generates the main RSS feed for all content
func (s *Service) GenerateMainFeed(siteTitle, siteDescription string) (*RSS, error) {
	// Get feed excerpt length from settings
	excerptLengthStr, _ := s.settings.Get("feed_excerpt_length")
	excerptLength := 300 // default
	if excerptLengthStr != "" {
		fmt.Sscanf(excerptLengthStr, "%d", &excerptLength)
	}

	// Query all published, non-syndicated content
	query := `
		SELECT c.id, c.title, c.slug, c.markdown, c.html, c.type, c.route_path, 
		       c.created_at, c.featured_image_id,
		       u.name as author_name, u.email as author_email
		FROM content c
		LEFT JOIN users u ON c.author_id = u.id
		WHERE c.published = true AND c.is_syndicated = false
		ORDER BY c.created_at DESC
		LIMIT 50` // Limit to 50 most recent items

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query content: %w", err)
	}
	defer rows.Close()

	items := []Item{}
	var lastBuildDate time.Time

	for rows.Next() {
		var item Item
		var contentID, title, slug, markdown, html, contentType string
		var routePath, featuredImageID sql.NullString
		var authorName, authorEmail sql.NullString
		var createdAt time.Time

		err := rows.Scan(
			&contentID, &title, &slug, &markdown, &html, &contentType, &routePath,
			&createdAt, &featuredImageID, &authorName, &authorEmail,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan content: %w", err)
		}

		// Track the most recent item for lastBuildDate
		if createdAt.After(lastBuildDate) {
			lastBuildDate = createdAt
		}

		// Build item URL
		var itemURL string
		if routePath.Valid && routePath.String != "" {
			itemURL = s.baseURL + routePath.String
		} else {
			if contentType == string(content.ContentTypeBlog) {
				itemURL = s.baseURL + "/blog/" + slug
			} else {
				itemURL = s.baseURL + "/page/" + slug
			}
		}

		// Create excerpt for description
		excerpt := s.createExcerpt(markdown, excerptLength)

		item.Title = title
		item.Link = itemURL
		item.Description = excerpt
		item.GUID = GUID{Value: itemURL, IsPermaLink: true}
		item.PubDate = createdAt.Format(time.RFC1123Z)
		item.Content = html // Full HTML content

		// Add author if available
		if authorName.Valid && authorEmail.Valid {
			item.Author = fmt.Sprintf("%s (%s)", authorEmail.String, authorName.String)
		}

		// Add categories
		categories, err := s.getContentCategories(contentID)
		if err == nil {
			for _, cat := range categories {
				item.Categories = append(item.Categories, Category{Value: cat})
			}
		}

		// Add featured image as enclosure if available
		if featuredImageID.Valid {
			enclosure, err := s.getImageEnclosure(featuredImageID.String)
			if err == nil {
				item.Enclosure = enclosure
			}
		}

		items = append(items, item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating content rows: %w", err)
	}

	return &RSS{
		Version: "2.0",
		Xmlns:   "http://purl.org/rss/1.0/modules/content/",
		Channel: Channel{
			Title:         siteTitle,
			Link:          s.baseURL,
			Description:   siteDescription,
			Language:      "en-US",
			LastBuildDate: lastBuildDate.Format(time.RFC1123Z),
			Generator:     "Quyil CMS",
			Items:         items,
		},
	}, nil
}

// GenerateBlogFeed generates an RSS feed specifically for blog posts
func (s *Service) GenerateBlogFeed(siteTitle, siteDescription string) (*RSS, error) {
	// Get feed excerpt length from settings
	excerptLengthStr, _ := s.settings.Get("feed_excerpt_length")
	excerptLength := 300 // default
	if excerptLengthStr != "" {
		fmt.Sscanf(excerptLengthStr, "%d", &excerptLength)
	}

	// Query blog posts only
	query := `
		SELECT c.id, c.title, c.slug, c.markdown, c.html, c.route_path, 
		       c.created_at, c.featured_image_id,
		       u.name as author_name, u.email as author_email
		FROM content c
		LEFT JOIN users u ON c.author_id = u.id
		WHERE c.published = true AND c.type = 'blog' AND c.is_syndicated = false
		ORDER BY c.created_at DESC
		LIMIT 50`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query blog content: %w", err)
	}
	defer rows.Close()

	items := []Item{}
	var lastBuildDate time.Time

	for rows.Next() {
		var item Item
		var contentID, title, slug, markdown, html string
		var routePath, featuredImageID sql.NullString
		var authorName, authorEmail sql.NullString
		var createdAt time.Time

		err := rows.Scan(
			&contentID, &title, &slug, &markdown, &html, &routePath,
			&createdAt, &featuredImageID, &authorName, &authorEmail,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan blog content: %w", err)
		}

		// Track the most recent item for lastBuildDate
		if createdAt.After(lastBuildDate) {
			lastBuildDate = createdAt
		}

		// Build item URL
		var itemURL string
		if routePath.Valid && routePath.String != "" {
			itemURL = s.baseURL + routePath.String
		} else {
			itemURL = s.baseURL + "/blog/" + slug
		}

		// Create excerpt for description
		excerpt := s.createExcerpt(markdown, excerptLength)

		item.Title = title
		item.Link = itemURL
		item.Description = excerpt
		item.GUID = GUID{Value: itemURL, IsPermaLink: true}
		item.PubDate = createdAt.Format(time.RFC1123Z)
		item.Content = html

		// Add author if available
		if authorName.Valid && authorEmail.Valid {
			item.Author = fmt.Sprintf("%s (%s)", authorEmail.String, authorName.String)
		}

		// Add categories
		categories, err := s.getContentCategories(contentID)
		if err == nil {
			for _, cat := range categories {
				item.Categories = append(item.Categories, Category{Value: cat})
			}
		}

		// Add featured image as enclosure if available
		if featuredImageID.Valid {
			enclosure, err := s.getImageEnclosure(featuredImageID.String)
			if err == nil {
				item.Enclosure = enclosure
			}
		}

		items = append(items, item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating blog content rows: %w", err)
	}

	blogTitle := siteTitle + " - Blog"
	blogDescription := "Latest blog posts from " + siteTitle

	return &RSS{
		Version: "2.0",
		Xmlns:   "http://purl.org/rss/1.0/modules/content/",
		Channel: Channel{
			Title:         blogTitle,
			Link:          s.baseURL + "/blog",
			Description:   blogDescription,
			Language:      "en-US",
			LastBuildDate: lastBuildDate.Format(time.RFC1123Z),
			Generator:     "Quyil CMS",
			Items:         items,
		},
	}, nil
}

// GenerateCategoryFeed generates an RSS feed for a specific category
func (s *Service) GenerateCategoryFeed(categorySlug, categoryName, siteTitle string) (*RSS, error) {
	// Get feed excerpt length from settings
	excerptLengthStr, _ := s.settings.Get("feed_excerpt_length")
	excerptLength := 300 // default
	if excerptLengthStr != "" {
		fmt.Sscanf(excerptLengthStr, "%d", &excerptLength)
	}

	// Query content in this category
	query := `
		SELECT c.id, c.title, c.slug, c.markdown, c.html, c.type, c.route_path, 
		       c.created_at, c.featured_image_id,
		       u.name as author_name, u.email as author_email
		FROM content c
		LEFT JOIN users u ON c.author_id = u.id
		JOIN content_categories cc ON c.id = cc.content_id
		JOIN categories cat ON cc.category_id = cat.id
		WHERE c.published = true AND c.is_syndicated = false AND cat.slug = $1
		ORDER BY c.created_at DESC
		LIMIT 50`

	rows, err := s.db.Query(query, categorySlug)
	if err != nil {
		return nil, fmt.Errorf("failed to query category content: %w", err)
	}
	defer rows.Close()

	items := []Item{}
	var lastBuildDate time.Time

	for rows.Next() {
		var item Item
		var contentID, title, slug, markdown, html, contentType string
		var routePath, featuredImageID sql.NullString
		var authorName, authorEmail sql.NullString
		var createdAt time.Time

		err := rows.Scan(
			&contentID, &title, &slug, &markdown, &html, &contentType, &routePath,
			&createdAt, &featuredImageID, &authorName, &authorEmail,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan category content: %w", err)
		}

		// Track the most recent item for lastBuildDate
		if createdAt.After(lastBuildDate) {
			lastBuildDate = createdAt
		}

		// Build item URL
		var itemURL string
		if routePath.Valid && routePath.String != "" {
			itemURL = s.baseURL + routePath.String
		} else {
			if contentType == string(content.ContentTypeBlog) {
				itemURL = s.baseURL + "/blog/" + slug
			} else {
				itemURL = s.baseURL + "/page/" + slug
			}
		}

		// Create excerpt for description
		excerpt := s.createExcerpt(markdown, excerptLength)

		item.Title = title
		item.Link = itemURL
		item.Description = excerpt
		item.GUID = GUID{Value: itemURL, IsPermaLink: true}
		item.PubDate = createdAt.Format(time.RFC1123Z)
		item.Content = html

		// Add author if available
		if authorName.Valid && authorEmail.Valid {
			item.Author = fmt.Sprintf("%s (%s)", authorEmail.String, authorName.String)
		}

		// Add categories
		categories, err := s.getContentCategories(contentID)
		if err == nil {
			for _, cat := range categories {
				item.Categories = append(item.Categories, Category{Value: cat})
			}
		}

		// Add featured image as enclosure if available
		if featuredImageID.Valid {
			enclosure, err := s.getImageEnclosure(featuredImageID.String)
			if err == nil {
				item.Enclosure = enclosure
			}
		}

		items = append(items, item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating category content rows: %w", err)
	}

	feedTitle := fmt.Sprintf("%s - %s", siteTitle, categoryName)
	feedDescription := fmt.Sprintf("Posts in %s category", categoryName)

	return &RSS{
		Version: "2.0",
		Xmlns:   "http://purl.org/rss/1.0/modules/content/",
		Channel: Channel{
			Title:         feedTitle,
			Link:          s.baseURL + "/category/" + categorySlug,
			Description:   feedDescription,
			Language:      "en-US",
			LastBuildDate: lastBuildDate.Format(time.RFC1123Z),
			Generator:     "Quyil CMS",
			Items:         items,
		},
	}, nil
}

// Helper function to create excerpt from markdown
func (s *Service) createExcerpt(markdown string, maxLength int) string {
	// Strip markdown formatting (basic)
	text := markdown
	// Remove headers
	text = regexp.MustCompile(`#{1,6}\s+`).ReplaceAllString(text, "")
	// Remove bold/italic
	text = regexp.MustCompile(`\*{1,3}([^*]+)\*{1,3}`).ReplaceAllString(text, "$1")
	// Remove links
	text = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`).ReplaceAllString(text, "$1")
	// Remove images
	text = regexp.MustCompile(`!\[([^\]]*)\]\([^)]+\)`).ReplaceAllString(text, "")
	// Remove code blocks
	text = regexp.MustCompile("```[^`]*```").ReplaceAllString(text, "")
	// Remove inline code
	text = regexp.MustCompile("`[^`]+`").ReplaceAllString(text, "")
	// Clean up whitespace
	text = strings.TrimSpace(text)
	text = regexp.MustCompile(`\s+`).ReplaceAllString(text, " ")

	// Escape HTML
	text = template.HTMLEscapeString(text)

	// Truncate to max length
	if len(text) > maxLength {
		text = text[:maxLength]
		// Find last space to avoid cutting words
		lastSpace := strings.LastIndex(text, " ")
		if lastSpace > 0 {
			text = text[:lastSpace]
		}
		text += "..."
	}

	return text
}

// Get categories for a content item
func (s *Service) getContentCategories(contentID string) ([]string, error) {
	query := `
		SELECT c.name 
		FROM categories c
		JOIN content_categories cc ON c.id = cc.category_id
		WHERE cc.content_id = $1
		ORDER BY c.name`

	rows, err := s.db.Query(query, contentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err == nil {
			categories = append(categories, name)
		}
	}

	return categories, nil
}

// Get image enclosure data for featured images
func (s *Service) getImageEnclosure(mediaID string) (*Enclosure, error) {
	query := `
		SELECT url, mime_type, file_size
		FROM media_files
		WHERE id = $1`

	var url, mimeType string
	var fileSize int64

	err := s.db.QueryRow(query, mediaID).Scan(&url, &mimeType, &fileSize)
	if err != nil {
		return nil, err
	}

	// Only include images in enclosures
	if !strings.HasPrefix(mimeType, "image/") {
		return nil, nil
	}

	return &Enclosure{
		URL:    url,
		Type:   mimeType,
		Length: fileSize,
	}, nil
}