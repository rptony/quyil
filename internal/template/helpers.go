package template

import (
	"fmt"
	"strings"

	"github.com/rptony/quyil/internal/content"
)

// extractDescription extracts a description from markdown content
func (s *Service) extractDescription(markdown string, maxLength int) string {
	// Simple extraction - just take first paragraph
	// In production, you'd want more sophisticated extraction
	if len(markdown) > maxLength {
		return markdown[:maxLength] + "..."
	}
	return markdown
}

// extractSnippet extracts a snippet from markdown content for blog listing
func (s *Service) extractSnippet(markdown string, maxLength int) string {
	// Remove markdown formatting for clean snippet
	cleaned := markdown

	// Remove headers
	cleaned = strings.ReplaceAll(cleaned, "#", "")

	// Remove code blocks and inline code
	cleaned = strings.ReplaceAll(cleaned, "`", "")

	// Remove links but keep text
	cleaned = strings.ReplaceAll(cleaned, "[", "")
	cleaned = strings.ReplaceAll(cleaned, "]", "")

	// Remove extra whitespace
	cleaned = strings.TrimSpace(cleaned)

	// Take first paragraph or sentence
	lines := strings.Split(cleaned, "\n")
	if len(lines) > 0 {
		firstParagraph := strings.TrimSpace(lines[0])
		if firstParagraph != "" {
			if len(firstParagraph) > maxLength {
				// Try to cut at word boundary
				if idx := strings.LastIndex(firstParagraph[:maxLength], " "); idx > maxLength/2 {
					return firstParagraph[:idx] + "..."
				}
				return firstParagraph[:maxLength] + "..."
			}
			return firstParagraph
		}
	}

	// Fallback to character limit
	if len(cleaned) > maxLength {
		if idx := strings.LastIndex(cleaned[:maxLength], " "); idx > maxLength/2 {
			return cleaned[:idx] + "..."
		}
		return cleaned[:maxLength] + "..."
	}
	return cleaned
}

// calculateReadingTime estimates reading time in minutes based on word count
func (s *Service) calculateReadingTime(markdown string) int {
	// Average reading speed is about 200-250 words per minute
	wordsPerMinute := 225

	// Count words in markdown content
	words := strings.Fields(markdown)
	wordCount := len(words)

	// Calculate reading time
	readingTime := wordCount / wordsPerMinute
	if readingTime == 0 {
		readingTime = 1 // Minimum 1 minute
	}

	return readingTime
}

// buildPageData builds the complete page data with navigation
func (s *Service) buildPageData(c *content.Content) PageData {
	// Build canonical URL
	canonicalURL := s.siteData.BaseURL
	if c.CanonicalURL != nil && *c.CanonicalURL != "" {
		canonicalURL = *c.CanonicalURL
	} else if c.RoutePath != nil && *c.RoutePath != "" {
		canonicalURL += *c.RoutePath
	} else {
		canonicalURL += "/" + c.Slug
	}

	// Extract keywords from categories and tags
	var keywords []string
	for _, cat := range c.Categories {
		keywords = append(keywords, cat.Name)
	}
	for _, tag := range c.Tags {
		keywords = append(keywords, tag.Name)
	}

	// Get author information
	var authorName string = "Author" // fallback
	var authorEmail string
	var socialProfiles []string
	
	if s.authSvc != nil {
		if author, err := s.authSvc.GetUserByID(c.AuthorID); err == nil && author != nil {
			authorName = author.GetDisplayName()
			authorEmail = author.Email
			socialProfiles = author.GetSocialProfiles()
		} else {
			fmt.Printf("Warning: Failed to get author for content %s: %v\n", c.ID, err)
		}
	}

	data := PageData{
		Site:    s.siteData,
		Content: c,
		Meta: MetaData{
			Title:           c.Title + " | " + s.siteData.Title,
			Description:     s.extractDescription(c.Markdown, 160),
			Keywords:        keywords,
			Author:          authorName,
			CanonicalURL:    canonicalURL,
			RobotsDirective: c.MetaRobots,
			IsSyndicated:    c.IsSyndicated,
			PublishedTime:   c.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			ModifiedTime:    c.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		},
		SEOHelpers: SEOHelpers{
			SiteName:        s.siteData.Title,
			SiteDescription: s.siteData.Description,
			SocialProfiles:  socialProfiles,
			LogoURL:         "",         // TODO: Get from settings
			AuthorName:      authorName,
			AuthorEmail:     authorEmail,
			PublisherName:   s.siteData.Title,
			PublisherLogo:   "",         // TODO: Get from settings
		},
		// Set template routing flags
		IsHome:    c.IsHomepage,
		IsContact: c.Slug == "contact" || (c.TemplateName != nil && *c.TemplateName == "contact"),
	}
	

	// Build breadcrumbs
	data.Breadcrumbs = s.buildBreadcrumbs(c)

	// Add navigation if content service is available
	if s.contentSvc != nil {
		navigation, err := s.buildNavigation(c)
		if err != nil {
			fmt.Printf("Warning: Failed to build navigation: %v\n", err)
		} else {
			data.Navigation = navigation
		}
	}

	// Add structured data if schema service is available
	if s.schemaSvc != nil {
		structuredData := s.buildStructuredData(c)
		data.StructuredData = structuredData
	}

	return data
}

