package template

import (
	"html/template"

	"github.com/rptony/quyil/internal/auth"
	"github.com/rptony/quyil/internal/content"
)

// NavigationItem represents a navigation menu item
type NavigationItem struct {
	Title       string           `json:"title"`
	URL         string           `json:"url"`
	IsActive    bool             `json:"is_active"`
	IsHomepage  bool             `json:"is_homepage"`
	Children    []NavigationItem `json:"children,omitempty"`
	ContentType string           `json:"content_type"`
}

// PageData represents the data passed to templates
type PageData struct {
	Site          SiteData         `json:"site"`
	Content       *content.Content `json:"content"`
	Meta          MetaData         `json:"meta"`
	Navigation    []NavigationItem `json:"navigation"`
	BlogPosts     []BlogPostData   `json:"blog_posts,omitempty"`
	HasPagination bool             `json:"has_pagination,omitempty"`
	StructuredData []string         `json:"structured_data,omitempty"` // JSON-LD structured data scripts
	Breadcrumbs   []BreadcrumbItem `json:"breadcrumbs,omitempty"`     // Breadcrumb navigation
	SEOHelpers    SEOHelpers       `json:"seo_helpers"`               // SEO utility functions
	// Template routing flags
	IsHome        bool             `json:"is_home,omitempty"`         // True for homepage
	IsContact     bool             `json:"is_contact,omitempty"`      // True for contact page
}

// BreadcrumbItem represents a single breadcrumb
type BreadcrumbItem struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	Current bool `json:"current"` // true for the current page
}

// SEOHelpers provides SEO utility data for templates
type SEOHelpers struct {
	SiteName        string   `json:"site_name"`
	SiteDescription string   `json:"site_description"`
	SocialProfiles  []string `json:"social_profiles"`
	LogoURL         string   `json:"logo_url"`
	AuthorName      string   `json:"author_name"`
	AuthorEmail     string   `json:"author_email"`
	PublisherName   string   `json:"publisher_name"`
	PublisherLogo   string   `json:"publisher_logo"`
}

// BlogPostData represents blog post data for listing
type BlogPostData struct {
	*content.Content
	Snippet     string `json:"snippet"`
	AuthorName  string `json:"author_name"`
	ReadingTime int    `json:"reading_time"`
}

// SiteData contains site-wide information
type SiteData struct {
	Title           string                    `json:"title"`
	Description     string                    `json:"description"`
	BaseURL         string                    `json:"base_url"`
	DefaultOGImage  *content.FeaturedImageData `json:"default_og_image,omitempty"`
	Analytics       *AnalyticsData            `json:"analytics,omitempty"`
}

// AnalyticsData contains analytics configuration for templates
type AnalyticsData struct {
	GoogleAnalyticsID  string `json:"google_analytics_id,omitempty"`
	GoogleTagManagerID string `json:"google_tag_manager_id,omitempty"`
	PlausibleDomain    string `json:"plausible_domain,omitempty"`
	PlausibleSrc       string `json:"plausible_src,omitempty"`
	FathomSiteID       string `json:"fathom_site_id,omitempty"`
	FathomSrc          string `json:"fathom_src,omitempty"`
	CustomHeadScript   string `json:"custom_head_script,omitempty"`
	CustomBodyScript   string `json:"custom_body_script,omitempty"`
	Enabled            bool   `json:"enabled"`
}

// MetaData contains page metadata
type MetaData struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Keywords    []string `json:"keywords"`
	Author      string   `json:"author"`
	OGImage     string   `json:"og_image"`
	// SEO-specific meta data
	CanonicalURL    string `json:"canonical_url"`
	RobotsDirective string `json:"robots_directive"`
	IsSyndicated    bool   `json:"is_syndicated"`
	PublishedTime   string `json:"published_time"`
	ModifiedTime    string `json:"modified_time"`
}

type Service struct {
	templates      *template.Template
	templateDir    string
	activeTemplateDir string // Current active template directory
	siteData       SiteData
	analyzer       *TemplateAnalyzer
	contentSvc     ContentService // Interface to avoid circular imports
	schemaSvc      SchemaService  // Interface for structured data generation
	authSvc        AuthService    // Interface for user/author data
	settingsSvc    SettingsService // Interface for settings
	templateMappings map[string]string // Template name mappings from database
}

// SchemaService interface to avoid circular imports
type SchemaService interface {
	GenerateWebSiteSchema(name, description string) (string, error)
	GenerateOrganizationSchema(name, description, logoURL string, socialProfiles []string) (string, error)
	GenerateArticleSchema(c *content.Content, authorName, authorEmail, publisherName, publisherLogoURL string, categories []string) (string, error)
}

// ContentService interface to avoid circular imports
type ContentService interface {
	GetNavigationItems() ([]content.Content, error)
	ListContent(req content.ListContentRequest) ([]content.Content, int, error)
}

// AuthService interface to avoid circular imports
type AuthService interface {
	GetUserByID(userID string) (*auth.User, error)
}

// SettingsService interface to avoid circular imports
type SettingsService interface {
	GetActiveTemplate() (string, error)
	GetTemplateMappings() (map[string]string, error)
}