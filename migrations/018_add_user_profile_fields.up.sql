-- Add user profile fields for proper author attribution
ALTER TABLE users ADD COLUMN first_name VARCHAR(100);
ALTER TABLE users ADD COLUMN last_name VARCHAR(100);
ALTER TABLE users ADD COLUMN display_name VARCHAR(200);
ALTER TABLE users ADD COLUMN bio TEXT;
ALTER TABLE users ADD COLUMN website_url VARCHAR(255);
ALTER TABLE users ADD COLUMN avatar_url VARCHAR(255);

-- Add social media profile fields for structured data
ALTER TABLE users ADD COLUMN twitter_username VARCHAR(50);
ALTER TABLE users ADD COLUMN linkedin_url VARCHAR(255);
ALTER TABLE users ADD COLUMN github_username VARCHAR(50);

-- Add index for display name lookups
CREATE INDEX idx_users_display_name ON users(display_name);

-- Update existing users with display names based on email (temporary)
UPDATE users SET 
    display_name = CASE 
        WHEN first_name IS NOT NULL AND last_name IS NOT NULL THEN first_name || ' ' || last_name
        WHEN first_name IS NOT NULL THEN first_name
        ELSE split_part(email, '@', 1)  -- Use email username as fallback
    END
WHERE display_name IS NULL;