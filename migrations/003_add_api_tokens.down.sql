-- Drop indexes
DROP INDEX IF EXISTS idx_api_tokens_expires;
DROP INDEX IF EXISTS idx_api_tokens_hash;
DROP INDEX IF EXISTS idx_api_tokens_user;

-- Drop table
DROP TABLE IF EXISTS api_tokens;