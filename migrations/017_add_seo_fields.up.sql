-- Add SEO fields to content table for canonical URLs and cross-posting protection
ALTER TABLE content ADD COLUMN canonical_url VARCHAR(255);
ALTER TABLE content ADD COLUMN is_syndicated BOOLEAN DEFAULT FALSE;
ALTER TABLE content ADD COLUMN original_source_url VARCHAR(255);
ALTER TABLE content ADD COLUMN meta_robots VARCHAR(100) DEFAULT 'index,follow';

-- Add SEO-related site settings
INSERT INTO site_settings (key, value) VALUES 
    ('robots_txt_rules', ''),
    ('enable_structured_data', 'true'),
    ('feed_excerpt_length', '300'),
    ('default_changefreq', 'weekly'),
    ('site_author', ''),
    ('site_publisher', ''),
    ('default_meta_robots', 'index,follow')
ON CONFLICT (key) DO NOTHING;