-- Drop triggers
DROP TRIGGER IF EXISTS update_content_updated_at ON content;
DROP TRIGGER IF EXISTS update_users_updated_at ON users;

-- Drop function
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Drop indexes
DROP INDEX IF EXISTS idx_content_vectors_embedding;
DROP INDEX IF EXISTS idx_content_vectors_content;
DROP INDEX IF EXISTS idx_sessions_expires;
DROP INDEX IF EXISTS idx_sessions_token;
DROP INDEX IF EXISTS idx_content_published;
DROP INDEX IF EXISTS idx_content_author;
DROP INDEX IF EXISTS idx_content_slug;

-- Drop tables
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS content_vectors;
DROP TABLE IF EXISTS content;
DROP TABLE IF EXISTS users;

-- Drop types
DROP TYPE IF EXISTS user_role;

-- Extensions are left as they might be used by other schemas