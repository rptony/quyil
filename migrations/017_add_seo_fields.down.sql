-- Remove SEO-related site settings
DELETE FROM site_settings WHERE key IN (
    'robots_txt_rules',
    'enable_structured_data', 
    'feed_excerpt_length',
    'default_changefreq',
    'site_author',
    'site_publisher',
    'default_meta_robots'
);

-- Remove SEO fields from content table
ALTER TABLE content DROP COLUMN IF EXISTS canonical_url;
ALTER TABLE content DROP COLUMN IF EXISTS is_syndicated;
ALTER TABLE content DROP COLUMN IF EXISTS original_source_url;
ALTER TABLE content DROP COLUMN IF EXISTS meta_robots;