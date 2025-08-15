-- Remove listing configuration fields
ALTER TABLE content DROP COLUMN listing_type;
ALTER TABLE content DROP COLUMN listing_limit;