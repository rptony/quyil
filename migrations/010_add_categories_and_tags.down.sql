-- Rollback categories and tags support

-- Drop triggers
DROP TRIGGER IF EXISTS update_categories_updated_at ON categories;
DROP TRIGGER IF EXISTS update_tags_updated_at ON tags;

-- Drop indexes
DROP INDEX IF EXISTS idx_categories_slug;
DROP INDEX IF EXISTS idx_categories_parent;
DROP INDEX IF EXISTS idx_tags_slug;
DROP INDEX IF EXISTS idx_content_categories_content;
DROP INDEX IF EXISTS idx_content_categories_category;
DROP INDEX IF EXISTS idx_content_tags_content;
DROP INDEX IF EXISTS idx_content_tags_tag;

-- Drop junction tables
DROP TABLE IF EXISTS content_tags;
DROP TABLE IF EXISTS content_categories;

-- Drop main tables
DROP TABLE IF EXISTS tags;
DROP TABLE IF EXISTS categories;