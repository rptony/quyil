-- queries.sql
-- Central SQL query repository for Quyil CMS
-- Uses goyesql named query format

-- ============================================================================
-- SITEMAP QUERIES
-- ============================================================================

-- name: sitemap_get_all_content
-- Get all published content for sitemap generation
SELECT slug, type, route_path, updated_at, is_syndicated
FROM content 
WHERE published = true
ORDER BY updated_at DESC;

-- name: sitemap_get_blog_posts
-- Get all published blog posts for blog sitemap
SELECT slug, route_path, updated_at
FROM content 
WHERE published = true AND type = 'blog' AND is_syndicated = false
ORDER BY updated_at DESC;

-- name: sitemap_get_pages
-- Get all published pages for page sitemap
SELECT slug, route_path, updated_at
FROM content 
WHERE published = true AND type = 'page' AND is_syndicated = false
ORDER BY updated_at DESC;

-- name: sitemap_get_last_modified
-- Get the most recent update time for sitemap index
SELECT MAX(updated_at) 
FROM content 
WHERE published = true AND is_syndicated = false;

-- name: sitemap_get_content_count
-- Get total count of published, non-syndicated content
SELECT COUNT(*) 
FROM content 
WHERE published = true AND is_syndicated = false;

-- ============================================================================
-- EMBEDDING QUERIES
-- ============================================================================

-- name: embedding_store_vector
-- Store content vector embedding for a specific chunk
INSERT INTO content_vectors (content_id, chunk_index, embedding, chunk_text, total_chunks)
VALUES ($1, $2, $3::vector, $4, $5)
ON CONFLICT (content_id, chunk_index) 
DO UPDATE SET 
    embedding = EXCLUDED.embedding,
    chunk_text = EXCLUDED.chunk_text,
    total_chunks = EXCLUDED.total_chunks;

-- name: embedding_delete_vector
-- Delete content vector by content ID
DELETE FROM content_vectors WHERE content_id = $1;

-- name: embedding_get_all_content
-- Get all published content for regenerating embeddings
SELECT id, title, markdown FROM content WHERE published = true;

