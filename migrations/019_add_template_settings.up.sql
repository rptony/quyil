-- Add template configuration to site_settings table
INSERT INTO site_settings (key, value) VALUES 
    ('active_template', 'default'),
    ('template_mappings', '{"home": "home.html", "blog": "blog.html", "page": "page.html", "contact": "contact.html", "blog_single": "blog-single.html"}')
ON CONFLICT (key) DO NOTHING;