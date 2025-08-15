-- Rollback chunk support
DROP INDEX IF EXISTS idx_content_vectors_content_chunks;
ALTER TABLE content_vectors DROP CONSTRAINT IF EXISTS content_vectors_content_chunk_unique;
ALTER TABLE content_vectors DROP COLUMN IF EXISTS total_chunks;
ALTER TABLE content_vectors DROP COLUMN IF EXISTS chunk_text;
ALTER TABLE content_vectors DROP COLUMN IF EXISTS chunk_index;

-- Restore original constraint if needed
ALTER TABLE content_vectors ADD CONSTRAINT content_vectors_content_id_key UNIQUE (content_id);