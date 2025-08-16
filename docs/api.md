# Quyil CMS API Reference

This document provides comprehensive documentation for the Quyil CMS REST API and Model Context Protocol (MCP) endpoints.

## Table of Contents

- [Authentication](#authentication)
- [Base URLs and Environments](#base-urls-and-environments)
- [Content Management](#content-management)
- [Media Management](#media-management)
- [User Management](#user-management)
- [Search and Discovery](#search-and-discovery)
- [Categories and Tags](#categories-and-tags)
- [SEO and Feeds](#seo-and-feeds)
- [Model Context Protocol (MCP)](#model-context-protocol-mcp)
- [Template Management](#template-management)
- [Error Handling](#error-handling)
- [Rate Limiting](#rate-limiting)
- [Examples](#examples)

## Authentication

Quyil CMS uses API token-based authentication for secure access to protected endpoints.

### Authentication Methods

#### API Token Authentication
Include your API token in the request header:

```http
Authorization: Bearer YOUR_API_TOKEN
```

#### Generate API Token
```bash
# Using CLI
quyil --create-token user@example.com --token-name "My API Token"

# Returns
✅ API Token created successfully!
Token ID: tok_abc123def456
🔑 Token: quyil_live_abc123def456ghi789jkl...
```

### Authentication Endpoints

#### Check Token Validity
```http
GET /api/auth/validate
Authorization: Bearer YOUR_API_TOKEN
```

**Response:**
```json
{
  "valid": true,
  "user_id": "usr_123456",
  "role": "administrator",
  "expires_at": "2024-12-31T23:59:59Z"
}
```

## Base URLs and Environments

### Production
```
https://your-domain.com/api
```

### Development
```
http://localhost:8080/api
```

### API Versioning
Current API version: `v1` (default)
```
https://your-domain.com/api/v1/
```

## Content Management

### Content Types
- `blog` - Blog posts and articles
- `page` - Static pages and documentation

### Content Object Structure

```json
{
  "id": "cnt_123456789",
  "title": "Getting Started with Quyil",
  "slug": "getting-started-with-quyil",
  "markdown": "# Getting Started\n\nWelcome to Quyil CMS...",
  "html": "<h1>Getting Started</h1><p>Welcome to Quyil CMS...</p>",
  "type": "blog",
  "author_id": "usr_123456",
  "published": true,
  "route_path": "/blog/getting-started-with-quyil",
  "template_name": "blog-post",
  "show_in_nav": false,
  "nav_order": 0,
  "nav_parent_id": null,
  "is_homepage": false,
  "is_listing_page": false,
  "listing_type": null,
  "listing_limit": null,
  "featured_image_id": "img_789012",
  "canonical_url": null,
  "is_syndicated": false,
  "original_source_url": null,
  "meta_robots": "index,follow",
  "categories": [
    {
      "id": "cat_123",
      "name": "Tutorials",
      "slug": "tutorials"
    }
  ],
  "tags": [
    {
      "id": "tag_456",
      "name": "Getting Started",
      "slug": "getting-started"
    }
  ],
  "featured_image": {
    "id": "img_789012",
    "url": "https://your-domain.com/media/image/2024/01/hero-image.jpg",
    "alt_text": "Quyil CMS Dashboard",
    "width": 1200,
    "height": 630
  },
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T14:22:00Z"
}
```

### List Content

```http
GET /api/content
```

**Query Parameters:**
- `type` (string, optional) - Filter by content type (`blog`, `page`)
- `published` (boolean, optional) - Filter by published status
- `limit` (integer, optional, default: 20) - Number of items per page
- `offset` (integer, optional, default: 0) - Pagination offset
- `category` (string, optional) - Filter by category slug
- `tag` (string, optional) - Filter by tag slug
- `author` (string, optional) - Filter by author ID

**Example Request:**
```http
GET /api/content?type=blog&published=true&limit=10&offset=0
Authorization: Bearer YOUR_API_TOKEN
```

**Response:**
```json
{
  "content": [
    {
      "id": "cnt_123456789",
      "title": "Getting Started with Quyil",
      "slug": "getting-started-with-quyil",
      "type": "blog",
      "published": true,
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T14:22:00Z"
    }
  ],
  "pagination": {
    "total": 45,
    "limit": 10,
    "offset": 0,
    "has_next": true,
    "has_prev": false
  }
}
```

### Get Content by ID

```http
GET /api/content/{id}
```

**Example:**
```http
GET /api/content/cnt_123456789
Authorization: Bearer YOUR_API_TOKEN
```

### Get Content by Slug

```http
GET /api/content/slug/{slug}
```

**Example:**
```http
GET /api/content/slug/getting-started-with-quyil
```

### Create Content

```http
POST /api/content
Authorization: Bearer YOUR_API_TOKEN
Content-Type: application/json
```

**Request Body:**
```json
{
  "title": "My New Blog Post",
  "content": "# Hello World\n\nThis is my first blog post!",
  "type": "blog",
  "slug": "my-new-blog-post",
  "published": true,
  "route_path": "/blog/my-new-blog-post",
  "template_name": "blog-post",
  "show_in_nav": false,
  "featured_image_id": "img_123456",
  "category_ids": ["cat_123", "cat_456"],
  "tag_ids": ["tag_789", "tag_012"]
}
```

**Response:**
```json
{
  "id": "cnt_987654321",
  "title": "My New Blog Post",
  "slug": "my-new-blog-post",
  "created_at": "2024-01-16T09:15:00Z",
  "message": "Content created successfully"
}
```

### Update Content

```http
PUT /api/content/{id}
Authorization: Bearer YOUR_API_TOKEN
Content-Type: application/json
```

**Request Body (partial update):**
```json
{
  "title": "Updated Blog Post Title",
  "published": false,
  "category_ids": ["cat_123"]
}
```

### Delete Content

```http
DELETE /api/content/{id}
Authorization: Bearer YOUR_API_TOKEN
```

**Response:**
```json
{
  "message": "Content deleted successfully"
}
```

### Bulk Operations

#### Bulk Update
```http
PATCH /api/content/bulk
Authorization: Bearer YOUR_API_TOKEN
Content-Type: application/json
```

**Request Body:**
```json
{
  "ids": ["cnt_123", "cnt_456", "cnt_789"],
  "published": true,
  "category_ids": ["cat_123"]
}
```

#### Bulk Delete
```http
DELETE /api/content/bulk
Authorization: Bearer YOUR_API_TOKEN
Content-Type: application/json
```

**Request Body:**
```json
{
  "ids": ["cnt_123", "cnt_456", "cnt_789"]
}
```

## Media Management

### Media Object Structure

```json
{
  "id": "img_123456789",
  "original_name": "hero-image.jpg",
  "file_name": "abc123_hero-image.jpg",
  "file_path": "image/2024/01/original/abc123_hero-image.jpg",
  "url": "https://your-domain.com/media/image/2024/01/original/abc123_hero-image.jpg",
  "media_type": "image",
  "mime_type": "image/jpeg",
  "file_size": 245760,
  "width": 1200,
  "height": 800,
  "alt_text": "Hero image for blog post",
  "caption": "Beautiful landscape photo",
  "uploaded_by": "usr_123456",
  "thumbnails": {
    "small": "https://your-domain.com/media/image/2024/01/thumbnails/abc123_hero-image_small.jpg",
    "medium": "https://your-domain.com/media/image/2024/01/thumbnails/abc123_hero-image_medium.jpg",
    "large": "https://your-domain.com/media/image/2024/01/thumbnails/abc123_hero-image_large.jpg",
    "og": "https://your-domain.com/media/image/2024/01/thumbnails/abc123_hero-image_og.jpg"
  },
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

### Upload Media

```http
POST /api/media/upload
Authorization: Bearer YOUR_API_TOKEN
Content-Type: multipart/form-data
```

**Form Data:**
- `file` (file) - The media file to upload
- `alt_text` (string, optional) - Alt text for images
- `caption` (string, optional) - Caption for the media
- `generate_thumbnails` (boolean, optional, default: true) - Generate thumbnails for images

**Example with curl:**
```bash
curl -X POST \
  -H "Authorization: Bearer YOUR_API_TOKEN" \
  -F "file=@/path/to/image.jpg" \
  -F "alt_text=Hero image" \
  -F "caption=Beautiful landscape" \
  -F "generate_thumbnails=true" \
  https://your-domain.com/api/media/upload
```

**Response:**
```json
{
  "id": "img_123456789",
  "url": "https://your-domain.com/media/image/2024/01/original/abc123_image.jpg",
  "thumbnails": {
    "small": "https://your-domain.com/media/image/2024/01/thumbnails/abc123_image_small.jpg",
    "medium": "https://your-domain.com/media/image/2024/01/thumbnails/abc123_image_medium.jpg",
    "large": "https://your-domain.com/media/image/2024/01/thumbnails/abc123_image_large.jpg",
    "og": "https://your-domain.com/media/image/2024/01/thumbnails/abc123_image_og.jpg"
  },
  "message": "File uploaded successfully"
}
```

### List Media

```http
GET /api/media
Authorization: Bearer YOUR_API_TOKEN
```

**Query Parameters:**
- `type` (string, optional) - Filter by media type (`image`, `video`, `document`, `audio`)
- `limit` (integer, optional, default: 20) - Number of items per page
- `offset` (integer, optional, default: 0) - Pagination offset

### Get Media by ID

```http
GET /api/media/{id}
Authorization: Bearer YOUR_API_TOKEN
```

### Update Media Metadata

```http
PUT /api/media/{id}
Authorization: Bearer YOUR_API_TOKEN
Content-Type: application/json
```

**Request Body:**
```json
{
  "alt_text": "Updated alt text",
  "caption": "Updated caption"
}
```

### Delete Media

```http
DELETE /api/media/{id}
Authorization: Bearer YOUR_API_TOKEN
```

### Set Featured Image

```http
POST /api/content/{content_id}/featured-image
Authorization: Bearer YOUR_API_TOKEN
Content-Type: application/json
```

**Request Body:**
```json
{
  "media_id": "img_123456789"
}
```

## User Management

### User Object Structure

```json
{
  "id": "usr_123456789",
  "email": "user@example.com",
  "role": "editor",
  "first_name": "John",
  "last_name": "Doe",
  "display_name": "John Doe",
  "bio": "Content creator and writer",
  "website_url": "https://johndoe.com",
  "avatar_url": "https://your-domain.com/media/avatars/john-doe.jpg",
  "twitter_username": "johndoe",
  "linkedin_url": "https://linkedin.com/in/johndoe",
  "github_username": "johndoe",
  "created_at": "2024-01-10T08:00:00Z",
  "updated_at": "2024-01-15T12:30:00Z"
}
```

### List Users

```http
GET /api/users
Authorization: Bearer YOUR_API_TOKEN
```

**Query Parameters:**
- `role` (string, optional) - Filter by user role (`administrator`, `editor`, `subscriber`)
- `limit` (integer, optional, default: 20) - Number of items per page
- `offset` (integer, optional, default: 0) - Pagination offset

### Get User by ID

```http
GET /api/users/{id}
Authorization: Bearer YOUR_API_TOKEN
```

### Get Current User

```http
GET /api/users/me
Authorization: Bearer YOUR_API_TOKEN
```

### Update User

```http
PUT /api/users/{id}
Authorization: Bearer YOUR_API_TOKEN
Content-Type: application/json
```

**Request Body:**
```json
{
  "first_name": "Jane",
  "last_name": "Smith",
  "display_name": "Jane Smith",
  "bio": "Senior Content Editor",
  "website_url": "https://janesmith.com"
}
```

### Create User (Admin Only)

```http
POST /api/users
Authorization: Bearer YOUR_API_TOKEN
Content-Type: application/json
```

**Request Body:**
```json
{
  "email": "newuser@example.com",
  "password": "secure_password_123",
  "role": "editor",
  "first_name": "New",
  "last_name": "User"
}
```

### Update User Role (Admin Only)

```http
PATCH /api/users/{id}/role
Authorization: Bearer YOUR_API_TOKEN
Content-Type: application/json
```

**Request Body:**
```json
{
  "role": "administrator"
}
```

## Search and Discovery

### Text Search

Search content using PostgreSQL full-text search:

```http
POST /api/search
Content-Type: application/json
```

**Request Body:**
```json
{
  "query": "getting started tutorial",
  "type": "blog",
  "published_only": true,
  "limit": 10,
  "category_slug": "tutorials"
}
```

**Response:**
```json
{
  "results": [
    {
      "content": {
        "id": "cnt_123456789",
        "title": "Getting Started with Quyil",
        "slug": "getting-started-with-quyil",
        "type": "blog"
      },
      "snippet": "Learn how to get started with Quyil CMS tutorial...",
      "rank": 0.8567
    }
  ],
  "total": 5,
  "query": "getting started tutorial"
}
```

### Vector Search (Semantic Search)

Search content using AI embeddings for semantic similarity:

```http
POST /api/search/vector
Authorization: Bearer YOUR_API_TOKEN
Content-Type: application/json
```

**Request Body:**
```json
{
  "query": "how to set up a blog",
  "limit": 5,
  "published_only": true
}
```

**Response:**
```json
{
  "results": [
    {
      "content": {
        "id": "cnt_123456789",
        "title": "Blog Setup Guide",
        "slug": "blog-setup-guide"
      },
      "similarity": 0.92,
      "snippet": "Complete guide to setting up your blog..."
    }
  ],
  "total": 3,
  "query": "how to set up a blog"
}
```

## Categories and Tags

### Category Object Structure

```json
{
  "id": "cat_123456789",
  "name": "Tutorials",
  "slug": "tutorials",
  "description": "Step-by-step tutorials and guides",
  "parent_id": null,
  "color": "#3B82F6",
  "children": [
    {
      "id": "cat_987654321",
      "name": "Beginner Tutorials",
      "slug": "beginner-tutorials",
      "parent_id": "cat_123456789"
    }
  ],
  "created_at": "2024-01-10T08:00:00Z",
  "updated_at": "2024-01-15T12:30:00Z"
}
```

### Categories

#### List Categories
```http
GET /api/categories
```

**Query Parameters:**
- `parent_id` (string, optional) - Filter by parent category
- `limit` (integer, optional, default: 50) - Number of items per page
- `offset` (integer, optional, default: 0) - Pagination offset

#### Get Category by ID
```http
GET /api/categories/{id}
```

#### Get Category by Slug
```http
GET /api/categories/slug/{slug}
```

#### Create Category
```http
POST /api/categories
Authorization: Bearer YOUR_API_TOKEN
Content-Type: application/json
```

**Request Body:**
```json
{
  "name": "New Category",
  "slug": "new-category",
  "description": "Description of the new category",
  "parent_id": "cat_123456",
  "color": "#10B981"
}
```

#### Update Category
```http
PUT /api/categories/{id}
Authorization: Bearer YOUR_API_TOKEN
```

#### Delete Category
```http
DELETE /api/categories/{id}
Authorization: Bearer YOUR_API_TOKEN
```

### Tags

#### List Tags
```http
GET /api/tags
```

**Query Parameters:**
- `popular` (boolean, optional) - Get popular tags by usage count
- `limit` (integer, optional, default: 50) - Number of items per page
- `offset` (integer, optional, default: 0) - Pagination offset

#### Get Tag by ID
```http
GET /api/tags/{id}
```

#### Get Tag by Slug
```http
GET /api/tags/slug/{slug}
```

#### Create Tag
```http
POST /api/tags
Authorization: Bearer YOUR_API_TOKEN
Content-Type: application/json
```

**Request Body:**
```json
{
  "name": "React",
  "slug": "react",
  "description": "React.js related content",
  "color": "#61DAFB"
}
```

#### Get Popular Tags
```http
GET /api/tags/popular?limit=20
```

## SEO and Feeds

### Sitemap

#### Get Sitemap Index
```http
GET /sitemap.xml
```

#### Get Sitemap for Content Type
```http
GET /sitemap-{type}.xml
```
Where `{type}` is `blogs`, `pages`, etc.

### RSS Feeds

#### Main RSS Feed
```http
GET /feed.xml
```

#### Blog RSS Feed
```http
GET /blog/feed.xml
```

#### Category RSS Feed
```http
GET /category/{slug}/feed.xml
```

#### Tag RSS Feed
```http
GET /tag/{slug}/feed.xml
```

### Robots.txt

```http
GET /robots.txt
```

## Model Context Protocol (MCP)

Quyil CMS supports the Model Context Protocol for AI agent integration with ChatGPT and Claude.

### MCP Manifest

```http
GET /.well-known/mcp.json
```

**Response:**
```json
{
  "openapi": "3.1.0",
  "info": {
    "title": "Quyil CMS MCP API",
    "version": "1.0.0",
    "description": "Model Context Protocol API for Quyil CMS"
  },
  "servers": [
    {
      "url": "https://your-domain.com/api/mcp",
      "description": "Production MCP Server"
    }
  ],
  "components": {
    "securitySchemes": {
      "bearerAuth": {
        "type": "http",
        "scheme": "bearer"
      }
    }
  },
  "tools": [
    {
      "name": "create_content",
      "description": "Create new blog posts or pages",
      "parameters": {
        "type": "object",
        "properties": {
          "title": {"type": "string"},
          "content": {"type": "string"},
          "type": {"type": "string", "enum": ["blog", "page"]}
        }
      }
    },
    {
      "name": "search_content",
      "description": "Search existing content",
      "parameters": {
        "type": "object",
        "properties": {
          "query": {"type": "string"},
          "type": {"type": "string"}
        }
      }
    }
  ]
}
```

### MCP Endpoints

#### List Content (MCP)
```http
GET /api/mcp/content
Authorization: Bearer YOUR_API_TOKEN
```

#### Create Content (MCP)
```http
POST /api/mcp/content
Authorization: Bearer YOUR_API_TOKEN
Content-Type: application/json
```

**Request Body:**
```json
{
  "title": "AI-Generated Blog Post",
  "content": "# Introduction\n\nThis content was created by an AI agent...",
  "type": "blog",
  "published": false
}
```

#### Search Content (MCP)
```http
POST /api/mcp/search
Authorization: Bearer YOUR_API_TOKEN
```

#### Manage Users (MCP)
```http
GET /api/mcp/users
POST /api/mcp/users
PUT /api/mcp/users/{id}
Authorization: Bearer YOUR_API_TOKEN
```

## Template Management

### List Available Templates

```http
GET /api/templates
Authorization: Bearer YOUR_API_TOKEN
```

### Get Active Template

```http
GET /api/templates/active
Authorization: Bearer YOUR_API_TOKEN
```

### Set Active Template

```http
POST /api/templates/active
Authorization: Bearer YOUR_API_TOKEN
Content-Type: application/json
```

**Request Body:**
```json
{
  "template_name": "modern-blog-theme"
}
```

### Upload Template

```http
POST /api/templates/upload
Authorization: Bearer YOUR_API_TOKEN
Content-Type: multipart/form-data
```

**Form Data:**
- `template` (file) - Template archive (.zip file)
- `name` (string) - Template name

## Error Handling

### HTTP Status Codes

- `200` - OK
- `201` - Created
- `204` - No Content
- `400` - Bad Request
- `401` - Unauthorized
- `403` - Forbidden
- `404` - Not Found
- `409` - Conflict
- `422` - Unprocessable Entity
- `429` - Too Many Requests
- `500` - Internal Server Error

### Error Response Format

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Title is required and cannot be empty",
    "details": {
      "field": "title",
      "value": "",
      "constraint": "required"
    },
    "request_id": "req_123456789"
  }
}
```

### Common Error Codes

- `AUTHENTICATION_REQUIRED` - API token missing or invalid
- `INSUFFICIENT_PERMISSIONS` - User lacks required permissions
- `VALIDATION_ERROR` - Request data validation failed
- `RESOURCE_NOT_FOUND` - Requested resource doesn't exist
- `DUPLICATE_RESOURCE` - Resource already exists (e.g., slug conflict)
- `RATE_LIMIT_EXCEEDED` - Too many requests
- `INTERNAL_ERROR` - Server error

## Rate Limiting

### Rate Limits

- **Authenticated requests**: 1000 requests per hour per API token
- **Unauthenticated requests**: 100 requests per hour per IP
- **Media uploads**: 50 uploads per hour per API token
- **Search requests**: 200 requests per hour per IP

### Rate Limit Headers

```http
X-RateLimit-Limit: 1000
X-RateLimit-Remaining: 987
X-RateLimit-Reset: 1642695600
Retry-After: 3600
```

## Examples

### Complete Blog Post Creation Workflow

```javascript
// 1. Upload featured image
const formData = new FormData();
formData.append('file', imageFile);
formData.append('alt_text', 'Hero image for blog post');

const imageResponse = await fetch('/api/media/upload', {
  method: 'POST',
  headers: {
    'Authorization': 'Bearer YOUR_API_TOKEN'
  },
  body: formData
});

const imageData = await imageResponse.json();

// 2. Create blog post
const postData = {
  title: 'Getting Started with Quyil CMS',
  content: `# Getting Started with Quyil CMS

Welcome to this comprehensive guide on using Quyil CMS...

## Features

- Headless architecture
- AI integration
- Vector search
- SEO optimized`,
  type: 'blog',
  slug: 'getting-started-with-quyil-cms',
  published: true,
  featured_image_id: imageData.id,
  category_ids: ['cat_tutorials'],
  tag_ids: ['tag_getting-started', 'tag_cms']
};

const postResponse = await fetch('/api/content', {
  method: 'POST',
  headers: {
    'Authorization': 'Bearer YOUR_API_TOKEN',
    'Content-Type': 'application/json'
  },
  body: JSON.stringify(postData)
});

const postResult = await postResponse.json();
console.log('Blog post created:', postResult.id);
```

### Search Implementation

```javascript
// Text search
async function searchContent(query) {
  const response = await fetch('/api/search', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json'
    },
    body: JSON.stringify({
      query: query,
      type: 'blog',
      published_only: true,
      limit: 10
    })
  });
  
  return await response.json();
}

// Vector search (semantic)
async function semanticSearch(query) {
  const response = await fetch('/api/search/vector', {
    method: 'POST',
    headers: {
      'Authorization': 'Bearer YOUR_API_TOKEN',
      'Content-Type': 'application/json'
    },
    body: JSON.stringify({
      query: query,
      limit: 5,
      published_only: true
    })
  });
  
  return await response.json();
}

// Usage
const textResults = await searchContent('tutorial guide');
const semanticResults = await semanticSearch('how to create content');
```

### MCP Integration Example

```javascript
// AI Agent using MCP to create content
async function createContentWithAI(prompt) {
  const response = await fetch('/api/mcp/content', {
    method: 'POST',
    headers: {
      'Authorization': 'Bearer YOUR_MCP_TOKEN',
      'Content-Type': 'application/json'
    },
    body: JSON.stringify({
      title: `AI Generated: ${prompt}`,
      content: `# ${prompt}

This content was generated by an AI agent using the MCP protocol.

[AI-generated content based on: ${prompt}]`,
      type: 'blog',
      published: false // Draft for review
    })
  });
  
  return await response.json();
}
```

### Pagination Helper

```javascript
class QuyilAPI {
  constructor(baseUrl, apiToken) {
    this.baseUrl = baseUrl;
    this.apiToken = apiToken;
  }

  async getAllContent(type = null, batchSize = 50) {
    let allContent = [];
    let offset = 0;
    let hasMore = true;

    while (hasMore) {
      const url = new URL(`${this.baseUrl}/api/content`);
      url.searchParams.set('limit', batchSize);
      url.searchParams.set('offset', offset);
      if (type) url.searchParams.set('type', type);

      const response = await fetch(url, {
        headers: {
          'Authorization': `Bearer ${this.apiToken}`
        }
      });

      const data = await response.json();
      allContent = allContent.concat(data.content);
      
      hasMore = data.pagination.has_next;
      offset += batchSize;
    }

    return allContent;
  }
}

// Usage
const api = new QuyilAPI('https://your-domain.com', 'YOUR_API_TOKEN');
const allBlogPosts = await api.getAllContent('blog');
```

## SDK and Libraries

### Official SDKs

- **JavaScript/TypeScript**: `@quyil/js-sdk`
- **Python**: `quyil-python`
- **Go**: `github.com/quyil/go-sdk`

### Community Libraries

- **PHP**: `quyil/php-client`
- **Ruby**: `quyil-ruby`

### Installation

```bash
# JavaScript/Node.js
npm install @quyil/js-sdk

# Python
pip install quyil-python

# Go
go get github.com/quyil/go-sdk
```

## Support and Resources

- **Documentation**: [https://docs.quyil.cms](https://docs.quyil.cms)
- **GitHub Issues**: [https://github.com/rptony/quyil/issues](https://github.com/rptony/quyil/issues)
- **Discord Community**: [https://discord.gg/VPf23YBc36](https://discord.gg/VPf23YBc36)
- **Email Support**: support@quyil.cms

## Changelog

### v1.0.0 (Current)
- Initial API release
- Full CRUD operations for content, media, users
- Text and vector search
- MCP support
- Categories and tags
- SEO features

---

*This documentation is for Quyil CMS API v1.0.0. For the latest updates, visit our [GitHub repository](https://github.com/rptony/quyil).*