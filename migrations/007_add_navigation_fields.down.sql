-- Remove navigation and routing fields from content table
DROP INDEX IF EXISTS idx_content_homepage;
DROP INDEX IF EXISTS idx_content_navigation;
DROP INDEX IF EXISTS idx_content_route_path;

ALTER TABLE content DROP COLUMN IF EXISTS is_listing_page;
ALTER TABLE content DROP COLUMN IF EXISTS is_homepage;
ALTER TABLE content DROP COLUMN IF EXISTS nav_parent_id;
ALTER TABLE content DROP COLUMN IF EXISTS nav_order;
ALTER TABLE content DROP COLUMN IF EXISTS show_in_nav;
ALTER TABLE content DROP COLUMN IF EXISTS template_name;
ALTER TABLE content DROP COLUMN IF EXISTS route_path;