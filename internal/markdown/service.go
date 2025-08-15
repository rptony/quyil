package markdown

import (
	"bytes"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

type Service struct {
	md goldmark.Markdown
}

// NewService creates a new markdown service with sensible defaults
func NewService() *Service {
	// Configure goldmark with common extensions
	md := goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,         // GitHub Flavored Markdown (tables, strikethrough, etc.)
			extension.Footnote,    // Footnote support
			extension.Typographer, // Smart quotes, dashes, etc.
		),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(), // Auto-generate heading IDs for anchors
		),
		goldmark.WithRendererOptions(
			html.WithUnsafe(), // Allow raw HTML in markdown (be careful with user content!)
		),
	)

	return &Service{
		md: md,
	}
}

// ToHTML converts markdown content to HTML
func (s *Service) ToHTML(markdown string) (string, error) {
	var buf bytes.Buffer

	if err := s.md.Convert([]byte(markdown), &buf); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// ToHTMLSafe converts markdown to HTML with sanitization
// This is a placeholder for when we add HTML sanitization
func (s *Service) ToHTMLSafe(markdown string) (string, error) {
	// TODO: Add HTML sanitization to prevent XSS attacks
	// For now, just use regular conversion
	return s.ToHTML(markdown)
}
