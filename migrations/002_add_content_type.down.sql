-- Drop indexes
DROP INDEX IF EXISTS idx_content_blog_listing;
DROP INDEX IF EXISTS idx_content_type;

-- Remove type column
ALTER TABLE content DROP COLUMN IF EXISTS type;

-- Drop type enum
DROP TYPE IF EXISTS content_type;