# Template Development Guide for Quyil CMS

This comprehensive guide covers everything you need to know to create templates for Quyil CMS, based on the actual template system implementation.

## Table of Contents

- [Overview](#overview)
- [Template System Architecture](#template-system-architecture)
- [Quick Start](#quick-start)
- [Directory Structure](#directory-structure)
- [Data Structures](#data-structures)
- [Template Functions](#template-functions)
- [Template Types and Patterns](#template-types-and-patterns)
- [Advanced Features](#advanced-features)
- [SEO and Performance](#seo-and-performance)
- [Template Analysis and Debugging](#template-analysis-and-debugging)
- [Best Practices](#best-practices)
- [Examples](#examples)
- [Migration Guide](#migration-guide)

## Overview

Quyil CMS uses Go's powerful template system to render content. The template engine supports:

- **Go HTML Templates**: Full Go template syntax with automatic HTML escaping
- **Template Inheritance**: Base templates with content blocks
- **Dynamic Template Resolution**: Database-driven template mappings
- **Automatic Template Analysis**: Intelligent template structure detection
- **Built-in SEO**: Comprehensive meta tags and structured data
- **Responsive Navigation**: Automatic navigation generation from content

### Key Concepts

- **Base Templates**: Define the overall page structure (HTML, head, body)
- **Content Templates**: Define specific content blocks
- **Template Mappings**: Database configuration linking content types to templates
- **Template Resolution**: Automatic fallback system for missing templates
- **PageData**: The complete data structure passed to every template

## Template System Architecture

### Template Service Components

The template system consists of several key components:

1. **Service (`service.go`)**: Main template service handling loading and rendering
2. **Rendering (`rendering.go`)**: Template execution and content-specific rendering
3. **Helpers (`helpers.go`)**: Utility functions for data processing
4. **Analyzer (`analyzer.go`)**: Automatic template structure analysis
5. **Defaults (`defaults.go`)**: Built-in default templates

### Template Resolution Process

```mermaid
graph TD
    A[Content Request] --> B[Check Template Mapping]
    B --> C{Mapping Exists?}
    C -->|Yes| D[Use Mapped Template]
    C -->|No| E[Use Content Type Default]
    D --> F[Resolve Template Name]
    E --> F
    F --> G{Template Exists?}
    G -->|Yes| H[Execute Template]
    G -->|No| I[Try Fallbacks]
    I --> J{Fallback Found?}
    J -->|Yes| H
    J -->|No| K[Error]
```

### Data Flow

```mermaid
graph TD
    A[Content] --> B[Build PageData]
    B --> C[Add Navigation]
    C --> D[Add SEO Meta]
    D --> E[Add Structured Data]
    E --> F[Add Breadcrumbs]
    F --> G[Execute Template]
    G --> H[Rendered HTML]
```

## Quick Start

### 1. Create Your First Template

```bash
# Create templates directory
mkdir -p templates/mytheme

# Create base template
cat > templates/mytheme/base.html << 'EOF'
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Meta.Title}}</title>
    <meta name="description" content="{{.Meta.Description}}">
</head>
<body>
    <header>
        <h1>{{.Site.Title}}</h1>
        <nav>
            {{range .Navigation}}
            <a href="{{.URL}}"{{if .IsActive}} class="active"{{end}}>{{.Title}}</a>
            {{end}}
        </nav>
    </header>
    
    <main>
        {{block "content" .}}{{end}}
    </main>
    
    <footer>
        <p>&copy; {{.Site.Title}}</p>
    </footer>
</body>
</html>
EOF

# Create page template
cat > templates/mytheme/page.html << 'EOF'
{{define "content"}}
<article>
    <h1>{{.Content.Title}}</h1>
    {{.Content.HTML | safeHTML}}
</article>
{{end}}

{{template "base.html" .}}
EOF
```

### 2. Configure Template Directory

```bash
# Start Quyil with your template directory
quyil serve --template ./templates/mytheme
```

### 3. Test Your Template

Visit your site and verify that pages render with your new template.

## Directory Structure

### Flat Structure (Simple)

```
templates/
├── base.html              # Base layout
├── page.html              # Static pages
├── blog.html              # Blog posts
├── blog-list.html         # Blog listing
├── home.html              # Homepage
└── contact.html           # Contact page
```

### Organized Structure (Recommended)

```
templates/
├── mytheme/
│   ├── layouts/
│   │   ├── base.html      # Main layout
│   │   └── minimal.html   # Minimal layout
│   ├── pages/
│   │   ├── home.html      # Homepage
│   │   ├── page.html      # Static pages
│   │   ├── blog.html      # Blog posts
│   │   ├── blog-list.html # Blog listing
│   │   └── contact.html   # Contact page
│   ├── partials/
│   │   ├── header.html    # Site header
│   │   ├── footer.html    # Site footer
│   │   └── nav.html       # Navigation
│   └── assets/
│       ├── css/
│       ├── js/
│       └── images/
└── othertheme/
    └── ...
```

### Template Categories

The analyzer automatically detects template categories:

- **layout**: Base templates with full HTML structure
- **page**: Content templates for specific page types  
- **partial**: Reusable template components

## Data Structures

### Complete PageData Structure

Every template receives a `PageData` object with this structure:

```go
type PageData struct {
    Site          SiteData              // Site-wide information
    Content       *content.Content      // Current page/post content
    Meta          MetaData              // SEO metadata
    Navigation    []NavigationItem      // Site navigation
    BlogPosts     []BlogPostData        // Blog posts (for listing pages)
    HasPagination bool                  // Pagination availability
    StructuredData []string             // JSON-LD structured data
    Breadcrumbs   []BreadcrumbItem      // Breadcrumb navigation
    SEOHelpers    SEOHelpers            // SEO utility data
    IsHome        bool                  // Homepage flag
    IsContact     bool                  // Contact page flag
}
```

### SiteData

```go
type SiteData struct {
    Title           string                    // Site title
    Description     string                    // Site description
    BaseURL         string                    // Site base URL
    DefaultOGImage  *content.FeaturedImageData // Default social image
    Analytics       *AnalyticsData            // Analytics configuration
}
```

### Content Object

```go
type Content struct {
    ID              string               // Unique content ID
    Title           string               // Content title
    Slug            string               // URL slug
    Markdown        string               // Original markdown
    HTML            string               // Rendered HTML
    Type            string               // "blog" or "page"
    AuthorID        string               // Author user ID
    Published       bool                 // Publication status
    RoutePath       *string              // Custom route path
    TemplateName    *string              // Custom template name
    ShowInNav       bool                 // Include in navigation
    NavOrder        int                  // Navigation order
    NavParentID     *string              // Parent for hierarchical nav
    IsHomepage      bool                 // Homepage flag
    IsListingPage   bool                 // Listing page flag
    ListingType     *string              // Type of content to list
    ListingLimit    *int                 // Number of items to list
    FeaturedImageID *string              // Featured image ID
    CanonicalURL    *string              // Custom canonical URL
    IsSyndicated    bool                 // Syndicated content flag
    OriginalSourceURL *string            // Original source for syndicated
    MetaRobots      string               // Robots directive
    Categories      []Category           // Associated categories
    Tags            []Tag                // Associated tags
    FeaturedImage   *FeaturedImageData   // Featured image data
    CreatedAt       time.Time            // Creation timestamp
    UpdatedAt       time.Time            // Last update timestamp
}
```

### MetaData (Enhanced)

```go
type MetaData struct {
    Title           string   // SEO-optimized title
    Description     string   // SEO description
    Keywords        []string // Keywords from categories/tags
    Author          string   // Real author display name
    OGImage         string   // Open Graph image URL
    CanonicalURL    string   // Canonical URL
    RobotsDirective string   // Robots meta directive
    IsSyndicated    bool     // Syndicated content flag
    PublishedTime   string   // ISO 8601 published time
    ModifiedTime    string   // ISO 8601 modified time
}
```

### NavigationItem

```go
type NavigationItem struct {
    Title       string           // Display title
    URL         string           // Link URL
    IsActive    bool             // Current page flag
    IsHomepage  bool             // Homepage flag
    Children    []NavigationItem // Child items
    ContentType string           // Content type
}
```

### BlogPostData

```go
type BlogPostData struct {
    *content.Content           // Embedded content
    Snippet     string         // Excerpt for listing
    AuthorName  string         // Display name
    ReadingTime int           // Estimated reading time
}
```

## Template Functions

### Built-in Template Functions

Quyil provides these template functions:

#### Date/Time Functions
```html
{{.Content.CreatedAt | formatDate}}        <!-- January 2, 2006 -->
{{.Content.CreatedAt | formatDateTime}}    <!-- January 2, 2006 at 3:04 PM -->
```

#### Content Functions
```html
{{.Content.HTML | safeHTML}}               <!-- Render HTML safely -->
{{.CustomScript | safeJS}}                 <!-- Render JavaScript safely -->
```

#### SEO Functions
```html
{{seoTitle .Content.Title .Site.Title}}                    <!-- Build SEO title -->
{{seoDescription .Content.Markdown 160}}                   <!-- Truncate description -->
{{buildCanonicalURL .Site.BaseURL .Content.RoutePath .Content.Slug}} <!-- Build canonical URL -->
{{joinKeywords .Content.Categories .Content.Tags}}         <!-- Join categories and tags -->
```

#### Utility Functions
```html
{{join .Meta.Keywords ", "}}               <!-- Join string arrays -->
```

### SEO Function Details

#### `seoTitle`
Builds SEO-optimized titles:
```html
{{seoTitle .Content.Title .Site.Title}}
<!-- Results:
- If title is empty: "Site Title"
- If title equals site title: "Title"
- Otherwise: "Page Title | Site Title"
-->
```

#### `seoDescription`
Truncates content at word boundaries:
```html
{{seoDescription .Content.Markdown 160}}
<!-- Truncates to 160 characters, preserving word boundaries -->
```

#### `buildCanonicalURL`
Builds canonical URLs with fallbacks:
```html
{{buildCanonicalURL .Site.BaseURL .Content.RoutePath .Content.Slug}}
<!-- Uses RoutePath if set, otherwise falls back to /slug -->
```

#### `joinKeywords`
Extracts keywords from taxonomies:
```html
{{joinKeywords .Content.Categories .Content.Tags}}
<!-- Returns: "Category1, Category2, Tag1, Tag2" -->
```

## Template Types and Patterns

### Base Template Pattern

Base templates provide the HTML structure:

```html
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Meta.Title}}</title>
    <meta name="description" content="{{.Meta.Description}}">
    
    <!-- SEO Meta Tags -->
    {{if .Meta.Keywords}}<meta name="keywords" content="{{join .Meta.Keywords ", "}}">{{end}}
    {{if .Meta.Author}}<meta name="author" content="{{.Meta.Author}}">{{end}}
    <link rel="canonical" href="{{.Meta.CanonicalURL}}">
    <meta name="robots" content="{{.Meta.RobotsDirective}}">
    
    <!-- Open Graph -->
    <meta property="og:title" content="{{.Content.Title}}">
    <meta property="og:description" content="{{.Meta.Description}}">
    <meta property="og:type" content="{{if eq .Content.Type "blog"}}article{{else}}website{{end}}">
    <meta property="og:url" content="{{.Meta.CanonicalURL}}">
    {{if .Content.FeaturedImage}}
    <meta property="og:image" content="{{.Content.FeaturedImage.URL}}">
    {{end}}
    
    <!-- JSON-LD Structured Data -->
    {{range .StructuredData}}
    <script type="application/ld+json">
    {{. | safeJS}}
    </script>
    {{end}}
</head>
<body>
    <header>
        <h1>{{.Site.Title}}</h1>
        <p>{{.Site.Description}}</p>
        
        <!-- Navigation -->
        {{if .Navigation}}
        <nav>
            {{range .Navigation}}
            <a href="{{.URL}}"{{if .IsActive}} class="active"{{end}}>{{.Title}}</a>
            {{if .Children}}
                {{range .Children}}
                <a href="{{.URL}}" class="child-nav">{{.Title}}</a>
                {{end}}
            {{end}}
            {{end}}
        </nav>
        {{end}}
    </header>

    <!-- Breadcrumbs -->
    {{if .Breadcrumbs}}
    <nav aria-label="Breadcrumb">
        <ol>
            {{range .Breadcrumbs}}
            <li{{if .Current}} aria-current="page"{{end}}>
                {{if not .Current}}
                <a href="{{.URL}}">{{.Name}}</a>
                {{else}}
                {{.Name}}
                {{end}}
            </li>
            {{end}}
        </ol>
    </nav>
    {{end}}

    <main>
        {{block "content" .}}{{end}}
    </main>

    <footer>
        <p>&copy; {{.Site.Title}}</p>
    </footer>
</body>
</html>
```

### Content Template Pattern

Content templates define specific content blocks:

```html
{{define "content"}}
<article>
    <header>
        <h1>{{.Content.Title}}</h1>
        <div class="meta">
            <span>By {{.Meta.Author}}</span>
            <time datetime="{{.Content.CreatedAt.Format "2006-01-02"}}">
                {{.Content.CreatedAt | formatDate}}
            </time>
            {{if .Content.UpdatedAt.After .Content.CreatedAt}}
            <span>(Updated: {{.Content.UpdatedAt | formatDate}})</span>
            {{end}}
        </div>
    </header>
    
    {{if .Content.FeaturedImage}}
    <img src="{{.Content.FeaturedImage.URL}}" 
         alt="{{.Content.FeaturedImage.AltText}}"
         width="{{.Content.FeaturedImage.Width}}"
         height="{{.Content.FeaturedImage.Height}}">
    {{end}}
    
    <div class="content">
        {{.Content.HTML | safeHTML}}
    </div>
    
    {{if .Content.Categories}}
    <div class="categories">
        <h3>Categories:</h3>
        {{range .Content.Categories}}
        <a href="/category/{{.Slug}}" class="category">{{.Name}}</a>
        {{end}}
    </div>
    {{end}}
    
    {{if .Content.Tags}}
    <div class="tags">
        <h3>Tags:</h3>
        {{range .Content.Tags}}
        <a href="/tag/{{.Slug}}" class="tag">#{{.Name}}</a>
        {{end}}
    </div>
    {{end}}
</article>
{{end}}

{{template "base.html" .}}
```

### Blog Listing Pattern

```html
{{define "content"}}
<div class="blog-listing">
    <h1>{{.Content.Title}}</h1>
    
    {{if .BlogPosts}}
    <div class="posts">
        {{range .BlogPosts}}
        <article class="post-preview">
            <h2>
                <a href="{{if .RoutePath}}{{.RoutePath}}{{else}}/blog/{{.Slug}}{{end}}">
                    {{.Title}}
                </a>
            </h2>
            
            <div class="meta">
                <span>By {{.AuthorName}}</span>
                <time>{{.CreatedAt | formatDate}}</time>
                <span>{{.ReadingTime}} min read</span>
            </div>
            
            {{if .FeaturedImage}}
            <img src="{{.FeaturedImage.URL}}" alt="{{.FeaturedImage.AltText}}" class="featured-image">
            {{end}}
            
            <p class="excerpt">{{.Snippet}}</p>
            
            <a href="{{if .RoutePath}}{{.RoutePath}}{{else}}/blog/{{.Slug}}{{end}}" class="read-more">
                Read more →
            </a>
        </article>
        {{end}}
    </div>
    {{else}}
    <p>No blog posts available.</p>
    {{end}}
    
    {{if .HasPagination}}
    <!-- Pagination would go here -->
    {{end}}
</div>
{{end}}

{{template "base.html" .}}
```

## Advanced Features

### Template Mappings

Template mappings are stored in the database and can be configured via the admin interface or API:

```json
{
  "home": "home.html",
  "blog": "blog-list.html", 
  "page": "page.html",
  "contact": "contact.html",
  "blog_single": "blog.html"
}
```

### Custom Template Names

Content can specify custom templates:

```html
<!-- If content.TemplateName is "special-page" -->
<!-- The system will look for "special-page.html" -->
<!-- With fallbacks to "page.html", "single.html", etc. -->
```

### Template Resolution Algorithm

1. **Check database mapping**: Look for template mapping in `site_settings.template_mappings`
2. **Check custom template**: Use `content.TemplateName` if set
3. **Use type default**: Fall back to content type (blog, page)
4. **Try fallbacks**: Use predefined fallback chain
5. **Error if not found**: Log error and return 404

### Conditional Rendering

```html
<!-- Conditional content based on content type -->
{{if eq .Content.Type "blog"}}
    <!-- Blog-specific content -->
    <div class="blog-meta">
        <span>{{.Meta.Author}}</span>
        <time>{{.Content.CreatedAt | formatDate}}</time>
    </div>
{{else if eq .Content.Type "page"}}
    <!-- Page-specific content -->
    <div class="page-meta">
        <time>Last updated: {{.Content.UpdatedAt | formatDate}}</time>
    </div>
{{end}}

<!-- Conditional navigation highlighting -->
{{range .Navigation}}
<a href="{{.URL}}"{{if .IsActive}} class="active"{{end}}>{{.Title}}</a>
{{end}}

<!-- Conditional homepage content -->
{{if .IsHome}}
<section class="hero">
    <h1>Welcome to {{.Site.Title}}</h1>
    <p>{{.Site.Description}}</p>
</section>
{{end}}
```

### Analytics Integration

```html
<!-- Google Analytics -->
{{if .Site.Analytics.Enabled}}
    {{if .Site.Analytics.GoogleAnalyticsID}}
    <script async src="https://www.googletagmanager.com/gtag/js?id={{.Site.Analytics.GoogleAnalyticsID}}"></script>
    <script>
        window.dataLayer = window.dataLayer || [];
        function gtag(){dataLayer.push(arguments);}
        gtag('js', new Date());
        gtag('config', '{{.Site.Analytics.GoogleAnalyticsID}}');
    </script>
    {{end}}
    
    {{if .Site.Analytics.CustomHeadScript}}
    {{.Site.Analytics.CustomHeadScript | safeJS}}
    {{end}}
{{end}}
```

## SEO and Performance

### Complete SEO Implementation

```html
<head>
    <!-- Basic Meta -->
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Meta.Title}}</title>
    <meta name="description" content="{{.Meta.Description}}">
    
    <!-- SEO Meta -->
    {{if .Meta.Keywords}}<meta name="keywords" content="{{join .Meta.Keywords ", "}}">{{end}}
    {{if .Meta.Author}}<meta name="author" content="{{.Meta.Author}}">{{end}}
    <link rel="canonical" href="{{.Meta.CanonicalURL}}">
    <meta name="robots" content="{{.Meta.RobotsDirective}}">
    
    <!-- Syndicated Content Handling -->
    {{if .Meta.IsSyndicated}}
        {{if .Content.OriginalSourceURL}}
        <link rel="canonical" href="{{.Content.OriginalSourceURL}}">
        <meta name="robots" content="noindex,follow">
        {{end}}
    {{end}}
    
    <!-- Open Graph -->
    <meta property="og:type" content="{{if eq .Content.Type "blog"}}article{{else}}website{{end}}">
    <meta property="og:url" content="{{.Meta.CanonicalURL}}">
    <meta property="og:title" content="{{.Content.Title}}">
    <meta property="og:description" content="{{.Meta.Description}}">
    <meta property="og:site_name" content="{{.Site.Title}}">
    
    {{if .Content.FeaturedImage}}
    <meta property="og:image" content="{{.Content.FeaturedImage.URL}}">
    <meta property="og:image:alt" content="{{.Content.FeaturedImage.AltText}}">
    {{if .Content.FeaturedImage.Width}}<meta property="og:image:width" content="{{.Content.FeaturedImage.Width}}">{{end}}
    {{if .Content.FeaturedImage.Height}}<meta property="og:image:height" content="{{.Content.FeaturedImage.Height}}">{{end}}
    {{else if .Site.DefaultOGImage}}
    <meta property="og:image" content="{{.Site.DefaultOGImage.URL}}">
    <meta property="og:image:alt" content="{{.Site.DefaultOGImage.AltText}}">
    {{end}}
    
    <!-- Article-specific Open Graph -->
    {{if eq .Content.Type "blog"}}
    <meta property="article:published_time" content="{{.Meta.PublishedTime}}">
    <meta property="article:modified_time" content="{{.Meta.ModifiedTime}}">
    {{if .Meta.Author}}<meta property="article:author" content="{{.Meta.Author}}">{{end}}
    {{range .Content.Categories}}<meta property="article:section" content="{{.Name}}">{{end}}
    {{range .Content.Tags}}<meta property="article:tag" content="{{.Name}}">{{end}}
    {{end}}
    
    <!-- Twitter Card -->
    <meta name="twitter:card" content="{{if or .Content.FeaturedImage .Site.DefaultOGImage}}summary_large_image{{else}}summary{{end}}">
    <meta name="twitter:url" content="{{.Meta.CanonicalURL}}">
    <meta name="twitter:title" content="{{.Content.Title}}">
    <meta name="twitter:description" content="{{.Meta.Description}}">
    {{if .Content.FeaturedImage}}
    <meta name="twitter:image" content="{{.Content.FeaturedImage.URL}}">
    <meta name="twitter:image:alt" content="{{.Content.FeaturedImage.AltText}}">
    {{else if .Site.DefaultOGImage}}
    <meta name="twitter:image" content="{{.Site.DefaultOGImage.URL}}">
    <meta name="twitter:image:alt" content="{{.Site.DefaultOGImage.AltText}}">
    {{end}}
    
    <!-- JSON-LD Structured Data -->
    {{range .StructuredData}}
    <script type="application/ld+json">
    {{. | safeJS}}
    </script>
    {{end}}
</head>
```

### Performance Optimization

```html
<!-- Preload critical resources -->
<link rel="preload" href="/css/critical.css" as="style">
<link rel="preload" href="/fonts/main.woff2" as="font" type="font/woff2" crossorigin>

<!-- DNS prefetch for external resources -->
<link rel="dns-prefetch" href="//fonts.googleapis.com">
<link rel="dns-prefetch" href="//www.google-analytics.com">

<!-- Responsive images -->
{{if .Content.FeaturedImage}}
<img src="{{.Content.FeaturedImage.URL}}" 
     alt="{{.Content.FeaturedImage.AltText}}"
     width="{{.Content.FeaturedImage.Width}}"
     height="{{.Content.FeaturedImage.Height}}"
     loading="lazy"
     decoding="async">
{{end}}
```

## Template Analysis and Debugging

### Template Analyzer

Quyil automatically analyzes your templates to understand their structure:

```bash
# View template analysis via API
curl http://localhost:8080/api/templates/analysis
```

### Template Categories

The analyzer categorizes templates:

- **Base Templates**: Have full HTML structure (`<!DOCTYPE html>`, `<head>`, `<body>`)
- **Content Templates**: Define content blocks (`{{define "content"}}`)
- **Partials**: Reusable components

### Template Dependencies

The analyzer tracks template relationships:

```json
{
  "dependencies": {
    "page.html": "base.html",
    "blog.html": "base.html",
    "blog-list.html": "base.html"
  }
}
```

### Debugging Templates

#### Enable Template Debugging

Templates log warnings for common issues:

```
Warning: Failed to load templates: template "missing.html" not found
Warning: Failed to get author for content cnt_123: user not found
Warning: Failed to build navigation: content service unavailable
```

#### Template Resolution Debug

The system logs template resolution steps:

```
INFO: Resolving template "blog" with fallbacks ["blog-single", "single", "page"]
INFO: Using template "blog.html" for content type "blog"
```

## Best Practices

### 1. Template Organization

```
templates/
├── layouts/
│   ├── base.html          # Main layout
│   ├── minimal.html       # Minimal layout for special pages
│   └── error.html         # Error page layout
├── pages/
│   ├── home.html          # Homepage
│   ├── blog.html          # Blog posts
│   ├── blog-list.html     # Blog listing
│   ├── page.html          # Static pages
│   └── contact.html       # Contact page
├── partials/
│   ├── head.html          # <head> section
│   ├── header.html        # Site header
│   ├── nav.html           # Navigation
│   ├── footer.html        # Site footer
│   └── analytics.html     # Analytics scripts
└── components/
    ├── blog-card.html     # Blog post card
    ├── category-list.html # Category listing
    └── tag-cloud.html     # Tag cloud
```

### 2. Semantic HTML

```html
<!-- Use semantic HTML5 elements -->
<article>
    <header>
        <h1>{{.Content.Title}}</h1>
        <div class="meta">
            <address>By <a rel="author" href="/author/{{.Content.AuthorID}}">{{.Meta.Author}}</a></address>
            <time datetime="{{.Content.CreatedAt.Format "2006-01-02"}}">{{.Content.CreatedAt | formatDate}}</time>
        </div>
    </header>
    
    <div class="content">
        {{.Content.HTML | safeHTML}}
    </div>
    
    <footer>
        <nav class="tags">
            {{range .Content.Tags}}
            <a href="/tag/{{.Slug}}" rel="tag">#{{.Name}}</a>
            {{end}}
        </nav>
    </footer>
</article>
```

### 3. Responsive Design

```html
<head>
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    
    <!-- Responsive images -->
    {{if .Content.FeaturedImage}}
    <img src="{{.Content.FeaturedImage.URL}}" 
         alt="{{.Content.FeaturedImage.AltText}}"
         style="max-width: 100%; height: auto;">
    {{end}}
</head>
```

### 4. Accessibility

```html
<!-- Proper heading hierarchy -->
<h1>{{.Content.Title}}</h1>
<h2>Section Title</h2>

<!-- Alt text for images -->
{{if .Content.FeaturedImage}}
<img src="{{.Content.FeaturedImage.URL}}" 
     alt="{{.Content.FeaturedImage.AltText}}">
{{end}}

<!-- ARIA labels -->
<nav aria-label="Main navigation">
    {{range .Navigation}}
    <a href="{{.URL}}"{{if .IsActive}} aria-current="page"{{end}}>{{.Title}}</a>
    {{end}}
</nav>

<!-- Skip links -->
<a href="#main-content" class="skip-link">Skip to main content</a>
<main id="main-content">
    {{block "content" .}}{{end}}
</main>
```

### 5. Error Handling

```html
<!-- Safe content rendering -->
{{if .Content}}
    {{.Content.HTML | safeHTML}}
{{else}}
    <p>Content not available.</p>
{{end}}

<!-- Safe navigation -->
{{if .Navigation}}
<nav>
    {{range .Navigation}}
    <a href="{{.URL}}">{{.Title}}</a>
    {{end}}
</nav>
{{end}}

<!-- Safe author information -->
{{if .Meta.Author}}
<span>By {{.Meta.Author}}</span>
{{else}}
<span>By Anonymous</span>
{{end}}
```

### 6. Performance

```html
<!-- Lazy loading images -->
<img src="{{.Content.FeaturedImage.URL}}" 
     loading="lazy" 
     decoding="async">

<!-- Critical CSS inline -->
<style>
/* Critical above-the-fold styles */
</style>

<!-- Non-critical CSS deferred -->
<link rel="preload" href="/css/main.css" as="style" onload="this.onload=null;this.rel='stylesheet'">
<noscript><link rel="stylesheet" href="/css/main.css"></noscript>
```

## Examples

### Complete Blog Template

```html
{{define "content"}}
<article itemscope itemtype="https://schema.org/BlogPosting">
    <header>
        <h1 itemprop="headline">{{.Content.Title}}</h1>
        
        <div class="article-meta">
            <address class="author" rel="author">
                By <span itemprop="author" itemscope itemtype="https://schema.org/Person">
                    <span itemprop="name">{{.Meta.Author}}</span>
                </span>
            </address>
            
            <time datetime="{{.Content.CreatedAt.Format "2006-01-02T15:04:05Z07:00"}}" 
                  itemprop="datePublished">
                {{.Content.CreatedAt | formatDate}}
            </time>
            
            {{if .Content.UpdatedAt.After .Content.CreatedAt}}
            <time datetime="{{.Content.UpdatedAt.Format "2006-01-02T15:04:05Z07:00"}}" 
                  itemprop="dateModified">
                Updated: {{.Content.UpdatedAt | formatDate}}
            </time>
            {{end}}
            
            <span class="reading-time">{{.BlogPosts.ReadingTime}} min read</span>
        </div>
    </header>
    
    {{if .Content.FeaturedImage}}
    <figure>
        <img src="{{.Content.FeaturedImage.URL}}" 
             alt="{{.Content.FeaturedImage.AltText}}"
             itemprop="image"
             width="{{.Content.FeaturedImage.Width}}"
             height="{{.Content.FeaturedImage.Height}}">
        {{if .Content.FeaturedImage.Caption}}
        <figcaption>{{.Content.FeaturedImage.Caption}}</figcaption>
        {{end}}
    </figure>
    {{end}}
    
    <div class="article-content" itemprop="articleBody">
        {{.Content.HTML | safeHTML}}
    </div>
    
    <footer class="article-footer">
        {{if .Content.Categories}}
        <div class="categories">
            <h3>Categories:</h3>
            {{range .Content.Categories}}
            <a href="/category/{{.Slug}}" 
               class="category-link"
               itemprop="articleSection">{{.Name}}</a>
            {{end}}
        </div>
        {{end}}
        
        {{if .Content.Tags}}
        <div class="tags">
            <h3>Tags:</h3>
            {{range .Content.Tags}}
            <a href="/tag/{{.Slug}}" 
               class="tag-link"
               rel="tag"
               itemprop="keywords">#{{.Name}}</a>
            {{end}}
        </div>
        {{end}}
        
        <div class="share-buttons">
            <h3>Share this article:</h3>
            <a href="https://twitter.com/intent/tweet?url={{.Meta.CanonicalURL}}&text={{.Content.Title}}" 
               target="_blank" rel="noopener">
                Share on Twitter
            </a>
            <a href="https://www.facebook.com/sharer/sharer.php?u={{.Meta.CanonicalURL}}" 
               target="_blank" rel="noopener">
                Share on Facebook
            </a>
        </div>
    </footer>
</article>
{{end}}

{{template "base.html" .}}
```

### Homepage Template

```html
{{define "content"}}
<div class="homepage">
    <section class="hero">
        <h1>{{.Site.Title}}</h1>
        <p class="lead">{{.Site.Description}}</p>
        
        {{if .Content.FeaturedImage}}
        <img src="{{.Content.FeaturedImage.URL}}" 
             alt="{{.Content.FeaturedImage.AltText}}"
             class="hero-image">
        {{end}}
    </section>
    
    {{if .Content.HTML}}
    <section class="homepage-content">
        {{.Content.HTML | safeHTML}}
    </section>
    {{end}}
    
    {{if .BlogPosts}}
    <section class="recent-posts">
        <h2>Recent Blog Posts</h2>
        <div class="post-grid">
            {{range .BlogPosts}}
            <article class="post-card">
                {{if .FeaturedImage}}
                <img src="{{.FeaturedImage.URL}}" 
                     alt="{{.FeaturedImage.AltText}}"
                     class="post-image">
                {{end}}
                
                <div class="post-content">
                    <h3>
                        <a href="{{if .RoutePath}}{{.RoutePath}}{{else}}/blog/{{.Slug}}{{end}}">
                            {{.Title}}
                        </a>
                    </h3>
                    
                    <p class="post-excerpt">{{.Snippet}}</p>
                    
                    <div class="post-meta">
                        <span>{{.AuthorName}}</span>
                        <time>{{.CreatedAt | formatDate}}</time>
                        <span>{{.ReadingTime}} min read</span>
                    </div>
                </div>
            </article>
            {{end}}
        </div>
        
        <a href="/blog" class="view-all-posts">View All Posts →</a>
    </section>
    {{end}}
</div>
{{end}}

{{template "base.html" .}}
```

## Migration Guide

### From Default Templates

If you're customizing the default templates:

1. **Copy default templates** to your custom directory:
```bash
cp -r templates/default templates/mytheme
```

2. **Update template mappings** in your database:
```sql
UPDATE site_settings 
SET template_mappings = '{"home": "home.html", "blog": "blog.html", "page": "page.html", "contact": "contact.html", "blog_single": "blog.html"}'::jsonb
WHERE key = 'template_mappings';
```

3. **Restart with new template directory**:
```bash
quyil serve --template ./templates/mytheme
```

### Template Compatibility

The template system is backward compatible, but you may want to update templates to use new features:

#### Update SEO Data Access

**Old way:**
```html
<title>{{.Content.Title}} | {{.Site.Title}}</title>
<meta name="author" content="Author">
```

**New way:**
```html
<title>{{.Meta.Title}}</title>
<meta name="author" content="{{.Meta.Author}}">
```

#### Update Navigation

**Old way:**
```html
<!-- Manual navigation -->
<nav>
    <a href="/">Home</a>
    <a href="/blog">Blog</a>
    <a href="/about">About</a>
</nav>
```

**New way:**
```html
<!-- Automatic navigation -->
{{if .Navigation}}
<nav>
    {{range .Navigation}}
    <a href="{{.URL}}"{{if .IsActive}} class="active"{{end}}>{{.Title}}</a>
    {{end}}
</nav>
{{end}}
```

#### Update Structured Data

**Old way:**
```html
<!-- Manual JSON-LD -->
<script type="application/ld+json">
{
  "@context": "https://schema.org",
  "@type": "BlogPosting",
  "headline": "{{.Content.Title}}"
}
</script>
```

**New way:**
```html
<!-- Automatic structured data -->
{{range .StructuredData}}
<script type="application/ld+json">
{{. | safeJS}}
</script>
{{end}}
```

---

This guide covers the complete template development process for Quyil CMS. The template system is designed to be powerful yet flexible, allowing you to create beautiful, SEO-optimized websites while maintaining clean, maintainable code.

For more advanced topics or specific questions, refer to the [API documentation](api.md) or check the [GitHub repository](https://github.com/rptony/quyil) for the latest updates.