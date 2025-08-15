package mcp

// GetManifest generates and returns the complete MCP manifest
func (s *Service) GetManifest() MCPManifest {
	baseURL := "http://localhost:8080" // default fallback
	
	// Try to get base URL from settings first
	if s.settings != nil {
		if settingsBaseURL, err := s.settings.GetBaseURL(); err == nil {
			baseURL = settingsBaseURL
		}
	}
	
	// Fall back to config if settings unavailable
	if baseURL == "http://localhost:8080" && s.config.MCP.BaseURL != "" {
		baseURL = s.config.MCP.BaseURL
	}

	min1 := 1
	max100 := 100
	min0 := 0
	max50 := 50

	// Security requirement for all MCP operations
	mcpSecurity := []map[string][]string{
		{"ApiKeyAuth": []string{}},
	}

	return MCPManifest{
		OpenAPI: "3.1.0",
		Info: Info{
			Title:       s.siteData.Title + " API",
			Description: s.siteData.Description + " - Content management and discovery API. Public content available without authentication.",
			Version:     "v1.0.0",
		},
		Servers: []Server{
			{URL: baseURL},
		},
		Paths: map[string]PathItem{
			// Public Content Discovery Tools (no authentication required)
			"/api/public/content": {
				Post: &Operation{
					Description: "Discover and read published content (pages, blogs, by category/tag)",
					OperationID: "DiscoverContent",
					RequestBody: RequestBody{
						Required: true,
						Content: map[string]MediaType{
							"application/json": {
								Schema: Schema{
									Type: "object",
									Properties: map[string]Property{
										"arguments": {
											Type: "object",
											Properties: map[string]Property{
												"action":       {Type: "string", Description: "Action to perform", Enum: []string{"list_blogs", "get_blog", "get_page", "browse_category", "browse_tag"}, Default: "list_blogs"},
												"slug":         {Type: "string", Description: "Content slug (for get_blog, get_page, browse_category, browse_tag)"},
												"limit":        {Type: "integer", Description: "Maximum number of results (for list actions)", Default: 10, Minimum: &min1, Maximum: &max50},
												"offset":       {Type: "integer", Description: "Number of items to skip (for list actions)", Default: 0, Minimum: &min0},
											},
											Required: []string{"action"},
										},
									},
									Required: []string{"arguments"},
								},
							},
						},
					},
					Deprecated: false,
				},
			},

			// Public Search Tool (no authentication required for public content)
			"/api/search": {
				Post: &Operation{
					Description: "Semantic search across published content using vector similarity (powered by RAG/embeddings)",
					OperationID: "SimilaritySearch",
					RequestBody: RequestBody{
						Required: true,
						Content: map[string]MediaType{
							"application/json": {
								Schema: Schema{
									Type: "object",
									Properties: map[string]Property{
										"query":         {Type: "string", Description: "Natural language search query"},
										"type":          {Type: "string", Description: "Content type filter", Enum: []string{"page", "blog", "all"}, Default: "all"},
										"published_only": {Type: "boolean", Description: "Only search published content", Default: true},
										"limit":         {Type: "integer", Description: "Maximum number of results", Default: 10, Minimum: &min1, Maximum: &max100},
										"category_ids": {
											Type:        "array",
											Description: "Filter by category IDs",
											Items:       &Property{Type: "string", Description: "Category ID"},
										},
										"category_slug": {Type: "string", Description: "Filter by category slug"},
										"tag_ids": {
											Type:        "array",
											Description: "Filter by tag IDs", 
											Items:       &Property{Type: "string", Description: "Tag ID"},
										},
										"tag_slug":      {Type: "string", Description: "Filter by tag slug"},
									},
									Required: []string{"query"},
								},
							},
						},
					},
					Deprecated: false,
				},
			},

			// MCP Management Tools (authentication required)
			"/api/mcp/tools/content": {
				Post: &Operation{
					Description: "Content management operations (create, read, update, delete, list, search)",
					OperationID: "ManageContent",
					RequestBody: RequestBody{
						Required: true,
						Content: map[string]MediaType{
							"application/json": {
								Schema: Schema{
									Type: "object",
									Properties: map[string]Property{
										"arguments": {
											Type: "object",
											Properties: map[string]Property{
												"action":         {Type: "string", Description: "Action to perform", Enum: []string{"create", "get", "update", "delete", "list", "search"}, Default: "list"},
												"id":             {Type: "string", Description: "Content ID (for get, update, delete)"},
												"slug":           {Type: "string", Description: "Content slug (for get)"},
												"title":          {Type: "string", Description: "Content title (for create, update)"},
												"content":        {Type: "string", Description: "Content in Markdown format (for create, update)"},
												"type":           {Type: "string", Description: "Content type", Enum: []string{"page", "blog", "all"}, Default: "page"},
												"published":      {Type: "boolean", Description: "Published status (for create, update, list filter)"},
												"category_ids": {
													Type:        "array",
													Description: "Array of category IDs to assign to content (for create, update)",
													Items:       &Property{Type: "string", Description: "Category ID"},
												},
												"tag_ids": {
													Type:        "array", 
													Description: "Array of tag IDs to assign to content (for create, update)",
													Items:       &Property{Type: "string", Description: "Tag ID"},
												},
												"query":          {Type: "string", Description: "Search query - natural language (for search)"},
												"published_only": {Type: "boolean", Description: "Only published content (for search)", Default: true},
												"limit":          {Type: "integer", Description: "Maximum number of results", Default: 10, Minimum: &min1, Maximum: &max100},
												"offset":         {Type: "integer", Description: "Number of items to skip", Default: 0, Minimum: &min0},
											},
											Required: []string{"action"},
										},
									},
									Required: []string{"arguments"},
								},
							},
						},
					},
					Security:   mcpSecurity,
					Deprecated: false,
				},
			},
			"/api/mcp/tools/content.navigation": {
				Post: &Operation{
					Description: "Update navigation settings for content (show in nav, nav order, homepage, route path)",
					OperationID: "SetContentNavigation",
					RequestBody: RequestBody{
						Required: true,
						Content: map[string]MediaType{
							"application/json": {
								Schema: Schema{
									Type: "object",
									Properties: map[string]Property{
										"arguments": {
											Type: "object",
											Properties: map[string]Property{
												"id":              {Type: "string", Description: "Content ID to update"},
												"show_in_nav":     {Type: "boolean", Description: "Whether to show in navigation menu"},
												"nav_order":       {Type: "integer", Description: "Navigation menu order (lower numbers first)", Minimum: &min0},
												"is_homepage":     {Type: "boolean", Description: "Set as homepage (accessible at /)"},
												"is_listing_page": {Type: "boolean", Description: "Set as listing page (displays other content)"},
												"listing_type":    {Type: "string", Description: "Type of content to list", Enum: []string{"blog", "page", "all"}, Default: "blog"},
												"listing_limit":   {Type: "integer", Description: "Maximum items to show", Default: 10, Minimum: &min1, Maximum: &max50},
												"template_name":   {Type: "string", Description: "Template to use for rendering"},
												"route_path":      {Type: "string", Description: "Custom route path (e.g., '/about', '/contact')"},
												"nav_parent_id":   {Type: "string", Description: "Parent content ID for hierarchical navigation"},
											},
											Required: []string{"id"},
										},
									},
									Required: []string{"arguments"},
								},
							},
						},
					},
					Security:   mcpSecurity,
					Deprecated: false,
				},
			},
			"/api/mcp/tools/content.taxonomy": {
				Post: &Operation{
					Description: "Assign categories/tags to content and get AI suggestions",
					OperationID: "ContentTaxonomy",
					RequestBody: RequestBody{
						Required: true,
						Content: map[string]MediaType{
							"application/json": {
								Schema: Schema{
									Type: "object",
									Properties: map[string]Property{
										"arguments": {
											Type: "object",
											Properties: map[string]Property{
												"action":     {Type: "string", Description: "Action to perform", Enum: []string{"assign_categories", "assign_tags", "suggest_categories", "suggest_tags"}},
												"content_id": {Type: "string", Description: "Content ID"},
												"category_ids": {
													Type:        "array",
													Description: "Array of category IDs to assign",
													Items:       &Property{Type: "string", Description: "Category ID"},
												},
												"tag_ids": {
													Type:        "array",
													Description: "Array of tag IDs to assign",
													Items:       &Property{Type: "string", Description: "Tag ID"},
												},
												"title":   {Type: "string", Description: "Content title for AI analysis"},
												"content": {Type: "string", Description: "Content text for AI analysis"},
											},
											Required: []string{"action", "content_id"},
										},
									},
									Required: []string{"arguments"},
								},
							},
						},
					},
					Security:   mcpSecurity,
					Deprecated: false,
				},
			},

			// Template Management Tools
			"/api/mcp/tools/template": {
				Post: &Operation{
					Description: "Template management operations (upload, list, get, delete, analyze, backup, list_templates, get_active, set_active, get_mappings, set_mappings, hot_reload, status)",
					OperationID: "ManageTemplates",
					RequestBody: RequestBody{
						Required: true,
						Content: map[string]MediaType{
							"application/json": {
								Schema: Schema{
									Type: "object",
									Properties: map[string]Property{
										"arguments": {
											Type: "object",
											Properties: map[string]Property{
												"action":    {Type: "string", Description: "Action to perform", Enum: []string{"upload_file", "upload_zip", "list", "get", "delete", "analyze", "backup", "list_templates", "get_active", "set_active", "get_mappings", "set_mappings", "hot_reload", "status"}},
												"file_name": {Type: "string", Description: "Template file name (for upload_file, get, delete)"},
												"content":   {Type: "string", Description: "Template file content (for upload_file)"},
												"encoding":  {Type: "string", Description: "Content encoding", Enum: []string{"text", "base64", "url"}, Default: "text"},
												"zip_data":     {Type: "string", Description: "Base64 encoded zip file data (for upload_zip - use either this or download_url)"},
												"download_url": {Type: "string", Description: "URL to download zip file from (S3, Google Drive, Dropbox, GitHub, etc. - use either this or zip_data)"},
												"replace":   {Type: "boolean", Description: "Replace existing templates (for upload_zip)", Default: false},
												"template_name": {Type: "string", Description: "Template name (for set_active)"},
												"mappings": {Type: "object", Description: "Template mappings object (for set_mappings) - key-value pairs where key is template type and value is filename"},
											},
											Required: []string{"action"},
										},
									},
									Required: []string{"arguments"},
								},
							},
						},
					},
					Security:   mcpSecurity,
					Deprecated: false,
				},
			},

			// Category Management Tools
			"/api/mcp/tools/category": {
				Post: &Operation{
					Description: "Category management operations (create, list, get, update, delete)",
					OperationID: "ManageCategories",
					RequestBody: RequestBody{
						Required: true,
						Content: map[string]MediaType{
							"application/json": {
								Schema: Schema{
									Type: "object",
									Properties: map[string]Property{
										"arguments": {
											Type: "object",
											Properties: map[string]Property{
												"action":      {Type: "string", Description: "Action to perform", Enum: []string{"create", "list", "get", "update", "delete"}},
												"id":          {Type: "string", Description: "Category ID (for get, update, delete)"},
												"slug":        {Type: "string", Description: "Category slug (for get)"},
												"name":        {Type: "string", Description: "Category name (for create, update)"},
												"description": {Type: "string", Description: "Category description (for create, update)"},
												"parent_id":   {Type: "string", Description: "Parent category ID for hierarchy (for create, update, list filter)"},
												"color":       {Type: "string", Description: "Color code for category display (for create, update)"},
												"limit":       {Type: "integer", Description: "Maximum number of categories (for list)", Default: 50, Minimum: &min1, Maximum: &max100},
												"offset":      {Type: "integer", Description: "Number of items to skip (for list)", Default: 0, Minimum: &min0},
											},
											Required: []string{"action"},
										},
									},
									Required: []string{"arguments"},
								},
							},
						},
					},
					Security:   mcpSecurity,
					Deprecated: false,
				},
			},

			// Media Management Tools
			"/api/mcp/tools/media": {
				Post: &Operation{
					Description: "Media management operations (upload, list, get, update, delete, set_featured)",
					OperationID: "ManageMedia",
					RequestBody: RequestBody{
						Required: true,
						Content: map[string]MediaType{
							"application/json": {
								Schema: Schema{
									Type: "object",
									Properties: map[string]Property{
										"arguments": {
											Type: "object",
											Properties: map[string]Property{
												"action":             {Type: "string", Description: "Action to perform", Enum: []string{"upload", "list", "get", "update", "delete", "set_featured"}, Default: "list"},
												"file_name":          {Type: "string", Description: "File name (required for upload action)"},
												"content":            {Type: "string", Description: "Base64 encoded file content (required for upload action)"},
												"encoding":           {Type: "string", Description: "Content encoding", Enum: []string{"base64"}, Default: "base64"},
												"alt_text":           {Type: "string", Description: "Alt text for images (for upload, update, set_featured)"},
												"caption":            {Type: "string", Description: "Media caption (for upload, update, set_featured)"},
												"seo_filename":       {Type: "string", Description: "SEO-friendly filename (without extension) for better URL structure (for update, set_featured)"},
												"generate_thumbnails": {Type: "boolean", Description: "Generate thumbnails for images", Default: true},
												"optimize_image":     {Type: "boolean", Description: "Optimize image files", Default: true},
												"media_id":           {Type: "string", Description: "Media ID (required for get, update, delete actions; for set_featured either media_id or media_url required)"},
												"media_url":          {Type: "string", Description: "Media URL as alternative to media_id (for set_featured action only) - provide either media_id or media_url, or neither to remove featured image"},
												"content_id":         {Type: "string", Description: "Content ID (required for set_featured action)"},
												"media_type":         {Type: "string", Description: "Filter by media type", Enum: []string{"image", "video", "document", "audio"}},
												"limit":              {Type: "integer", Description: "Maximum number of results", Default: 20, Minimum: &min1, Maximum: &max100},
												"offset":             {Type: "integer", Description: "Number of items to skip", Default: 0, Minimum: &min0},
												"search":             {Type: "string", Description: "Search query"},
											},
											Required: []string{"action"},
										},
									},
									Required: []string{"arguments"},
								},
							},
						},
					},
					Security:   mcpSecurity,
					Deprecated: false,
				},
			},

			// Tag Management Tools
			"/api/mcp/tools/tag": {
				Post: &Operation{
					Description: "Tag management operations (create, list, get, update, delete)",
					OperationID: "ManageTags",
					RequestBody: RequestBody{
						Required: true,
						Content: map[string]MediaType{
							"application/json": {
								Schema: Schema{
									Type: "object",
									Properties: map[string]Property{
										"arguments": {
											Type: "object",
											Properties: map[string]Property{
												"action":      {Type: "string", Description: "Action to perform", Enum: []string{"create", "list", "get", "update", "delete"}},
												"id":          {Type: "string", Description: "Tag ID (for get, update, delete)"},
												"slug":        {Type: "string", Description: "Tag slug (for get)"},
												"name":        {Type: "string", Description: "Tag name (for create, update)"},
												"description": {Type: "string", Description: "Tag description (for create, update)"},
												"color":       {Type: "string", Description: "Color code for tag display (for create, update)"},
												"limit":       {Type: "integer", Description: "Maximum number of tags (for list)", Default: 50, Minimum: &min1, Maximum: &max100},
												"offset":      {Type: "integer", Description: "Number of items to skip (for list)", Default: 0, Minimum: &min0},
											},
											Required: []string{"action"},
										},
									},
									Required: []string{"arguments"},
								},
							},
						},
					},
					Security:   mcpSecurity,
					Deprecated: false,
				},
			},

			// Site Settings Management Tools
			"/api/mcp/tools/settings": {
				Post: &Operation{
					Description: "Site settings management operations (set_default_og_image, get_default_og_image, set_base_url, get_base_url, set_analytics, get_analytics)",
					OperationID: "ManageSettings",
					RequestBody: RequestBody{
						Required: true,
						Content: map[string]MediaType{
							"application/json": {
								Schema: Schema{
									Type: "object",
									Properties: map[string]Property{
										"arguments": {
											Type: "object",
											Properties: map[string]Property{
												"action":   {Type: "string", Description: "Action to perform", Enum: []string{"set_default_og_image", "get_default_og_image", "set_base_url", "get_base_url", "set_analytics", "get_analytics"}},
												"media_id": {Type: "string", Description: "Media ID for the default OG image (required for set_default_og_image action)"},
												"base_url": {Type: "string", Description: "Base URL for the site (required for set_base_url action)"},
												"analytics_config": {
													Type: "object",
													Description: "Analytics configuration object (required for set_analytics action)",
													Properties: map[string]Property{
														"google_analytics_id":  {Type: "string", Description: "Google Analytics 4 measurement ID (e.g., G-XXXXXXXXXX)"},
														"google_tag_manager_id": {Type: "string", Description: "Google Tag Manager container ID (e.g., GTM-XXXXXX)"},
														"plausible_domain":     {Type: "string", Description: "Domain configured in Plausible Analytics"},
														"plausible_src":        {Type: "string", Description: "Custom Plausible script URL (optional, defaults to plausible.io)"},
														"fathom_site_id":       {Type: "string", Description: "Fathom Analytics site ID"},
														"fathom_src":           {Type: "string", Description: "Custom Fathom script URL (optional)"},
														"custom_head_script":   {Type: "string", Description: "Custom analytics script to inject in <head> tag"},
														"custom_body_script":   {Type: "string", Description: "Custom analytics script to inject after <body> tag"},
														"enabled":              {Type: "boolean", Description: "Enable/disable all analytics tracking"},
													},
												},
											},
											Required: []string{"action"},
										},
									},
									Required: []string{"arguments"},
								},
							},
						},
					},
					Security:   mcpSecurity,
					Deprecated: false,
				},
			},

			// SEO Management Tools
			"/api/mcp/tools/seo": {
				Post: &Operation{
					Description: "SEO management operations for content (set canonical URLs, manage syndication, control indexing)",
					OperationID: "ManageSEO",
					RequestBody: RequestBody{
						Required: true,
						Content: map[string]MediaType{
							"application/json": {
								Schema: Schema{
									Type: "object",
									Properties: map[string]Property{
										"arguments": {
											Type: "object",
											Properties: map[string]Property{
												"action": {Type: "string", Description: "SEO action to perform", Enum: []string{"set_canonical_url", "mark_as_syndicated", "set_robots_directive", "set_original_source", "get_seo_status", "bulk_update_seo"}},
												"content_id": {Type: "string", Description: "Content ID (required for single content operations)"},
												"canonical_url": {Type: "string", Description: "Canonical URL to set (for set_canonical_url action)"},
												"is_syndicated": {Type: "boolean", Description: "Mark content as syndicated (for mark_as_syndicated action)"},
												"original_source_url": {Type: "string", Description: "Original source URL for syndicated content (for set_original_source action)"},
												"meta_robots": {Type: "string", Description: "Robots meta directive", Enum: []string{"index,follow", "noindex,follow", "index,nofollow", "noindex,nofollow"}, Default: "index,follow"},
												"content_ids": {
													Type: "array",
													Description: "Array of content IDs for bulk operations",
													Items: &Property{Type: "string", Description: "Content ID"},
												},
												"filter_type": {Type: "string", Description: "Content type filter for bulk operations", Enum: []string{"blog", "page", "all"}, Default: "all"},
												"filter_published": {Type: "boolean", Description: "Filter by published status for bulk operations", Default: true},
												"limit": {Type: "integer", Description: "Limit for get_seo_status action", Default: 50, Minimum: &min1, Maximum: &max100},
												"offset": {Type: "integer", Description: "Offset for get_seo_status action", Default: 0, Minimum: &min0},
											},
											Required: []string{"action"},
										},
									},
									Required: []string{"arguments"},
								},
							},
						},
					},
					Security:   mcpSecurity,
					Deprecated: false,
				},
			},

			// User/Author Management Tools
			"/api/mcp/tools/user": {
				Post: &Operation{
					Description: "User and author profile management operations (update profiles, manage authors, list users)",
					OperationID: "ManageUsers",
					RequestBody: RequestBody{
						Required: true,
						Content: map[string]MediaType{
							"application/json": {
								Schema: Schema{
									Type: "object",
									Properties: map[string]Property{
										"arguments": {
											Type: "object",
											Properties: map[string]Property{
												"action": {Type: "string", Description: "User management action", Enum: []string{"get_profile", "update_profile", "list_authors", "create_user", "update_user_role"}},
												"user_id": {Type: "string", Description: "User ID (for get_profile, update_profile, update_user_role)"},
												"email": {Type: "string", Description: "User email (for create_user)"},
												"password": {Type: "string", Description: "User password (for create_user)"},
												"role": {Type: "string", Description: "User role", Enum: []string{"administrator", "editor", "subscriber"}, Default: "subscriber"},
												"first_name": {Type: "string", Description: "First name"},
												"last_name": {Type: "string", Description: "Last name"},
												"display_name": {Type: "string", Description: "Display name (overrides first/last name)"},
												"bio": {Type: "string", Description: "Author biography"},
												"website_url": {Type: "string", Description: "Personal website URL"},
												"avatar_url": {Type: "string", Description: "Profile picture URL"},
												"twitter_username": {Type: "string", Description: "Twitter username (without @)"},
												"linkedin_url": {Type: "string", Description: "LinkedIn profile URL"},
												"github_username": {Type: "string", Description: "GitHub username"},
												"limit": {Type: "integer", Description: "Maximum number of results (for list_authors)", Default: 50, Minimum: &min1, Maximum: &max100},
												"offset": {Type: "integer", Description: "Number of items to skip (for list_authors)", Default: 0, Minimum: &min0},
											},
											Required: []string{"action"},
										},
									},
									Required: []string{"arguments"},
								},
							},
						},
					},
					Security:   mcpSecurity,
					Deprecated: false,
				},
			},
		},
		Components: Components{
			Schemas: map[string]any{},
			SecuritySchemes: map[string]SecurityScheme{
				"ApiKeyAuth": {
					Type:        "apiKey",
					In:          "header",
					Name:        "X-API-Key",
					Description: "API key for accessing Quyil CMS tools. Required for all MCP operations.",
				},
			},
		},
	}
}