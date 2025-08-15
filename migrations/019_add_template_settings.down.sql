-- Remove template configuration from site_settings table
DELETE FROM site_settings WHERE key IN ('active_template', 'template_mappings');