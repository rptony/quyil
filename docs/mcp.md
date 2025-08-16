# Model Context Protocol (MCP) Integration Guide

This comprehensive guide covers the Model Context Protocol (MCP) integration in Quyil CMS, enabling AI agents like ChatGPT and Claude to manage content, users, and site settings through standardized APIs.

## Table of Contents

- [Overview](#overview)
- [MCP Manifest](#mcp-manifest)
- [Authentication](#authentication)
- [Public Discovery Tools](#public-discovery-tools)
- [Content Management Tools](#content-management-tools)
- [Media Management Tools](#media-management-tools)
- [Template Management Tools](#template-management-tools)
- [User Management Tools](#user-management-tools)
- [SEO Management Tools](#seo-management-tools)
- [Settings Management Tools](#settings-management-tools)
- [AI Agent Integration](#ai-agent-integration)
- [Examples and Use Cases](#examples-and-use-cases)
- [Best Practices](#best-practices)
- [Troubleshooting](#troubleshooting)

## Overview

The Model Context Protocol (MCP) enables AI agents to interact with Quyil CMS through a standardized OpenAPI 3.1 interface. This integration provides:

### Key Features

- **Public Content Discovery**: Search and browse published content without authentication
- **Content Management**: Create, read, update, and delete blog posts and pages
- **Media Operations**: Upload, manage, and organize media files
- **Template Management**: Upload, deploy, and configure custom themes
- **User Administration**: Manage user profiles and author information
- **SEO Optimization**: Configure metadata, canonical URLs, and structured data
- **Settings Control**: Manage site settings, analytics, and default images

### Supported AI Platforms

- **ChatGPT**: Via Custom GPTs and API integrations
- **Claude**: Via Anthropic's MCP protocol
- **Custom AI Agents**: Any platform supporting OpenAPI 3.1 specifications

## MCP Manifest

### Accessing the Manifest

The MCP manifest is automatically generated and served at:

```
GET /.well-known/mcp.json
```

**Example Response:**
```json
{
  "openapi": "3.1.0",
  "info": {
    "title": "Your Site API",
    "description": "Content management and discovery API",
    "version": "v1.0.0"
  },
  "servers": [
    {
      "url": "https://your-domain.com"
    }
  ],
  "paths": {
    "/api/public/content": {},
    "/api/search": {},
    "/api/mcp/tools/content": {},
    // ... additional endpoints
  },
  "components": {
    "securitySchemes": {
      "ApiKeyAuth": {
        "type": "apiKey",
        "in": "header",
        "name": "X-API-Key",
        "description": "API key for accessing Quyil CMS tools"
      }
    }
  }
}
```

### Dynamic Configuration

The manifest adapts to your site configuration:

- **Base URL**: Automatically detects from settings or config
- **Site Information**: Uses your site title and description
- **Security Requirements**: Indicates which operations require authentication

## Authentication

### API Key Setup

1. **Generate API Token**:
```bash
quyil --create-token your@email.com --token-name "AI Agent Access"
```

2. **Use in Requests**:
```http
X-API-Key: quyil_live_abc123def456...
```

### Security Model

- **Public Operations**: Content discovery and search (no authentication)
- **Protected Operations**: Content management, user administration, settings (API key required)
- **Role-Based Access**: Permissions based on user role (administrator, editor, subscriber)

## Public Discovery Tools

These tools require no authentication and are safe for public AI agents.

### Content Discovery

**Endpoint**: `POST /api/public/content`

**Description**: Discover and read published content (pages, blogs, by category/tag)

**Actions**:
- `list_blogs`: List published blog posts
- `get_blog`: Get specific blog post by slug
- `get_page`: Get specific page by slug
- `browse_category`: Browse content by category
- `browse_tag`: Browse content by tag

**Example Request**:
```json
{
  "arguments": {
    "action": "list_blogs",
    "limit": 10,
    "offset": 0
  }
}
```

**Example Response**:
```json
{
  "success": true,
  "data": {
    "content": [
      {
        "id": "cnt_123456",
        "title": "Getting Started with AI",
        "slug": "getting-started-with-ai",
        "type": "blog",
        "published": true,
        "created_at": "2024-01-15T10:30:00Z",
        "author_name": "Jane Smith",
        "snippet": "Learn the fundamentals of artificial intelligence...",
        "categories": ["Technology", "AI"],
        "tags": ["beginner", "tutorial"]
      }
    ],
    "total": 25,
    "limit": 10,
    "offset": 0
  }
}
```

### Semantic Search

**Endpoint**: `POST /api/search`

**Description**: Semantic search using vector similarity (RAG/embeddings)

**Example Request**:
```json
{
  "query": "machine learning tutorials for beginners",
  "type": "blog",
  "published_only": true,
  "limit": 5
}
```

**Example Response**:
```json
{
  "results": [
    {
      "content": {
        "id": "cnt_789012",
        "title": "Machine Learning Basics",
        "slug": "machine-learning-basics"
      },
      "similarity": 0.92,
      "snippet": "Comprehensive guide to machine learning fundamentals..."
    }
  ],
  "total": 3
}
```

## Content Management Tools

### Content Operations

**Endpoint**: `POST /api/mcp/tools/content`

**Required**: API Key Authentication

**Actions**:
- `create`: Create new content
- `get`: Retrieve content by ID or slug
- `update`: Update existing content
- `delete`: Delete content
- `list`: List content with filters
- `search`: Search content (authenticated version with more features)

### Creating Content

**Example Request**:
```json
{
  "arguments": {
    "action": "create",
    "title": "AI-Generated Blog Post",
    "content": "# Introduction\n\nThis is an AI-generated blog post...",
    "type": "blog",
    "published": false,
    "category_ids": ["cat_123"],
    "tag_ids": ["tag_456", "tag_789"]
  }
}
```

**Example Response**:
```json
{
  "success": true,
  "data": {
    "id": "cnt_987654",
    "title": "AI-Generated Blog Post",
    "slug": "ai-generated-blog-post",
    "created_at": "2024-01-16T14:30:00Z"
  },
  "message": "Content created successfully"
}
```

### Navigation Management

**Endpoint**: `POST /api/mcp/tools/content.navigation`

Configure content for navigation, homepage, and routing:

**Example Request**:
```json
{
  "arguments": {
    "id": "cnt_123456",
    "show_in_nav": true,
    "nav_order": 1,
    "is_homepage": false,
    "route_path": "/about-us",
    "template_name": "custom-page"
  }
}
```

### Taxonomy Management

**Endpoint**: `POST /api/mcp/tools/content.taxonomy`

Assign categories and tags, or get AI suggestions:

**Example Request**:
```json
{
  "arguments": {
    "action": "suggest_categories",
    "content_id": "cnt_123456",
    "title": "Machine Learning Tutorial",
    "content": "This tutorial covers the basics of machine learning..."
  }
}
```

## Media Management Tools

**Endpoint**: `POST /api/mcp/tools/media`

**Required**: API Key Authentication

### Uploading Media

**Example Request**:
```json
{
  "arguments": {
    "action": "upload",
    "file_name": "hero-image.jpg",
    "content": "base64_encoded_image_data",
    "encoding": "base64",
    "alt_text": "Hero image for blog post",
    "caption": "Beautiful landscape photo",
    "generate_thumbnails": true,
    "optimize_image": true
  }
}
```

**Example Response**:
```json
{
  "success": true,
  "data": {
    "id": "img_123456",
    "url": "https://your-site.com/media/image/2024/01/hero-image.jpg",
    "thumbnails": {
      "small": "https://your-site.com/media/image/2024/01/thumbnails/hero-image_small.jpg",
      "medium": "https://your-site.com/media/image/2024/01/thumbnails/hero-image_medium.jpg",
      "large": "https://your-site.com/media/image/2024/01/thumbnails/hero-image_large.jpg"
    }
  }
}
```

### Setting Featured Images

**Example Request**:
```json
{
  "arguments": {
    "action": "set_featured",
    "content_id": "cnt_123456",
    "media_id": "img_123456",
    "alt_text": "Featured image for this article"
  }
}
```

## Template Management Tools

**Endpoint**: `POST /api/mcp/tools/template`

**Required**: API Key Authentication

### Template Actions

- `upload_file`: Upload single template file
- `upload_zip`: Upload template package from ZIP
- `list`: List all templates with analysis
- `get`: Get template file content
- `delete`: Delete template file
- `analyze`: Re-analyze template structure
- `backup`: Create backup of all templates
- `get_active`: Get active template name
- `set_active`: Switch active template
- `get_mappings`: Get template mappings
- `set_mappings`: Update template mappings
- `hot_reload`: Reload templates without restart
- `status`: Get template system status

### Uploading Templates

**Single File Upload**:
```json
{
  "arguments": {
    "action": "upload_file",
    "file_name": "custom-page.html",
    "content": "<!DOCTYPE html>\n<html>...",
    "encoding": "text"
  }
}
```

**ZIP Package Upload**:
```json
{
  "arguments": {
    "action": "upload_zip",
    "zip_data": "base64_encoded_zip_content",
    "encoding": "base64",
    "replace": false
  }
}
```

**URL Download**:
```json
{
  "arguments": {
    "action": "upload_zip",
    "download_url": "https://github.com/user/theme/archive/main.zip",
    "encoding": "url",
    "replace": true
  }
}
```

### Template Analysis

**Example Response**:
```json
{
  "success": true,
  "data": {
    "templates": [
      {
        "name": "base.html",
        "path": "mytheme/base.html",
        "is_base": true,
        "requires_nav": true,
        "theme": "mytheme"
      }
    ],
    "analysis": {
      "base_templates": ["base.html"],
      "content_templates": ["page.html", "blog.html"],
      "dependencies": {
        "page.html": "base.html"
      }
    }
  }
}
```

## User Management Tools

**Endpoint**: `POST /api/mcp/tools/user`

**Required**: API Key Authentication

### User Actions

- `get_profile`: Get user profile information
- `update_profile`: Update user profile
- `list_authors`: List all authors
- `create_user`: Create new user account
- `update_user_role`: Change user role

### Updating Author Profiles

**Example Request**:
```json
{
  "arguments": {
    "action": "update_profile",
    "user_id": "usr_123456",
    "first_name": "Jane",
    "last_name": "Smith",
    "display_name": "Jane Smith",
    "bio": "Senior Content Editor and AI Researcher",
    "website_url": "https://janesmith.com",
    "twitter_username": "janesmith",
    "linkedin_url": "https://linkedin.com/in/janesmith"
  }
}
```

## SEO Management Tools

**Endpoint**: `POST /api/mcp/tools/seo`

**Required**: API Key Authentication

### SEO Actions

- `set_canonical_url`: Set custom canonical URL
- `mark_as_syndicated`: Mark content as syndicated
- `set_robots_directive`: Control search engine indexing
- `set_original_source`: Set original source for syndicated content
- `get_seo_status`: Get SEO status for content
- `bulk_update_seo`: Bulk SEO operations

**Example Request**:
```json
{
  "arguments": {
    "action": "set_canonical_url",
    "content_id": "cnt_123456",
    "canonical_url": "https://original-site.com/article"
  }
}
```

## Settings Management Tools

**Endpoint**: `POST /api/mcp/tools/settings`

**Required**: API Key Authentication

### Settings Actions

- `set_default_og_image`: Set default social media image
- `get_default_og_image`: Get current default image
- `set_base_url`: Configure site base URL
- `get_base_url`: Get current base URL
- `set_analytics`: Configure analytics tracking
- `get_analytics`: Get analytics configuration

### Analytics Configuration

**Example Request**:
```json
{
  "arguments": {
    "action": "set_analytics",
    "analytics_config": {
      "google_analytics_id": "G-XXXXXXXXXX",
      "google_tag_manager_id": "GTM-XXXXXX",
      "plausible_domain": "your-site.com",
      "enabled": true
    }
  }
}
```

## AI Agent Integration

### ChatGPT Custom GPT

1. **Create Custom GPT**:
   - Go to ChatGPT → Create a GPT
   - Import your MCP manifest URL: `https://your-site.com/.well-known/mcp.json`
   - Configure authentication with your API key

2. **Example Instructions**:
```
You are a content management assistant for [Your Site]. You can:
- Search and browse published content
- Create and edit blog posts and pages
- Upload and manage media files
- Configure SEO settings
- Manage site navigation

Use the provided API tools to help users manage their content effectively.
```

### Claude Integration

1. **Configure MCP Server**:
```json
{
  "mcpServers": {
    "quyil-cms": {
      "command": "curl",
      "args": ["-H", "X-API-Key: YOUR_API_KEY", "https://your-site.com/.well-known/mcp.json"]
    }
  }
}
```

2. **Use in Conversations**:
```
Can you help me create a new blog post about machine learning? 
Please search for related content first, then create a comprehensive article.
```

### Custom API Integration

**Python Example**:
```python
import requests

class QuyilMCP:
    def __init__(self, base_url, api_key):
        self.base_url = base_url
        self.headers = {"X-API-Key": api_key}
    
    def create_content(self, title, content, content_type="blog"):
        response = requests.post(
            f"{self.base_url}/api/mcp/tools/content",
            headers=self.headers,
            json={
                "arguments": {
                    "action": "create",
                    "title": title,
                    "content": content,
                    "type": content_type,
                    "published": False
                }
            }
        )
        return response.json()
    
    def search_content(self, query):
        response = requests.post(
            f"{self.base_url}/api/search",
            json={"query": query, "published_only": True}
        )
        return response.json()

# Usage
cms = QuyilMCP("https://your-site.com", "your_api_key")
result = cms.create_content("AI Tutorial", "# Getting Started with AI...")
```

## Examples and Use Cases

### Content Creation Workflow

```mermaid
graph TD
    A[AI Agent] --> B[Search Existing Content]
    B --> C[Analyze Content Gaps]
    C --> D[Generate New Content]
    D --> E[Upload Featured Image]
    E --> F[Create Blog Post]
    F --> G[Set Categories/Tags]
    G --> H[Configure SEO]
    H --> I[Publish Content]
```

### Automated SEO Optimization

**Example Workflow**:
1. AI agent analyzes existing content
2. Identifies SEO improvement opportunities
3. Updates meta descriptions and canonical URLs
4. Suggests new tags and categories
5. Optimizes image alt text

### Theme Management

**Example Commands**:
```
"Upload this theme from GitHub: https://github.com/user/quyil-theme/archive/main.zip"
"Analyze the current template structure"
"Switch to the 'modern-blog' theme"
"Update template mappings to use custom page templates"
```

### Content Curation

**Example Use Cases**:
- **Content Discovery**: "Find all articles about machine learning"
- **Content Analysis**: "What topics are we missing in our AI category?"
- **Content Organization**: "Reorganize tags and categories for better SEO"
- **Content Updates**: "Update all outdated tutorials with current information"

## Best Practices

### Security

1. **API Key Management**:
   - Use separate API keys for different agents
   - Regularly rotate API keys
   - Monitor API usage logs

2. **Permission Control**:
   - Create dedicated user accounts for AI agents
   - Use appropriate roles (editor vs administrator)
   - Audit AI-generated content before publishing

3. **Content Validation**:
   - Review AI-generated content for accuracy
   - Implement content approval workflows
   - Monitor for inappropriate content

### Performance

1. **Rate Limiting**:
   - Implement reasonable request limits
   - Use batch operations when possible
   - Cache frequently accessed data

2. **Content Management**:
   - Start with draft content before publishing
   - Use semantic search for content discovery
   - Optimize images during upload

### Integration

1. **Error Handling**:
   - Implement retry logic for transient failures
   - Log errors for debugging
   - Provide meaningful error messages

2. **Monitoring**:
   - Track API usage patterns
   - Monitor content quality metrics
   - Set up alerts for unusual activity

## Troubleshooting

### Common Issues

**Authentication Failures**:
```json
{
  "error": {
    "code": "AUTHENTICATION_REQUIRED",
    "message": "API token missing or invalid"
  }
}
```
*Solution*: Verify API key is correctly set in `X-API-Key` header

**Content Creation Errors**:
```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Title is required and cannot be empty"
  }
}
```
*Solution*: Ensure all required fields are provided

**Template Upload Failures**:
```json
{
  "error": {
    "code": "INVALID_FILE_PATH",
    "message": "Path traversal detected in file path"
  }
}
```
*Solution*: Use clean file paths without `..` or absolute paths

### Debugging Tips

1. **Check Manifest**:
   ```bash
   curl https://your-site.com/.well-known/mcp.json
   ```

2. **Test Authentication**:
   ```bash
   curl -H "X-API-Key: your_key" \
        https://your-site.com/api/mcp/tools/content \
        -d '{"arguments": {"action": "list"}}'
   ```

3. **Validate Requests**:
   - Ensure JSON is properly formatted
   - Check required parameters
   - Verify data types match schema

### Support Resources

- **API Documentation**: `/docs/api.md`
- **Template Guide**: `/docs/template.md`
- **GitHub Issues**: https://github.com/rptony/quyil/issues
- **Community Discord**: [Join here](https://discord.gg/VPf23YBc36)

---

The MCP integration in Quyil CMS provides a powerful foundation for AI-driven content management. By following this guide, you can create sophisticated AI agents that can autonomously manage your content, optimize SEO, and maintain your website while ensuring security and quality standards.

For advanced use cases or custom integrations, refer to the [API documentation](api.md) or reach out to the community for support.