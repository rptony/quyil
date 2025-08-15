# SEO Template Variables & Functions for Quyil

This guide documents all SEO-related variables and helper functions available to template developers in Quyil CMS.

## Template Data Structure

All templates receive a `PageData` object with the following structure:

```go
type PageData struct {
    Site           SiteData         // Site-wide information
    Content        *Content         // Current page/post content
    Meta           MetaData         // SEO metadata
    Navigation     []NavigationItem // Site navigation
    BlogPosts      []BlogPostData   // Blog posts (for listing pages)
    StructuredData []string         // JSON-LD structured data
    Breadcrumbs    []BreadcrumbItem // Breadcrumb navigation
    SEOHelpers     SEOHelpers       // SEO utility data
}
```

## Content SEO Fields

### Direct Content Access
```html
<!-- Core content data -->
{{.Content.Title}}              <!-- Page/post title -->
{{.Content.Slug}}               <!-- URL slug -->
{{.Content.Type}}               <!-- "blog" or "page" -->
{{.Content.Published}}          <!-- Boolean: is published -->
{{.Content.RoutePath}}          <!-- Custom route path (if set) -->

<!-- SEO-specific content fields -->
{{.Content.CanonicalURL}}       <!-- Custom canonical URL -->
{{.Content.MetaRobots}}         <!-- Robots directive: "index,follow", "noindex,follow", etc -->
{{.Content.IsSyndicated}}       <!-- Boolean: true if syndicated content -->
{{.Content.OriginalSourceURL}}  <!-- URL of original source for syndicated content -->

<!-- Timestamps -->
{{.Content.CreatedAt}}          <!-- Publication date -->
{{.Content.UpdatedAt}}          <!-- Last modified date -->

<!-- Taxonomies -->
{{.Content.Categories}}         <!-- Array of categories -->
{{.Content.Tags}}               <!-- Array of tags -->
{{.Content.FeaturedImage}}      <!-- Featured image data -->
```

## Enhanced Meta Data

The `Meta` object provides processed SEO metadata:

```html
<!-- Enhanced meta data -->
{{.Meta.Title}}                 <!-- SEO title (Content.Title + Site.Title) -->
{{.Meta.Description}}           <!-- SEO description (extracted from content) -->
{{.Meta.Keywords}}              <!-- Array of keywords from categories/tags -->
{{.Meta.Author}}                <!-- Real author display name from user profile -->
{{.Meta.CanonicalURL}}          <!-- Processed canonical URL -->
{{.Meta.RobotsDirective}}       <!-- Robots meta directive -->
{{.Meta.IsSyndicated}}          <!-- Boolean: is syndicated content -->
{{.Meta.PublishedTime}}         <!-- ISO 8601 published time -->
{{.Meta.ModifiedTime}}          <!-- ISO 8601 modified time -->
```

## SEO Helper Data

The `SEOHelpers` object provides additional SEO utilities:

```html
<!-- SEO helper data -->
{{.SEOHelpers.SiteName}}        <!-- Site name -->
{{.SEOHelpers.SiteDescription}} <!-- Site description -->
{{.SEOHelpers.SocialProfiles}}  <!-- Array of author's social media URLs -->
{{.SEOHelpers.LogoURL}}         <!-- Site logo URL -->
{{.SEOHelpers.AuthorName}}      <!-- Real author display name -->
{{.SEOHelpers.AuthorEmail}}     <!-- Real author email -->
{{.SEOHelpers.PublisherName}}   <!-- Publisher name -->
{{.SEOHelpers.PublisherLogo}}   <!-- Publisher logo URL -->
```

## Breadcrumb Navigation

```html
<!-- Breadcrumb navigation -->
{{range .Breadcrumbs}}
  {{if not .Current}}
    <a href="{{.URL}}">{{.Name}}</a>
  {{else}}
    <span>{{.Name}}</span>
  {{end}}
{{end}}
```

## SEO Template Functions

### Built-in SEO Functions

