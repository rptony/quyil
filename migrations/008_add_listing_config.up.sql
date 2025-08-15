-- Add listing configuration fields
ALTER TABLE content ADD COLUMN listing_type VARCHAR(50);
ALTER TABLE content ADD COLUMN listing_limit INTEGER DEFAULT 10;

-- Add comments for clarity
COMMENT ON COLUMN content.listing_type IS 'Type of content to list: blog, page, or all';
COMMENT ON COLUMN content.listing_limit IS 'Maximum number of items to show in listing';