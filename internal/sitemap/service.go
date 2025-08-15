package sitemap

import (
	"database/sql"
	"encoding/xml"
	"fmt"
	"time"

	"github.com/rptony/quyil/internal/content"
)

type Service struct {
	db      *sql.DB
	baseURL string
}

func NewService(db *sql.DB, baseURL string) *Service {
	return &Service{
		db:      db,
		baseURL: baseURL,
	}
}

// URLSet represents the sitemap XML structure
type URLSet struct {
	XMLName xml.Name `xml:"urlset"`
	Xmlns   string   `xml:"xmlns,attr"`
	URLs    []URL    `xml:"url"`
}

// URL represents a single URL in the sitemap
type URL struct {
	Loc        string  `xml:"loc"`
	LastMod    string  `xml:"lastmod,omitempty"`
	ChangeFreq string  `xml:"changefreq,omitempty"`
	Priority   float64 `xml:"priority,omitempty"`
}

// SitemapIndex represents a sitemap index XML structure for large sites
type SitemapIndex struct {
	XMLName  xml.Name  `xml:"sitemapindex"`
	Xmlns    string    `xml:"xmlns,attr"`
	Sitemaps []Sitemap `xml:"sitemap"`
}

// Sitemap represents a single sitemap entry in the index
type Sitemap struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod,omitempty"`
}

// GenerateMainSitemap generates the main sitemap.xml
func (s *Service) GenerateMainSitemap() (*URLSet, error) {
	urls := []URL{}

	// Add homepage
	urls = append(urls, URL{
		Loc:        s.baseURL + "/",
		ChangeFreq: "daily",
		Priority:   1.0,
	})

	// Get all published content
	query := `
		SELECT slug, type, route_path, updated_at, is_syndicated
		FROM content 
		WHERE published = true
		ORDER BY updated_at DESC`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query content: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var slug, contentType string
		var routePath sql.NullString
		var updatedAt time.Time
		var isSyndicated bool

		err := rows.Scan(&slug, &contentType, &routePath, &updatedAt, &isSyndicated)
		if err != nil {
			return nil, fmt.Errorf("failed to scan content: %w", err)
		}

		// Skip syndicated content (cross-posted from other sources)
		if isSyndicated {
			continue
		}

		// Determine URL
		var loc string
		if routePath.Valid && routePath.String != "" {
			loc = s.baseURL + routePath.String
		} else {
			if contentType == string(content.ContentTypeBlog) {
				loc = s.baseURL + "/blog/" + slug
			} else {
				loc = s.baseURL + "/page/" + slug
			}
		}

		// Determine priority and change frequency based on content type
		var priority float64
		var changeFreq string

		switch content.ContentType(contentType) {
		case content.ContentTypePage:
			priority = 0.8
			changeFreq = "monthly"
		case content.ContentTypeBlog:
			priority = 0.6
			changeFreq = "weekly"
		default:
			priority = 0.5
			changeFreq = "monthly"
		}

		urls = append(urls, URL{
			Loc:        loc,
			LastMod:    updatedAt.Format("2006-01-02T15:04:05Z07:00"),
			ChangeFreq: changeFreq,
			Priority:   priority,
		})
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating content rows: %w", err)
	}

	return &URLSet{
		Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9",
		URLs:  urls,
	}, nil
}

// GenerateBlogSitemap generates a sitemap specifically for blog posts
func (s *Service) GenerateBlogSitemap() (*URLSet, error) {
	urls := []URL{}

	// Get all published blog posts
	query := `
		SELECT slug, route_path, updated_at
		FROM content 
		WHERE published = true AND type = 'blog' AND is_syndicated = false
		ORDER BY updated_at DESC`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query blog content: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var slug string
		var routePath sql.NullString
		var updatedAt time.Time

		err := rows.Scan(&slug, &routePath, &updatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan blog content: %w", err)
		}

		// Determine URL
		var loc string
		if routePath.Valid && routePath.String != "" {
			loc = s.baseURL + routePath.String
		} else {
			loc = s.baseURL + "/blog/" + slug
		}

		urls = append(urls, URL{
			Loc:        loc,
			LastMod:    updatedAt.Format("2006-01-02T15:04:05Z07:00"),
			ChangeFreq: "weekly",
			Priority:   0.6,
		})
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating blog content rows: %w", err)
	}

	return &URLSet{
		Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9",
		URLs:  urls,
	}, nil
}

// GeneratePageSitemap generates a sitemap specifically for static pages
func (s *Service) GeneratePageSitemap() (*URLSet, error) {
	urls := []URL{}

	// Get all published pages
	query := `
		SELECT slug, route_path, updated_at
		FROM content 
		WHERE published = true AND type = 'page' AND is_syndicated = false
		ORDER BY updated_at DESC`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query page content: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var slug string
		var routePath sql.NullString
		var updatedAt time.Time

		err := rows.Scan(&slug, &routePath, &updatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan page content: %w", err)
		}

		// Determine URL
		var loc string
		if routePath.Valid && routePath.String != "" {
			loc = s.baseURL + routePath.String
		} else {
			loc = s.baseURL + "/page/" + slug
		}

		urls = append(urls, URL{
			Loc:        loc,
			LastMod:    updatedAt.Format("2006-01-02T15:04:05Z07:00"),
			ChangeFreq: "monthly",
			Priority:   0.8,
		})
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating page content rows: %w", err)
	}

	return &URLSet{
		Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9",
		URLs:  urls,
	}, nil
}

// GenerateSitemapIndex generates a sitemap index for large sites
func (s *Service) GenerateSitemapIndex() (*SitemapIndex, error) {
	sitemaps := []Sitemap{
		{
			Loc: s.baseURL + "/sitemap-pages.xml",
		},
		{
			Loc: s.baseURL + "/sitemap-blog.xml",
		},
	}

	// Get the most recent update time for lastmod
	query := `
		SELECT MAX(updated_at) 
		FROM content 
		WHERE published = true AND is_syndicated = false`

	var lastMod sql.NullTime
	err := s.db.QueryRow(query).Scan(&lastMod)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("failed to get last modification time: %w", err)
	}

	lastModStr := ""
	if lastMod.Valid {
		lastModStr = lastMod.Time.Format("2006-01-02T15:04:05Z07:00")
	}

	for i := range sitemaps {
		sitemaps[i].LastMod = lastModStr
	}

	return &SitemapIndex{
		Xmlns:    "http://www.sitemaps.org/schemas/sitemap/0.9",
		Sitemaps: sitemaps,
	}, nil
}

// GetContentCount returns the total number of published, non-syndicated content items
func (s *Service) GetContentCount() (int, error) {
	query := `
		SELECT COUNT(*) 
		FROM content 
		WHERE published = true AND is_syndicated = false`

	var count int
	err := s.db.QueryRow(query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count content: %w", err)
	}

	return count, nil
}

// ShouldUseSitemapIndex determines if we should use a sitemap index based on content count
func (s *Service) ShouldUseSitemapIndex() (bool, error) {
	count, err := s.GetContentCount()
	if err != nil {
		return false, err
	}

	// Use sitemap index if we have more than 1000 items
	// This is well below the 50,000 URL limit but helps with organization
	return count > 1000, nil
}