```html
<!-- SEO title generation -->
{{seoTitle .Content.Title .Site.Title}}

<!-- SEO description with length limit -->
{{seoDescription .Content.Markdown 160}}

<!-- Build canonical URL -->
{{buildCanonicalURL .Site.BaseURL .Content.RoutePath .Content.Slug}}

<!-- Join categories and tags as keywords -->
{{joinKeywords .Content.Categories .Content.Tags}}

<!-- Standard date formatting -->
{{formatDate .Content.CreatedAt}}        <!-- "January 2, 2006" -->
{{formatDateTime .Content.CreatedAt}}    <!-- "January 2, 2006 at 3:04 PM" -->

<!-- Safe content rendering -->
{{.Content.HTML | safeHTML}}            <!-- Render HTML content safely -->
{{.StructuredData | safeJS}}            <!-- Render JSON-LD safely -->
```

## Complete SEO Template Example

Here's a complete `<head>` section using all available SEO variables:

```html
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    
    <!-- Basic meta tags -->
    <title>{{.Meta.Title}}</title>
    <meta name="description" content="{{.Meta.Description}}">
    {{if .Meta.Keywords}}<meta name="keywords" content="{{join .Meta.Keywords ", "}}">{{end}}
    {{if .Meta.Author}}<meta name="author" content="{{.Meta.Author}}">{{end}}
    
    <!-- Canonical URL -->
    <link rel="canonical" href="{{.Meta.CanonicalURL}}">
    
    <!-- Robots directive -->
    <meta name="robots" content="{{.Meta.RobotsDirective}}">
    
    <!-- Syndication info (if applicable) -->
    {{if .Meta.IsSyndicated}}
    {{if .Content.OriginalSourceURL}}<link rel="canonical" href="{{.Content.OriginalSourceURL}}">{{end}}
    <meta name="robots" content="noindex,follow">
    {{end}}
    
    <!-- RSS Feed Discovery -->
    <link rel="alternate" type="application/rss+xml" title="{{.Site.Title}} - All Posts" href="{{.Site.BaseURL}}/feed.xml">
    {{if eq .Content.Type "blog"}}
    <link rel="alternate" type="application/rss+xml" title="{{.Site.Title}} - Blog Posts" href="{{.Site.BaseURL}}/blog/feed.xml">
    {{end}}
    
    <!-- Open Graph / Facebook -->
    <meta property="og:type" content="{{if eq .Content.Type "blog"}}article{{else}}website{{end}}">
    <meta property="og:url" content="{{.Meta.CanonicalURL}}">
    <meta property="og:title" content="{{.Content.Title}}">
    <meta property="og:description" content="{{.Meta.Description}}">
    <meta property="og:site_name" content="{{.Site.Title}}">
    {{if .Content.FeaturedImage}}
    <meta property="og:image" content="{{.Content.FeaturedImage.URL}}">
    <meta property="og:image:alt" content="{{if .Content.FeaturedImage.AltText}}{{.Content.FeaturedImage.AltText}}{{else}}{{.Content.Title}}{{end}}">
    {{if .Content.FeaturedImage.Width}}<meta property="og:image:width" content="{{.Content.FeaturedImage.Width}}">{{end}}
    {{if .Content.FeaturedImage.Height}}<meta property="og:image:height" content="{{.Content.FeaturedImage.Height}}">{{end}}
    {{else if .Site.DefaultOGImage}}
    <meta property="og:image" content="{{.Site.DefaultOGImage.URL}}">
    <meta property="og:image:alt" content="{{if .Site.DefaultOGImage.AltText}}{{.Site.DefaultOGImage.AltText}}{{else}}{{.Site.Title}}{{end}}">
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
    <meta name="twitter:image:alt" content="{{if .Content.FeaturedImage.AltText}}{{.Content.FeaturedImage.AltText}}{{else}}{{.Content.Title}}{{end}}">
    {{else if .Site.DefaultOGImage}}
    <meta name="twitter:image" content="{{.Site.DefaultOGImage.URL}}">
    <meta name="twitter:image:alt" content="{{if .Site.DefaultOGImage.AltText}}{{.Site.DefaultOGImage.AltText}}{{else}}{{.Site.Title}}{{end}}">
    {{end}}
    
    <!-- JSON-LD Structured Data -->
    {{range .StructuredData}}
    <script type="application/ld+json">
    {{. | safeJS}}
    </script>
    {{end}}
</head>
```

