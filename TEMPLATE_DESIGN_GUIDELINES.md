# Template Design Guidelines for Quyil CMS

## Overview

Quyil uses Go's template system which has specific requirements for how templates are structured and named. These guidelines ensure templates work correctly and don't conflict with each other.

## Critical Template Block Naming Rule

**⚠️ IMPORTANT: Each template type must use unique block names**

### The Problem
Go templates parse all files into a single template set. When multiple templates define the same block name (e.g., `{{ define "main" }}`), only the **last one parsed** is kept. This causes templates to render incorrectly.

### Example of the Issue
```html
<!-- blog.html -->
{{ template "base" . }}
{{ define "main" }}
  <!-- Blog listing content -->
{{ end }}

<!-- page.html -->  
{{ template "base" . }}
{{ define "main" }}  <!-- ❌ Overwrites blog.html's "main" block -->
  <!-- Page content -->
{{ end }}
```

**Result**: Both `blog.html` and `page.html` will render using the page template's content.

## Required Template Structure

### Option 1: Unique Block Names (Recommended)
Each template type should use unique block names:

```html
<!-- blog.html -->
{{ template "base" . }}
{{ define "blog-main" }}
  <div class="blog-listing">
    {{ if .BlogPosts }}
      {{ range .BlogPosts }}
        <!-- Blog post item -->
      {{ end }}
    {{ end }}
  </div>
{{ end }}

<!-- page.html -->
{{ template "base" . }}
{{ define "page-main" }}
  <article>
    {{ .Content.HTML | safeHTML }}
  </article>
{{ end }}

<!-- base.html -->
<html>
<body>
  <main>
    {{ block "blog-main" . }}{{ end }}
    {{ block "page-main" . }}{{ end }}
    {{ block "home-main" . }}{{ end }}
    {{ block "contact-main" . }}{{ end }}
  </main>
</body>
</html>
```

### Option 2: Conditional Base Template
Use a single main block with conditional content:

```html
<!-- base.html -->
<html>
<body>
  <main>
    {{ block "main" . }}
      {{ if eq .Content.Type "blog" }}
        {{ template "blog-content" . }}
      {{ else if eq .Content.TemplateName "blog" }}
        {{ template "blog-listing-content" . }}
      {{ else }}
        {{ template "page-content" . }}
      {{ end }}
    {{ end }}
  </main>
</body>
</html>

<!-- blog.html -->
{{ define "blog-listing-content" }}
  <!-- Blog listing content -->
{{ end }}

<!-- page.html -->
{{ define "page-content" }}
  <!-- Page content -->
{{ end }}
```

## Template Naming Conventions

### File Names
- `home.html` - Homepage template
- `blog.html` - Blog listing page  
- `page.html` - Static pages
- `contact.html` - Contact page
- `blog-single.html` - Individual blog posts

### Block Names (if using Option 1)
- `home-main` - Homepage content
- `blog-main` - Blog listing content
- `page-main` - Static page content
- `contact-main` - Contact page content
- `blog-single-main` - Blog post content

## Required Data Structures

### Blog Listing Template Data
```go
type PageData struct {
    Site          SiteData
    Content       *content.Content  // The listing page content
    BlogPosts     []BlogPostData    // Array of blog posts
    HasPagination bool
    Navigation    []NavigationItem
    // ... other fields
}

type BlogPostData struct {
    *content.Content                // Embedded content (Title, Slug, etc.)
    Snippet      string             // Excerpt for listing
    AuthorName   string             // Display name
    ReadingTime  int                // Estimated minutes
}
```

### Blog Listing Template Example
```html
{{ if .BlogPosts }}
<div class="blog-posts">
    {{ range .BlogPosts }}
    <article>
        <h2><a href="{{ .RoutePath }}">{{ .Title }}</a></h2>
        <p>{{ .Snippet }}</p>
        <div class="meta">
            <span>{{ .AuthorName }}</span>
            <time>{{ .CreatedAt | formatDate }}</time>
            <span>{{ .ReadingTime }} min read</span>
        </div>
    </article>
    {{ end }}
</div>
{{ else }}
<p>No posts available.</p>
{{ end }}
```

## Template Mappings

Templates are mapped in the database via `site_settings.template_mappings`:

```json
{
  "home": "home.html",
  "blog": "blog.html", 
  "page": "page.html",
  "contact": "contact.html",
  "blog_single": "blog-single.html"
}
```

## Available Template Functions

### Date/Time Functions
- `formatDate` - Format time as "January 2, 2006"
- `formatDateTime` - Format time as "January 2, 2006 at 3:04 PM"

### Content Functions  
- `safeHTML` - Render HTML content safely
- `safeJS` - Render JavaScript safely

### SEO Functions
- `seoTitle` - Build SEO-optimized title
- `seoDescription` - Truncate description with word boundaries
- `buildCanonicalURL` - Build canonical URLs
- `joinKeywords` - Join categories and tags as keywords

### Utility Functions
- `join` - Join string arrays with separator

## Testing Your Templates

1. **Check block name uniqueness**: Ensure no duplicate `{{ define "name" }}` blocks
2. **Test all template types**: Create content for each template type and verify correct rendering
3. **Verify data access**: Ensure templates can access required data fields
4. **Check fallbacks**: Test template resolution with missing templates

## Common Issues

### Issue: Template renders wrong content
**Cause**: Duplicate block names  
**Solution**: Use unique block names per template type

### Issue: Missing blog posts in listing
**Cause**: Template not accessing `{{ .BlogPosts }}`  
**Solution**: Check template uses correct data structure

### Issue: Template not found
**Cause**: Template mapping or file naming mismatch  
**Solution**: Verify template mappings in database match file names

## Best Practices

1. **Use unique block names** for each template type
2. **Test with real data** - don't just test empty states
3. **Include fallbacks** for missing data (empty states)
4. **Follow naming conventions** for consistency
5. **Document your templates** - include comments explaining data requirements
6. **Validate HTML structure** - ensure semantic markup
7. **Consider responsive design** - templates should work on all devices

## Template Directory Structure

```
templates/
├── layouts/
│   └── base.html          # Base layout with <head>, navigation, footer
├── pages/
│   ├── home.html          # Homepage template  
│   ├── blog.html          # Blog listing template
│   ├── page.html          # Static page template
│   ├── contact.html       # Contact page template
│   └── blog-single.html   # Individual blog post template
├── partials/
│   ├── header.html        # Site header/navigation
│   └── footer.html        # Site footer
└── static/
    ├── css/
    ├── js/
    └── images/
```

Following these guidelines will ensure your templates work correctly with Quyil's template system and provide a consistent user experience.