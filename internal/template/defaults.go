package template

import (
	"fmt"
	"os"
	"path/filepath"
)

// DefaultTemplates contains the default templates that are created on first run
var DefaultTemplates = map[string]string{
	"base.html": `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Meta.Title}}</title>
    <meta name="description" content="{{.Meta.Description}}">
    {{if .Meta.Keywords}}<meta name="keywords" content="{{range $i, $kw := .Meta.Keywords}}{{if $i}}, {{end}}{{$kw}}{{end}}">{{end}}
    {{if .Meta.Author}}<meta name="author" content="{{.Meta.Author}}">{{end}}
    {{if .Meta.CanonicalURL}}<link rel="canonical" href="{{.Meta.CanonicalURL}}">{{end}}
    {{if .Meta.RobotsDirective}}<meta name="robots" content="{{.Meta.RobotsDirective}}">{{end}}
    
    <!-- Open Graph / Social Media -->
    <meta property="og:title" content="{{.Meta.Title}}">
    <meta property="og:description" content="{{.Meta.Description}}">
    <meta property="og:type" content="website">
    {{if .Meta.OGImage}}<meta property="og:image" content="{{.Meta.OGImage}}">{{end}}
    
    <!-- Basic styling -->
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
            line-height: 1.6;
            color: #333;
            background-color: #fff;
        }
        .container {
            max-width: 1200px;
            margin: 0 auto;
            padding: 0 20px;
        }
        header {
            background-color: #f8f9fa;
            border-bottom: 1px solid #e9ecef;
            padding: 1rem 0;
            margin-bottom: 2rem;
        }
        header h1 {
            font-size: 1.5rem;
            font-weight: 600;
        }
        nav {
            margin-top: 1rem;
        }
        nav a {
            color: #007bff;
            text-decoration: none;
            margin-right: 1rem;
        }
        nav a:hover {
            text-decoration: underline;
        }
        main {
            min-height: calc(100vh - 200px);
            padding: 2rem 0;
        }
        footer {
            background-color: #f8f9fa;
            border-top: 1px solid #e9ecef;
            padding: 2rem 0;
            margin-top: 4rem;
            text-align: center;
            color: #6c757d;
        }
        .content {
            max-width: 800px;
            margin: 0 auto;
        }
        h1, h2, h3, h4, h5, h6 {
            margin-bottom: 1rem;
            font-weight: 600;
        }
        p {
            margin-bottom: 1rem;
        }
        .blog-meta {
            color: #6c757d;
            font-size: 0.875rem;
            margin-bottom: 2rem;
        }
    </style>
</head>
<body>
    <header>
        <div class="container">
            <h1>{{.Site.Title}}</h1>
            <p>{{.Site.Description}}</p>
            {{if .Navigation}}
            <nav>
                {{range .Navigation}}
                <a href="{{.URL}}"{{if .IsActive}} class="active"{{end}}>{{.Title}}</a>
                {{end}}
            </nav>
            {{end}}
        </div>
    </header>

    <main>
        <div class="container">
            {{block "content" .}}{{end}}
        </div>
    </main>

    <footer>
        <div class="container">
            <p>&copy; {{.Site.Title}}. Powered by <a href="https://quyil.com">Quyil CMS</a></p>
        </div>
    </footer>
</body>
</html>`,

	"page.html": `{{define "content"}}
<div class="content">
    <h1>{{.Content.Title}}</h1>
    {{.Content.HTML | safeHTML}}
</div>
{{end}}

{{template "base.html" .}}`,

	"blog.html": `{{define "content"}}
<article class="content">
    <h1>{{.Content.Title}}</h1>
    <div class="blog-meta">
        By {{.Meta.Author}} on {{.Content.CreatedAt | formatDate}}
        {{if .Content.UpdatedAt.After .Content.CreatedAt}}
        (Updated: {{.Content.UpdatedAt | formatDate}})
        {{end}}
    </div>
    
    {{if .Content.FeaturedImage}}
    <img src="{{.Content.FeaturedImage.URL}}" alt="{{.Content.FeaturedImage.AltText}}" style="max-width: 100%; height: auto; margin-bottom: 2rem;">
    {{end}}
    
    {{.Content.HTML | safeHTML}}
</article>
{{end}}

{{template "base.html" .}}`,

	"blog-list.html": `{{define "content"}}
<div class="content">
    <h1>Blog</h1>
    
    {{range .BlogPosts}}
    <article style="margin-bottom: 3rem; padding-bottom: 2rem; border-bottom: 1px solid #e9ecef;">
        <h2><a href="{{if .RoutePath}}{{.RoutePath}}{{else}}/blog/{{.Slug}}{{end}}" style="color: inherit; text-decoration: none;">{{.Title}}</a></h2>
        <div class="blog-meta">
            By {{.AuthorName}} on {{.CreatedAt | formatDate}}
        </div>
        <p>{{.Snippet}}</p>
        <a href="{{if .RoutePath}}{{.RoutePath}}{{else}}/blog/{{.Slug}}{{end}}">Read more →</a>
    </article>
    {{else}}
    <p>No blog posts yet.</p>
    {{end}}
</div>
{{end}}

{{template "base.html" .}}`,
}

// CreateDefaultTemplates creates default template files in the templates/default directory only
func CreateDefaultTemplates(templateDir string) error {
	// Create templates/default directory
	defaultDir := filepath.Join(templateDir, "default")
	if err := os.MkdirAll(defaultDir, 0755); err != nil {
		return fmt.Errorf("failed to create default template directory: %w", err)
	}

	// Write each default template to the default directory only
	for filename, content := range DefaultTemplates {
		filePath := filepath.Join(defaultDir, filename)
		// Only create if file doesn't exist
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
				return fmt.Errorf("failed to write default template %s: %w", filename, err)
			}
		}
	}

	return nil
}

// CreateDefaultTemplatesInDirectory creates default templates directly in the specified directory
func CreateDefaultTemplatesInDirectory(templateDir string) error {
	// Ensure the directory exists
	if err := os.MkdirAll(templateDir, 0755); err != nil {
		return fmt.Errorf("failed to create template directory: %w", err)
	}

	// Write each default template directly to the specified directory
	for filename, content := range DefaultTemplates {
		filePath := filepath.Join(templateDir, filename)
		// Only create if file doesn't exist
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
				return fmt.Errorf("failed to write default template %s: %w", filename, err)
			}
		}
	}

	return nil
}