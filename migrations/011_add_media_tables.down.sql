-- Drop trigger and function
DROP TRIGGER IF EXISTS update_media_files_updated_at ON media_files;
DROP FUNCTION IF EXISTS update_media_files_updated_at();

-- Drop indexes
DROP INDEX IF EXISTS idx_content_featured_image;
DROP INDEX IF EXISTS idx_media_thumbnails_media_file;
DROP INDEX IF EXISTS idx_media_files_created_at;
DROP INDEX IF EXISTS idx_media_files_uploaded_by;
DROP INDEX IF EXISTS idx_media_files_type;

-- Remove featured_image_id from content table
ALTER TABLE content DROP COLUMN IF EXISTS featured_image_id;

-- Drop tables
DROP TABLE IF EXISTS media_thumbnails;
DROP TABLE IF EXISTS media_files;