// buildNavigation builds navigation items from content
func (s *Service) buildNavigation(currentContent *content.Content) ([]NavigationItem, error) {
	navContent, err := s.contentSvc.GetNavigationItems()
	if err != nil {
		return nil, fmt.Errorf("failed to get navigation items: %w", err)
	}

	// Group items by parent (for hierarchical navigation)
	parentMap := make(map[string][]NavigationItem)
	var rootItems []NavigationItem

	for _, item := range navContent {
		navItem := NavigationItem{
			Title:       item.Title,
			URL:         s.getItemURL(&item),
			IsActive:    s.isActiveItem(&item, currentContent),
			IsHomepage:  item.IsHomepage,
			ContentType: string(item.Type),
		}

		if item.NavParentID != nil && *item.NavParentID != "" {
			// This is a child item
			parentID := *item.NavParentID
			parentMap[parentID] = append(parentMap[parentID], navItem)
		} else {
			// This is a root item
			rootItems = append(rootItems, navItem)
		}
	}

	// Add children to their parents
	for i, item := range rootItems {
		if children, hasChildren := parentMap[getContentID(navContent, item.Title)]; hasChildren {
			rootItems[i].Children = children
		}
	}

	return rootItems, nil
}

// getItemURL gets the URL for a navigation item
func (s *Service) getItemURL(item *content.Content) string {
	if item.RoutePath != nil && *item.RoutePath != "" {
		return *item.RoutePath
	}

	// Fallback to slug-based URL
	if item.Type == "blog" {
		return "/blog/" + item.Slug
	}
	return "/page/" + item.Slug
}

// isActiveItem checks if a navigation item is the current active item
func (s *Service) isActiveItem(navItem, currentContent *content.Content) bool {
	if currentContent == nil {
		return false
	}
	return navItem.ID == currentContent.ID
}

// getContentID finds content ID by title (helper for parent-child relationships)
func getContentID(items []content.Content, title string) string {
	for _, item := range items {
		if item.Title == title {
			return item.ID
		}
	}
	return ""
}

// buildStructuredData generates JSON-LD structured data for a page
func (s *Service) buildStructuredData(c *content.Content) []string {
	var schemas []string

	// Add WebSite schema on homepage
	if c.IsHomepage {
		if websiteSchema, err := s.schemaSvc.GenerateWebSiteSchema(s.siteData.Title, s.siteData.Description); err == nil {
			schemas = append(schemas, websiteSchema)
		} else {
			fmt.Printf("Warning: Failed to generate WebSite schema: %v\n", err)
		}

		// Add Organization schema on homepage
		if orgSchema, err := s.schemaSvc.GenerateOrganizationSchema(
			s.siteData.Title, 
			s.siteData.Description, 
			"", // logoURL - TODO: get from settings
			[]string{}, // socialProfiles - TODO: get from settings
		); err == nil {
			schemas = append(schemas, orgSchema)
		} else {
			fmt.Printf("Warning: Failed to generate Organization schema: %v\n", err)
		}
	}

	// Add Article/BlogPosting schema for content
	if c.Type == "blog" || c.Type == "page" {
		// Get author information for structured data
		authorName := "Author" // fallback
		authorEmail := ""
		var categories []string
		
		// Get real author data
		if s.authSvc != nil {
			if author, err := s.authSvc.GetUserByID(c.AuthorID); err == nil && author != nil {
				authorName = author.GetDisplayName()
				authorEmail = author.Email
			}
		}
		
		// Extract category names
		for _, cat := range c.Categories {
			categories = append(categories, cat.Name)
		}
		
		if articleSchema, err := s.schemaSvc.GenerateArticleSchema(
			c,
			authorName,
			authorEmail,
			s.siteData.Title, // publisher name
			"", // publisher logo URL - TODO: get from settings
			categories,
		); err == nil {
			schemas = append(schemas, articleSchema)
		} else {
			fmt.Printf("Warning: Failed to generate Article schema: %v\n", err)
		}
	}

	return schemas
}

// buildBreadcrumbs generates breadcrumb navigation for a page
func (s *Service) buildBreadcrumbs(c *content.Content) []BreadcrumbItem {
	breadcrumbs := []BreadcrumbItem{
		{
			Name: "Home",
			URL:  "/",
			Current: false,
		},
	}

	// Add type-specific breadcrumb
	if c.Type == "blog" {
		breadcrumbs = append(breadcrumbs, BreadcrumbItem{
			Name: "Blog",
			URL:  "/blog",
			Current: false,
		})
	}

	// Add category breadcrumbs if available
	if len(c.Categories) > 0 {
		// Use the first category for breadcrumb
		cat := c.Categories[0]
		breadcrumbs = append(breadcrumbs, BreadcrumbItem{
			Name: cat.Name,
			URL:  "/category/" + cat.Slug,
			Current: false,
		})
	}

	// Add current page
	breadcrumbs = append(breadcrumbs, BreadcrumbItem{
		Name: c.Title,
		URL:  "",
		Current: true,
	})

	return breadcrumbs
}