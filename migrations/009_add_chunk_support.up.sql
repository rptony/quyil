-- Add chunk support to content_vectors table
ALTER TABLE content_vectors ADD COLUMN chunk_index INTEGER DEFAULT 0;
ALTER TABLE content_vectors ADD COLUMN chunk_text TEXT;
ALTER TABLE content_vectors ADD COLUMN total_chunks INTEGER DEFAULT 1;

-- Update the unique constraint to include chunk_index
ALTER TABLE content_vectors DROP CONSTRAINT IF EXISTS content_vectors_content_id_key;
ALTER TABLE content_vectors ADD CONSTRAINT content_vectors_content_chunk_unique 
    UNIQUE (content_id, chunk_index);

-- Add index for efficient chunk-based queries
CREATE INDEX IF NOT EXISTS idx_content_vectors_content_chunks 
    ON content_vectors (content_id, chunk_index);