## Breadcrumb Example

```html
<nav aria-label="Breadcrumb" class="breadcrumb">
    <ol>
        {{range $index, $crumb := .Breadcrumbs}}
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
```

## Site-wide Data

```html
<!-- Site information -->
{{.Site.Title}}                 <!-- Site title -->
{{.Site.Description}}           <!-- Site description -->
{{.Site.BaseURL}}               <!-- Site base URL -->
{{.Site.DefaultOGImage}}        <!-- Default Open Graph image -->
```

## Author Profile System

Quyil includes a comprehensive author profile system that automatically populates SEO metadata:

### Database Schema
The users table includes these author profile fields:
- `first_name` - Author's first name
- `last_name` - Author's last name  
- `display_name` - Preferred display name (overrides first/last name)
- `bio` - Author biography
- `website_url` - Personal website
- `avatar_url` - Profile picture URL
- `twitter_username` - Twitter handle (without @)
- `linkedin_url` - LinkedIn profile URL
- `github_username` - GitHub username

### Automatic SEO Integration
The template system automatically:
1. **Resolves author names** with intelligent fallback:
   - Uses `display_name` if set
   - Falls back to `first_name + last_name`
   - Falls back to email username
   
2. **Populates meta tags** with real author data:
   ```html
   <meta name="author" content="{{.Meta.Author}}">
   ```

3. **Generates social profiles** for structured data:
   ```html
   <!-- Author's social profiles automatically included in JSON-LD -->
   {{range .SEOHelpers.SocialProfiles}}
   <!-- {{.}} -->
   {{end}}
   ```

4. **Enhances article schema** with complete author information:
   - Author name and email in JSON-LD
   - Social media profiles for author entity
   - Professional information for credibility

### Migration Required
To enable full author support, run the migration:
```bash
./quyil --migrate
```

This adds the new user profile fields to existing installations.

## Advanced Template Patterns

### Conditional SEO Meta Tags
```html
<!-- Only show meta description if content exists -->
{{if .Meta.Description}}
<meta name="description" content="{{.Meta.Description}}">
{{end}}

<!-- Different titles for different content types -->
{{if eq .Content.Type "blog"}}
<title>{{.Content.Title}} - {{.Site.Title}} Blog</title>
{{else}}
<title>{{seoTitle .Content.Title .Site.Title}}</title>
{{end}}
```

### Category/Tag SEO
```html
<!-- Category meta information -->
{{if .Content.Categories}}
<meta name="category" content="{{(index .Content.Categories 0).Name}}">
{{range .Content.Categories}}
<meta property="article:section" content="{{.Name}}">
{{end}}
{{end}}

<!-- Keywords from tags and categories -->
{{if or .Content.Tags .Content.Categories}}
<meta name="keywords" content="{{joinKeywords .Content.Categories .Content.Tags}}">
{{end}}
```

### Syndication Handling
```html
<!-- Handle syndicated content -->
{{if .Content.IsSyndicated}}
    {{if .Content.OriginalSourceURL}}
    <link rel="canonical" href="{{.Content.OriginalSourceURL}}">
    <meta name="robots" content="noindex,follow">
    <meta property="og:url" content="{{.Content.OriginalSourceURL}}">
    {{end}}
{{else}}
    <link rel="canonical" href="{{.Meta.CanonicalURL}}">
    <meta name="robots" content="{{.Meta.RobotsDirective}}">
{{end}}
```

This comprehensive guide provides template developers with all the tools they need to create SEO-optimized templates for Quyil CMS.