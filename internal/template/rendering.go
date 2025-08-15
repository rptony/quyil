package template

import (
	"fmt"
	"io"

	"github.com/rptony/quyil/internal/content"
)

// RenderPage renders a page using the page template
func (s *Service) RenderPage(w io.Writer, c *content.Content) error {
	data := s.buildPageData(c)
	
	// Check if content has a specific template name set
	if c.TemplateName != nil && *c.TemplateName != "" {
		// Use the specific template name directly
		templateName := s.resolveTemplateName(*c.TemplateName, []string{"page", "single", "content"})
		return s.templates.ExecuteTemplate(w, templateName, data)
	}
	
	// Fall back to type-based template resolution
	templateName := s.resolveTemplateName("page", []string{"single", "content"})
	return s.templates.ExecuteTemplate(w, templateName, data)
}

// RenderBlog renders a blog post using the blog template
func (s *Service) RenderBlog(w io.Writer, c *content.Content) error {
	data := s.buildPageData(c)
		
	templateName := s.resolveTemplateName("blog_single", []string{"blog-single", "single", "page"})
	err := s.templates.ExecuteTemplate(w, templateName, data)
	if err != nil {
		fmt.Printf("ERROR RenderBlog: Template execution failed: %v\n", err)
	}
	return err
}

// RenderListingPageWithData renders a listing page with pre-fetched blog posts
func (s *Service) RenderListingPageWithData(w io.Writer, listingContent *content.Content, blogPosts []BlogPostData, hasPagination bool) error {
	data := PageData{
		Site: s.siteData,
		Meta: MetaData{
			Title:       listingContent.Title + " | " + s.siteData.Title,
			Description: s.extractSnippet(listingContent.Markdown, 160),
		},
		Content:       listingContent,
		BlogPosts:     blogPosts,
		HasPagination: hasPagination,
	}

	// Add navigation if available
	if s.contentSvc != nil {
		navigation, err := s.buildNavigation(nil)
		if err == nil {
			data.Navigation = navigation
		}
	}

	// Determine template name with fallbacks
	templateName := "blog"
	if listingContent.TemplateName != nil && *listingContent.TemplateName != "" {
		templateName = *listingContent.TemplateName
	}
	
	// Resolve template name (find alternatives if the primary doesn't exist)
	resolvedTemplate := s.resolveTemplateName(templateName, []string{"blog-list", "listing"})
		err := s.templates.ExecuteTemplate(w, resolvedTemplate, data)
	if err != nil {
		fmt.Printf("ERROR: Template execution failed: %v\n", err)
	}
	return err
}

func (s *Service) RenderListingPage(w io.Writer, listingContent *content.Content) error {
	if s.contentSvc == nil {
		return fmt.Errorf("content service not available")
	}

	// Determine what type of content to list
	listingType := "blog" // default
	if listingContent.ListingType != nil && *listingContent.ListingType != "" {
		listingType = *listingContent.ListingType
	}

	// Determine limit
	limit := 10 // default
	if listingContent.ListingLimit != nil {
		limit = *listingContent.ListingLimit
	}

	// Build content request based on listing type
	published := true
	var listReq content.ListContentRequest

	switch listingType {
	case "blog":
		listReq = content.ListContentRequest{
			Type:      content.ContentTypeBlog,
			Published: &published,
			Limit:     limit,
			Offset:    0,
		}
	case "page":
		listReq = content.ListContentRequest{
			Type:      content.ContentTypePage,
			Published: &published,
			Limit:     limit,
			Offset:    0,
		}
	case "all":
		listReq = content.ListContentRequest{
			Published: &published,
			Limit:     limit,
			Offset:    0,
		}
	default:
		return fmt.Errorf("unsupported listing type: %s", listingType)
	}

	items, _, err := s.contentSvc.ListContent(listReq)
	if err != nil {
		return fmt.Errorf("failed to get content items: %w", err)
	}


	// Convert to blog post data with snippets for consistency
	blogPosts := make([]BlogPostData, len(items))
	for i, item := range items {
		// Get author name for each blog post
		authorName := "Author" // fallback
		if s.authSvc != nil {
			if author, err := s.authSvc.GetUserByID(item.AuthorID); err == nil && author != nil {
				authorName = author.GetDisplayName()
			}
		}
		
		blogPosts[i] = BlogPostData{
			Content:     &item,
			Snippet:     s.extractSnippet(item.Markdown, 200),
			AuthorName:  authorName,
			ReadingTime: s.calculateReadingTime(item.Markdown),
		}
	}

	data := PageData{
		Site: s.siteData,
		Meta: MetaData{
			Title:       listingContent.Title + " | " + s.siteData.Title,
			Description: s.extractSnippet(listingContent.Markdown, 160),
		},
		Content:   listingContent,
		BlogPosts: blogPosts,
	}

	// Add navigation if available
	if s.contentSvc != nil {
		navigation, err := s.buildNavigation(nil)
		if err == nil {
			data.Navigation = navigation
		}
	}

	// Determine template name with fallbacks
	templateName := "blog"
	if listingContent.TemplateName != nil && *listingContent.TemplateName != "" {
		templateName = *listingContent.TemplateName
	}
	
	// Resolve template name (find alternatives if the primary doesn't exist)
	resolvedTemplate := s.resolveTemplateName(templateName, []string{"blog-list", "listing"})

	return s.templates.ExecuteTemplate(w, resolvedTemplate, data)
}

// resolveTemplateName resolves a template name to an available template using database mappings first
func (s *Service) resolveTemplateName(templateName string, fallbacks []string) string {
	
	// First try the database mapping
	if s.templateMappings != nil {
		if mappedName, exists := s.templateMappings[templateName]; exists {
			if s.templates.Lookup(mappedName) != nil {
				return mappedName
			}
		}
	}
	
	// Then try the exact name
	if s.templates.Lookup(templateName) != nil {
		return templateName
	}
	
	// Try with .html extension
	templateWithExt := templateName + ".html"
	if s.templates.Lookup(templateWithExt) != nil {
		return templateWithExt
	}
	
	// Try fallback options
	for _, fallback := range fallbacks {
		if s.templates.Lookup(fallback) != nil {
			return fallback
		}
	}
	
	// Return original name if nothing found (will cause error, but more informative)
	return templateName
}

// RenderWithTemplate renders content using a specific template name
func (s *Service) RenderWithTemplate(w io.Writer, c *content.Content, templateName string) error {
	data := s.buildPageData(c)

	// Get template info for adaptive rendering
	_, exists := s.analyzer.GetTemplateInfo(templateName)
	if !exists {
		// Template not found, use default rendering
		return s.templates.ExecuteTemplate(w, templateName, data)
	}

	// Always use the requested template directly - it will handle base template invocation internally
	
	// Try to execute the base template directly with the home-content block available
	if templateName == "home.html" {
		return s.templates.ExecuteTemplate(w, "base", data)
	}
	
	return s.templates.ExecuteTemplate(w, templateName, data)
}