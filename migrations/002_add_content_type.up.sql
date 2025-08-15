-- Create content type enum
CREATE TYPE content_type AS ENUM ('page', 'blog');

-- Add type column to content table
ALTER TABLE content 
ADD COLUMN type content_type NOT NULL DEFAULT 'page';

-- Add index for type to optimize blog listing queries
CREATE INDEX idx_content_type ON content(type);

-- Add index for blog posts listing (type + published + created_at)
CREATE INDEX idx_content_blog_listing ON content(type, published, created_at DESC) 
WHERE type = 'blog';