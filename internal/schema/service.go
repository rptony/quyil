package schema

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/rptony/quyil/internal/content"
)

// Service handles JSON-LD structured data generation
type Service struct {
	baseURL string
}

func NewService(baseURL string) *Service {
	return &Service{
		baseURL: baseURL,
	}
}

// Organization represents schema.org Organization
type Organization struct {
	Context     string `json:"@context"`
	Type        string `json:"@type"`
	Name        string `json:"name"`
	URL         string `json:"url"`
	Logo        string `json:"logo,omitempty"`
	SameAs      []string `json:"sameAs,omitempty"`
	Description string `json:"description,omitempty"`
}

// WebSite represents schema.org WebSite with search action
type WebSite struct {
	Context       string           `json:"@context"`
	Type          string           `json:"@type"`
	Name          string           `json:"name"`
	URL           string           `json:"url"`
	Description   string           `json:"description,omitempty"`
	PotentialAction *SearchAction  `json:"potentialAction,omitempty"`
}

// SearchAction represents schema.org SearchAction
type SearchAction struct {
	Type       string `json:"@type"`
	Target     string `json:"target"`
	QueryInput string `json:"query-input"`
}

// Article represents schema.org Article/BlogPosting
type Article struct {
	Context            string       `json:"@context"`
	Type               string       `json:"@type"`
	Headline           string       `json:"headline"`
	Description        string       `json:"description,omitempty"`
	DatePublished      string       `json:"datePublished"`
	DateModified       string       `json:"dateModified"`
	Author             *Person      `json:"author,omitempty"`
	Publisher          *Organization `json:"publisher,omitempty"`
	Image              interface{}  `json:"image,omitempty"`
	MainEntityOfPage   string       `json:"mainEntityOfPage"`
	WordCount          int          `json:"wordCount,omitempty"`
	ArticleBody        string       `json:"articleBody,omitempty"`
	Keywords           []string     `json:"keywords,omitempty"`
}

// Person represents schema.org Person
type Person struct {
	Type  string `json:"@type"`
	Name  string `json:"name"`
	URL   string `json:"url,omitempty"`
	Email string `json:"email,omitempty"`
}

// ImageObject represents schema.org ImageObject
type ImageObject struct {
	Type   string `json:"@type"`
	URL    string `json:"url"`
	Width  int    `json:"width,omitempty"`
	Height int    `json:"height,omitempty"`
}

// BreadcrumbList represents schema.org BreadcrumbList
type BreadcrumbList struct {
	Context      string         `json:"@context"`
	Type         string         `json:"@type"`
	ItemListElement []ListItem  `json:"itemListElement"`
}

// ListItem represents an item in BreadcrumbList
type ListItem struct {
	Type     string `json:"@type"`
	Position int    `json:"position"`
	Name     string `json:"name"`
	Item     string `json:"item,omitempty"`
}

// FAQ represents schema.org FAQPage
type FAQ struct {
	Context        string     `json:"@context"`
	Type           string     `json:"@type"`
	MainEntity     []Question `json:"mainEntity"`
}

// Question represents a question in FAQPage
type Question struct {
	Type          string `json:"@type"`
	Name          string `json:"name"`
	AcceptedAnswer Answer `json:"acceptedAnswer"`
}

// Answer represents an answer in FAQPage
type Answer struct {
	Type string `json:"@type"`
	Text string `json:"text"`
}

// GenerateOrganizationSchema generates Organization structured data
func (s *Service) GenerateOrganizationSchema(name, description, logoURL string, socialProfiles []string) (string, error) {
	org := Organization{
		Context:     "https://schema.org",
		Type:        "Organization",
		Name:        name,
		URL:         s.baseURL,
		Description: description,
		Logo:        logoURL,
		SameAs:      socialProfiles,
	}

	jsonData, err := json.Marshal(org)
	if err != nil {
		return "", fmt.Errorf("failed to marshal organization schema: %w", err)
	}

	return string(jsonData), nil
}

// GenerateWebSiteSchema generates WebSite structured data with search action
func (s *Service) GenerateWebSiteSchema(name, description string) (string, error) {
	website := WebSite{
		Context:     "https://schema.org",
		Type:        "WebSite",
		Name:        name,
		URL:         s.baseURL,
		Description: description,
		PotentialAction: &SearchAction{
			Type:       "SearchAction",
			Target:     s.baseURL + "/search?q={search_term_string}",
			QueryInput: "required name=search_term_string",
		},
	}

	jsonData, err := json.Marshal(website)
	if err != nil {
		return "", fmt.Errorf("failed to marshal website schema: %w", err)
	}

	return string(jsonData), nil
}