-- name: embedding_similarity_search
-- Search content using vector similarity with cosine distance
SELECT 
    content_id, 
    (embedding <#> $1::vector) as distance,
    chunk_index,
    chunk_text,
    total_chunks
FROM content_vectors
WHERE (embedding <#> $1::vector) < 0.5
ORDER BY (embedding <#> $1::vector) ASC
LIMIT $2;

-- ============================================================================
-- AUTH QUERIES
-- ============================================================================

-- name: auth_get_user_by_id
-- Get user by ID
SELECT id, email, role, first_name, last_name, display_name, bio, 
       website_url, avatar_url, twitter_username, linkedin_url, 
       github_username, created_at, updated_at
FROM users 
WHERE id = $1;

-- name: auth_get_user_by_email
-- Get user by email (public profile, no password)
SELECT id, email, role, first_name, last_name, display_name, 
       bio, website_url, avatar_url, twitter_username, linkedin_url, 
       github_username, created_at, updated_at
FROM users 
WHERE email = $1;

-- name: auth_create_user
-- Create a new user
INSERT INTO users (email, password_hash, role) 
VALUES ($1, $2, $3) 
RETURNING id;

-- name: auth_update_user_role
-- Update user role
UPDATE users 
SET role = $2, updated_at = NOW()
WHERE id = $1;

-- name: auth_list_authors
-- List all users with author capabilities
SELECT id, email, role, first_name, last_name, display_name, bio, 
       website_url, avatar_url, twitter_username, linkedin_url, 
       github_username, created_at, updated_at
FROM users 
WHERE role IN ('administrator', 'editor')
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: auth_get_user_id_by_email
-- Get user ID by email for token operations
SELECT id FROM users WHERE email = $1;

-- ============================================================================
-- API TOKEN QUERIES
-- ============================================================================

-- name: token_create
-- Create a new API token
INSERT INTO api_tokens (user_id, name, token_hash, expires_at)
VALUES ($1, $2, $3, $4)
RETURNING id, created_at;

-- name: token_list_by_user
-- List all tokens for a user
SELECT id, user_id, name, last_used_at, expires_at, created_at
FROM api_tokens
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: token_get_by_hash
-- Get token by hash for validation
SELECT t.user_id, t.expires_at, u.role
FROM api_tokens t
JOIN users u ON t.user_id = u.id
WHERE t.token_hash = $1
  AND (t.expires_at IS NULL OR t.expires_at > NOW());

-- name: token_revoke
-- Revoke an API token
DELETE FROM api_tokens WHERE id = $1 AND user_id = $2;

-- name: token_update_last_used
-- Update token last used timestamp
UPDATE api_tokens 
SET last_used_at = NOW()
WHERE token_hash = $1;

-- name: token_revoke_by_id
-- Revoke an API token by ID (admin function)
DELETE FROM api_tokens WHERE id = $1;

-- name: auth_check_user_exists
-- Check if user exists by email
SELECT id FROM users WHERE email = $1;

-- name: auth_list_users
-- List users with pagination
SELECT id, email, role, first_name, last_name, display_name, bio, 
       website_url, avatar_url, twitter_username, linkedin_url, 
       github_username, created_at, updated_at
FROM users 
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: auth_count_users
-- Count total users
SELECT COUNT(*) FROM users;

-- ============================================================================
-- CONTENT QUERIES - BASIC CRUD
-- ============================================================================

-- name: content_create
-- Create a new content item
INSERT INTO content (
    id, title, slug, markdown, html, type, author_id, published, 
    route_path, template_name, show_in_nav, nav_order, nav_parent_id, 
    is_homepage, is_listing_page, listing_type, listing_limit, 
    featured_image_id, created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, NOW(), NOW()
)
RETURNING id, created_at, updated_at;

-- name: content_get_by_id
-- Get content by ID
SELECT id, title, slug, markdown, html, type, author_id, published, 
    route_path, template_name, show_in_nav, nav_order, nav_parent_id,
    is_homepage, is_listing_page, listing_type, listing_limit, 
    featured_image_id, canonical_url, is_syndicated, original_source_url, 
    meta_robots, created_at, updated_at
FROM content 
WHERE id = $1;

-- name: content_get_by_slug
-- Get content by slug
SELECT id, title, slug, markdown, html, type, author_id, published, 
    route_path, template_name, show_in_nav, nav_order, nav_parent_id,
    is_homepage, is_listing_page, listing_type, listing_limit, 
    featured_image_id, canonical_url, is_syndicated, original_source_url, 
    meta_robots, created_at, updated_at
FROM content 
WHERE slug = $1;

-- name: content_get_by_route
-- Get content by route path
SELECT id, title, slug, markdown, html, type, author_id, published, 
    route_path, template_name, show_in_nav, nav_order, nav_parent_id,
    is_homepage, is_listing_page, listing_type, listing_limit, 
    featured_image_id, canonical_url, is_syndicated, original_source_url, 
    meta_robots, created_at, updated_at
FROM content 
WHERE route_path = $1 AND published = true;

-- name: content_get_homepage
-- Get homepage content
SELECT id, title, slug, markdown, html, type, author_id, published, 
    route_path, template_name, show_in_nav, nav_order, nav_parent_id,
    is_homepage, is_listing_page, listing_type, listing_limit, 
    featured_image_id, canonical_url, is_syndicated, original_source_url, 
    meta_robots, created_at, updated_at
FROM content 
WHERE is_homepage = true AND published = true
LIMIT 1;

-- name: content_delete
-- Delete content by ID
DELETE FROM content WHERE id = $1;

-- name: content_clear_homepage
-- Clear existing homepage flag
UPDATE content SET is_homepage = false WHERE is_homepage = true;

-- name: content_check_slug_exists
-- Check if a slug already exists (excluding a specific ID)
SELECT EXISTS(
    SELECT 1 FROM content 
    WHERE slug = $1 AND ($2 = '' OR id != $2)
);

-- ============================================================================
-- CONTENT QUERIES - LISTING
-- ============================================================================

-- name: content_list_blogs
-- List blog posts with pagination
SELECT c.id, c.title, c.slug, c.markdown, c.html, c.type, c.author_id, c.published, 
    c.route_path, c.template_name, c.show_in_nav, c.nav_order, c.nav_parent_id,
    c.is_homepage, c.is_listing_page, c.listing_type, c.listing_limit, 
    c.featured_image_id, c.canonical_url, c.is_syndicated, c.original_source_url, 
    c.meta_robots, c.created_at, c.updated_at
FROM content c
WHERE c.type = 'blog' AND c.published = true
ORDER BY c.created_at DESC
LIMIT $1 OFFSET $2;

-- name: content_list_pages
-- List pages with pagination
SELECT c.id, c.title, c.slug, c.markdown, c.html, c.type, c.author_id, c.published, 
    c.route_path, c.template_name, c.show_in_nav, c.nav_order, c.nav_parent_id,
    c.is_homepage, c.is_listing_page, c.listing_type, c.listing_limit, 
    c.featured_image_id, c.canonical_url, c.is_syndicated, c.original_source_url, 
    c.meta_robots, c.created_at, c.updated_at
FROM content c
WHERE c.type = 'page' AND c.published = true
ORDER BY c.created_at DESC
LIMIT $1 OFFSET $2;

-- name: content_list_all
-- List all content with optional filters
SELECT c.id, c.title, c.slug, c.markdown, c.html, c.type, c.author_id, c.published, 
    c.route_path, c.template_name, c.show_in_nav, c.nav_order, c.nav_parent_id,
    c.is_homepage, c.is_listing_page, c.listing_type, c.listing_limit, 
    c.featured_image_id, c.canonical_url, c.is_syndicated, c.original_source_url, 
    c.meta_robots, c.created_at, c.updated_at
FROM content c
WHERE c.published = true
ORDER BY c.created_at DESC
LIMIT $1 OFFSET $2;

-- name: content_list_nav_items
-- Get content items that should appear in navigation
SELECT id, title, slug, route_path, nav_order, nav_parent_id, type
FROM content
WHERE published = true AND show_in_nav = true
ORDER BY nav_order ASC, created_at DESC;

-- ============================================================================
-- CONTENT QUERIES - SEARCH
-- ============================================================================

-- name: content_search_vector
-- Search content using vector similarity
SELECT c.id, c.title, c.slug, c.markdown, c.html, c.type, c.author_id, c.published, 
    c.route_path, c.template_name, c.show_in_nav, c.nav_order, c.nav_parent_id,
    c.is_homepage, c.is_listing_page, c.listing_type, c.listing_limit, 
    c.featured_image_id, c.canonical_url, c.is_syndicated, c.original_source_url, 
    c.meta_robots, c.created_at, c.updated_at,
    1 - (cv.embedding <=> $1) AS similarity
FROM content c
JOIN content_vectors cv ON c.id = cv.content_id
WHERE c.published = $2
ORDER BY cv.embedding <=> $1
LIMIT $3;

-- name: content_reprocess_get_all
-- Get all content for HTML reprocessing
SELECT id, markdown FROM content;

-- name: content_reprocess_update_html
-- Update HTML content for reprocessing
UPDATE content SET html = $1, updated_at = NOW() WHERE id = $2;

-- ============================================================================
-- CONTENT QUERIES - RELATIONS
-- ============================================================================

-- name: content_get_categories
-- Get categories for a content item
SELECT c.id, c.name, c.slug, c.description, c.parent_id, c.color, c.created_at, c.updated_at
FROM categories c
JOIN content_categories cc ON c.id = cc.category_id
WHERE cc.content_id = $1
ORDER BY c.name;

-- name: content_get_tags
-- Get tags for a content item
SELECT t.id, t.name, t.slug, t.description, t.color, t.created_at, t.updated_at
FROM tags t
JOIN content_tags ct ON t.id = ct.tag_id
WHERE ct.content_id = $1
ORDER BY t.name;

-- name: content_assign_category
-- Assign a category to content
INSERT INTO content_categories (content_id, category_id)
VALUES ($1, $2)
ON CONFLICT (content_id, category_id) DO NOTHING;

-- name: content_assign_tag
-- Assign a tag to content
INSERT INTO content_tags (content_id, tag_id)
VALUES ($1, $2)
ON CONFLICT (content_id, tag_id) DO NOTHING;

-- name: content_clear_categories
-- Clear all categories from content
DELETE FROM content_categories WHERE content_id = $1;

-- name: content_clear_tags
-- Clear all tags from content
DELETE FROM content_tags WHERE content_id = $1;

-- name: content_text_search
-- Text search using PostgreSQL full-text search
SELECT c.id, c.title, c.slug, c.markdown, c.html, c.type, c.author_id, c.published, 
    c.route_path, c.template_name, c.show_in_nav, c.nav_order, c.nav_parent_id,
    c.is_homepage, c.is_listing_page, c.listing_type, c.listing_limit, 
    c.featured_image_id, c.canonical_url, c.is_syndicated, c.original_source_url, 
    c.meta_robots, c.created_at, c.updated_at,
    ts_rank(to_tsvector('english', c.title || ' ' || c.markdown), plainto_tsquery('english', $1)) as rank
FROM content c
WHERE to_tsvector('english', c.title || ' ' || c.markdown) @@ plainto_tsquery('english', $1)
ORDER BY rank DESC, c.created_at DESC
LIMIT $2;

-- ============================================================================
-- CATEGORY QUERIES
-- ============================================================================

-- name: category_create
-- Create a new category
INSERT INTO categories (id, name, slug, description, parent_id, color, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
RETURNING id, created_at, updated_at;

-- name: category_get_by_id
-- Get category by ID
SELECT id, name, slug, description, parent_id, color, created_at, updated_at
FROM categories
WHERE id = $1;

-- name: category_get_by_slug
-- Get category by slug
SELECT id, name, slug, description, parent_id, color, created_at, updated_at
FROM categories
WHERE slug = $1;

-- name: category_list
-- List categories with optional parent filter
SELECT id, name, slug, description, parent_id, color, created_at, updated_at
FROM categories
WHERE ($1::text IS NULL OR parent_id = $1)
ORDER BY name
LIMIT $2 OFFSET $3;

-- name: category_delete
-- Delete a category
DELETE FROM categories WHERE id = $1;

-- name: category_check_slug_exists
-- Check if a category slug already exists
SELECT EXISTS(SELECT 1 FROM categories WHERE slug = $1 AND id != $2);

-- name: category_get_children
-- Get child categories for a parent
SELECT id, name, slug, description, parent_id, color, created_at, updated_at
FROM categories 
WHERE parent_id = $1 
ORDER BY name ASC;

-- name: category_delete_content_relations
-- Remove category from all content
DELETE FROM content_categories WHERE category_id = $1;

-- ============================================================================
-- TAG QUERIES
-- ============================================================================

-- name: tag_create
-- Create a new tag
INSERT INTO tags (id, name, slug, description, color, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
RETURNING id, created_at, updated_at;

-- name: tag_get_by_id
-- Get tag by ID
SELECT id, name, slug, description, color, created_at, updated_at
FROM tags
WHERE id = $1;

-- name: tag_get_by_slug
-- Get tag by slug
SELECT id, name, slug, description, color, created_at, updated_at
FROM tags
WHERE slug = $1;

-- name: tag_list
-- List tags with pagination
SELECT id, name, slug, description, color, created_at, updated_at
FROM tags
ORDER BY name
LIMIT $1 OFFSET $2;

-- name: tag_delete
-- Delete a tag
DELETE FROM tags WHERE id = $1;

-- name: tag_check_slug_exists
-- Check if a tag slug already exists
SELECT EXISTS(SELECT 1 FROM tags WHERE slug = $1 AND id != $2);

-- name: tag_delete_content_relations
-- Remove tag from all content
DELETE FROM content_tags WHERE tag_id = $1;

-- name: tag_get_content_count
-- Get content count for all tags
SELECT t.id, COUNT(ct.content_id) as content_count
FROM tags t
LEFT JOIN content_tags ct ON t.id = ct.tag_id
GROUP BY t.id;

-- name: tag_get_popular
-- Get popular tags by content count
SELECT t.id, t.name, t.slug, t.description, t.color, t.created_at, t.updated_at,
    COUNT(ct.content_id) as content_count
FROM tags t
LEFT JOIN content_tags ct ON t.id = ct.tag_id
LEFT JOIN content c ON ct.content_id = c.id AND c.published = true
GROUP BY t.id, t.name, t.slug, t.description, t.color, t.created_at, t.updated_at
ORDER BY content_count DESC, t.name ASC
LIMIT $1;

-- ============================================================================
-- MEDIA QUERIES
-- ============================================================================

-- name: media_create
-- Create a new media record
INSERT INTO media_files (
    id, original_name, file_name, file_path, url, media_type, 
    mime_type, file_size, width, height, alt_text, caption, uploaded_by, created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, NOW(), NOW()
)
RETURNING id, created_at, updated_at;

-- name: media_get_by_id
-- Get media by ID
SELECT id, original_name, file_name, file_path, url, media_type, mime_type, 
       file_size, width, height, alt_text, caption, uploaded_by, created_at, updated_at
FROM media_files
WHERE id = $1;

-- name: media_list
-- List media with optional type filter and pagination
SELECT id, original_name, file_name, file_path, url, media_type, mime_type, 
       file_size, width, height, alt_text, caption, uploaded_by, created_at, updated_at
FROM media_files
WHERE ($1::text IS NULL OR media_type LIKE $1 || '%')
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: media_update
-- Update media metadata
UPDATE media_files
SET file_name = $2, 
    file_path = $3, 
    url = $4, 
    alt_text = $5, 
    caption = $6, 
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1;

-- name: media_delete
-- Delete a media record
DELETE FROM media_files WHERE id = $1;

-- name: media_set_featured_image
-- Set featured image for content
UPDATE content
SET featured_image_id = $2,
    updated_at = NOW()
WHERE id = $1;

-- name: media_save_to_database
-- Save media file to database
INSERT INTO media_files (id, original_name, file_name, file_path, url, media_type, 
                         mime_type, file_size, width, height, alt_text, caption, uploaded_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13);

-- name: media_load_thumbnails
-- Load thumbnails for a media file
SELECT size_name, url, width, height
FROM media_thumbnails 
WHERE media_file_id = $1;

-- name: media_save_thumbnail
-- Save thumbnail with dimensions
INSERT INTO media_thumbnails (media_file_id, size_name, file_path, url, width, height)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (media_file_id, size_name) 
DO UPDATE SET url = EXCLUDED.url, file_path = EXCLUDED.file_path, width = EXCLUDED.width, height = EXCLUDED.height;

-- ============================================================================
-- FEED QUERIES
-- ============================================================================

-- name: feed_get_recent_posts
-- Get recent posts for main RSS feed (all published, non-syndicated content)
SELECT c.id, c.title, c.slug, c.markdown, c.html, c.type, c.route_path, 
       c.created_at, c.featured_image_id,
       u.display_name as author_name, u.email as author_email
FROM content c
LEFT JOIN users u ON c.author_id = u.id
WHERE c.published = true AND c.is_syndicated = false
ORDER BY c.created_at DESC
LIMIT $1;

-- name: feed_get_blog_posts
-- Get recent blog posts for blog RSS feed
SELECT c.id, c.title, c.slug, c.markdown, c.html, c.route_path, 
       c.created_at, c.featured_image_id,
       u.display_name as author_name, u.email as author_email
FROM content c
LEFT JOIN users u ON c.author_id = u.id
WHERE c.published = true AND c.type = 'blog' AND c.is_syndicated = false
ORDER BY c.created_at DESC
LIMIT $1;

-- name: feed_get_category_posts
-- Get recent posts in a category for category feed
SELECT c.id, c.title, c.slug, c.markdown, c.html, c.type, c.route_path, 
       c.created_at, c.featured_image_id,
       u.display_name as author_name, u.email as author_email
FROM content c
LEFT JOIN users u ON c.author_id = u.id
JOIN content_categories cc ON c.id = cc.content_id
JOIN categories cat ON cc.category_id = cat.id
WHERE c.published = true AND c.is_syndicated = false AND cat.slug = $1
ORDER BY c.created_at DESC
LIMIT $2;

-- name: feed_get_tag_posts
-- Get recent posts with a tag for tag feed
SELECT c.id, c.title, c.slug, c.markdown, c.html, c.type, c.author_id, 
    c.published, c.route_path, c.created_at, c.updated_at,
    u.email as author_email, u.first_name, u.last_name, u.display_name
FROM content c
LEFT JOIN users u ON c.author_id = u.id
JOIN content_tags ct ON c.id = ct.content_id
JOIN tags t ON ct.tag_id = t.id
WHERE c.type = 'blog' AND c.published = true AND t.slug = $1
ORDER BY c.created_at DESC
LIMIT $2;

-- name: feed_get_last_build_date
-- Get the most recent update time for feed metadata
SELECT MAX(updated_at) FROM content WHERE type = 'blog' AND published = true;

-- name: feed_get_post_count
-- Get total count of published blog posts
SELECT COUNT(*) FROM content WHERE type = 'blog' AND published = true;

-- name: feed_get_content_categories
-- Get categories for a content item (used in feed generation)
SELECT c.name 
FROM categories c
JOIN content_categories cc ON c.id = cc.category_id
WHERE cc.content_id = $1
ORDER BY c.name;

-- name: feed_get_image_enclosure
-- Get image enclosure data for featured images
SELECT url, mime_type, file_size
FROM media_files
WHERE id = $1;

-- ============================================================================
-- SETTINGS QUERIES (Key-Value Store)
-- ============================================================================

-- name: settings_get
-- Get a setting value by key
SELECT value FROM site_settings WHERE key = $1;

-- name: settings_set
-- Set or update a setting value
INSERT INTO site_settings (key, value, updated_at) 
VALUES ($1, $2, NOW())
ON CONFLICT (key) 
DO UPDATE SET value = EXCLUDED.value, updated_at = NOW();

-- name: settings_delete
-- Delete a setting
DELETE FROM site_settings WHERE key = $1;

-- name: settings_list
-- List all settings
SELECT key, value, updated_at FROM site_settings ORDER BY key;