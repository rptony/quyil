-- Drop site_settings table and related objects
DROP TRIGGER IF EXISTS site_settings_update_timestamp ON site_settings;
DROP FUNCTION IF EXISTS update_site_settings_updated_at();
DROP TABLE IF EXISTS site_settings;