// GenerateArticleSchema generates Article/BlogPosting structured data
func (s *Service) GenerateArticleSchema(c *content.Content, authorName, authorEmail, publisherName, publisherLogoURL string, categories []string) (string, error) {
	// Determine article type
	articleType := "Article"
	if c.Type == content.ContentTypeBlog {
		articleType = "BlogPosting"
	}

	// Build article URL
	var articleURL string
	if c.RoutePath != nil && *c.RoutePath != "" {
		articleURL = s.baseURL + *c.RoutePath
	} else {
		if c.Type == content.ContentTypeBlog {
			articleURL = s.baseURL + "/blog/" + c.Slug
		} else {
			articleURL = s.baseURL + "/page/" + c.Slug
		}
	}

	// Count words in content
	wordCount := s.countWords(c.Markdown)

	// Create article schema
	article := Article{
		Context:          "https://schema.org",
		Type:             articleType,
		Headline:         c.Title,
		DatePublished:    c.CreatedAt.Format(time.RFC3339),
		DateModified:     c.UpdatedAt.Format(time.RFC3339),
		MainEntityOfPage: articleURL,
		WordCount:        wordCount,
		Keywords:         categories,
	}

	// Add author if available
	if authorName != "" {
		article.Author = &Person{
			Type:  "Person",
			Name:  authorName,
			Email: authorEmail,
		}
	}

	// Add publisher
	if publisherName != "" {
		article.Publisher = &Organization{
			Type: "Organization",
			Name: publisherName,
			URL:  s.baseURL,
		}
		if publisherLogoURL != "" {
			article.Publisher.Logo = publisherLogoURL
		}
	}

	// Add featured image if available
	if c.FeaturedImage != nil {
		if c.FeaturedImage.Width != nil && c.FeaturedImage.Height != nil {
			article.Image = ImageObject{
				Type:   "ImageObject",
				URL:    c.FeaturedImage.URL,
				Width:  *c.FeaturedImage.Width,
				Height: *c.FeaturedImage.Height,
			}
		} else {
			article.Image = c.FeaturedImage.URL
		}
	}

	jsonData, err := json.Marshal(article)
	if err != nil {
		return "", fmt.Errorf("failed to marshal article schema: %w", err)
	}

	return string(jsonData), nil
}

// GenerateBreadcrumbSchema generates BreadcrumbList structured data
func (s *Service) GenerateBreadcrumbSchema(breadcrumbs []BreadcrumbItem) (string, error) {
	listItems := []ListItem{}
	
	for i, crumb := range breadcrumbs {
		item := ListItem{
			Type:     "ListItem",
			Position: i + 1,
			Name:     crumb.Name,
		}
		
		// Don't include URL for the last item (current page)
		if i < len(breadcrumbs)-1 {
			item.Item = s.baseURL + crumb.URL
		}
		
		listItems = append(listItems, item)
	}

	breadcrumbList := BreadcrumbList{
		Context:         "https://schema.org",
		Type:            "BreadcrumbList",
		ItemListElement: listItems,
	}

	jsonData, err := json.Marshal(breadcrumbList)
	if err != nil {
		return "", fmt.Errorf("failed to marshal breadcrumb schema: %w", err)
	}

	return string(jsonData), nil
}

// BreadcrumbItem represents a single breadcrumb
type BreadcrumbItem struct {
	Name string
	URL  string
}

// GenerateFAQSchema generates FAQPage structured data
func (s *Service) GenerateFAQSchema(faqs []FAQItem) (string, error) {
	questions := []Question{}
	
	for _, faq := range faqs {
		questions = append(questions, Question{
			Type: "Question",
			Name: faq.Question,
			AcceptedAnswer: Answer{
				Type: "Answer",
				Text: faq.Answer,
			},
		})
	}

	faqPage := FAQ{
		Context:    "https://schema.org",
		Type:       "FAQPage",
		MainEntity: questions,
	}

	jsonData, err := json.Marshal(faqPage)
	if err != nil {
		return "", fmt.Errorf("failed to marshal FAQ schema: %w", err)
	}

	return string(jsonData), nil
}

// FAQItem represents a single FAQ
type FAQItem struct {
	Question string
	Answer   string
}

// Helper function to count words in markdown content
func (s *Service) countWords(text string) int {
	// Simple word count - could be improved
	words := 0
	inWord := false
	
	for _, r := range text {
		if r == ' ' || r == '\n' || r == '\t' || r == '\r' {
			if inWord {
				words++
				inWord = false
			}
		} else {
			inWord = true
		}
	}
	
	if inWord {
		words++
	}
	
	return words
}