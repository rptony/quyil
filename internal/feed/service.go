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
	"github.com/rptony/quyil/internal/database"
	"github.com/rptony/quyil/internal/settings"
)

type Service struct {
	db       *sql.DB
	baseURL  string
	settings *settings.Service
	queries  *database.FeedQueries
}

func NewService(db *sql.DB, baseURL string, settings *settings.Service) (*Service, error) {
	// Load and prepare queries
	q, err := database.NewQueries()
	if err != nil {
		return nil, fmt.Errorf("failed to load queries: %w", err)
	}
	
	queries, err := q.GetFeedQueries(db)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare feed queries: %w", err)
	}

	return &Service{
		db:       db,
		baseURL:  baseURL,
		settings: settings,
		queries:  queries,
	}, nil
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

	// Query all published, non-syndicated content using prepared statement
	rows, err := s.queries.GetRecentPosts.Query(50) // Limit to 50 most recent items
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

	// Query blog posts only using prepared statement
	rows, err := s.queries.GetBlogPosts.Query(50)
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

	// Query content in this category using prepared statement
	rows, err := s.queries.GetCategoryPosts.Query(categorySlug, 50)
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
	rows, err := s.queries.GetContentCategories.Query(contentID)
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
	var url, mimeType string
	var fileSize int64

	err := s.queries.GetImageEnclosure.QueryRow(mediaID).Scan(&url, &mimeType, &fileSize)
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