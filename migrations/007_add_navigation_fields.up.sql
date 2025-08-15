-- Add navigation and routing fields to content table
ALTER TABLE content ADD COLUMN route_path VARCHAR(255) UNIQUE;
ALTER TABLE content ADD COLUMN template_name VARCHAR(100);
ALTER TABLE content ADD COLUMN show_in_nav BOOLEAN DEFAULT false;
ALTER TABLE content ADD COLUMN nav_order INTEGER DEFAULT 0;
ALTER TABLE content ADD COLUMN nav_parent_id UUID REFERENCES content(id);
ALTER TABLE content ADD COLUMN is_homepage BOOLEAN DEFAULT false;
ALTER TABLE content ADD COLUMN is_listing_page BOOLEAN DEFAULT false;

-- Create index for route lookups
CREATE INDEX idx_content_route_path ON content(route_path) WHERE route_path IS NOT NULL;
CREATE INDEX idx_content_navigation ON content(show_in_nav, nav_order) WHERE show_in_nav = true;
CREATE INDEX idx_content_homepage ON content(is_homepage) WHERE is_homepage = true;

-- Set default route paths for existing content based on slug
UPDATE content SET route_path = '/' || slug WHERE route_path IS NULL;

-- Make one content item the homepage (first blog post for demo)
UPDATE content SET is_homepage = true, route_path = '/' WHERE id = (
    SELECT id FROM content WHERE type = 'blog' ORDER BY created_at ASC LIMIT 1
);