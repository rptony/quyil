package embedding

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/rptony/quyil/internal/config"
	"github.com/sashabaranov/go-openai"
)

// Vector represents a vector embedding
type Vector []float32

// ContentEmbedding represents a content embedding stored in the database
type ContentEmbedding struct {
	ID        string    `json:"id"`
	ContentID string    `json:"content_id"`
	Embedding Vector    `json:"embedding"`
	CreatedAt time.Time `json:"created_at"`
}

// SearchResult represents a search result with similarity score
type SearchResult struct {
	ContentID   string  `json:"content_id"`
	Similarity  float32 `json:"similarity"`
	ChunkIndex  int     `json:"chunk_index"`
	ChunkText   string  `json:"chunk_text,omitempty"`
	TotalChunks int     `json:"total_chunks"`
}

type Service struct {
	db      *sql.DB
	config  config.EmbeddingConfig
	openai  *openai.Client
	enabled bool
}

// NewService creates a new embedding service
func NewService(db *sql.DB, cfg config.EmbeddingConfig) *Service {
	s := &Service{
		db:      db,
		config:  cfg,
		enabled: cfg.Enabled,
	}

	// Initialize OpenAI client if enabled and configured
	if cfg.Enabled && cfg.Provider == "openai" && cfg.APIKey != "" {
		s.openai = openai.NewClient(cfg.APIKey)
	} else if cfg.Enabled {
		// Log warning if embeddings are enabled but not properly configured
		fmt.Printf("Warning: Embeddings enabled but not properly configured\n")
		s.enabled = false
	}

	return s
}

// IsEnabled returns whether the embedding service is enabled and configured
func (s *Service) IsEnabled() bool {
	return s.enabled
}

// GenerateEmbedding generates an embedding for the given text
func (s *Service) GenerateEmbedding(ctx context.Context, text string) (Vector, error) {
	if !s.enabled {
		return nil, fmt.Errorf("embedding service is not enabled")
	}

	if s.openai == nil {
		return nil, fmt.Errorf("OpenAI client not initialized")
	}

	// Clean and prepare text
	cleanText := s.prepareText(text)
	if cleanText == "" {
		return nil, fmt.Errorf("text is empty after cleaning")
	}

	// Create embedding request
	req := openai.EmbeddingRequest{
		Input: []string{cleanText},
		Model: openai.EmbeddingModel(s.config.Model),
	}

	// Generate embedding
	resp, err := s.openai.CreateEmbeddings(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to generate embedding: %w", err)
	}

	if len(resp.Data) == 0 {
		return nil, fmt.Errorf("no embedding data returned")
	}

	// Convert to our Vector type
	embedding := make(Vector, len(resp.Data[0].Embedding))
	copy(embedding, resp.Data[0].Embedding)

	return embedding, nil
}

// StoreContentEmbedding stores an embedding for content in the database (legacy single chunk)
func (s *Service) StoreContentEmbedding(contentID string, embedding Vector) error {
	return s.StoreContentChunkEmbedding(contentID, 0, embedding, "", 1)
}

// StoreContentChunkEmbedding stores an embedding for a specific chunk of content
func (s *Service) StoreContentChunkEmbedding(contentID string, chunkIndex int, embedding Vector, chunkText string, totalChunks int) error {
	if !s.enabled {
		return nil // Silently skip if not enabled
	}

	// Convert Vector to string format that pgvector expects: [0.1,0.2,0.3,...]
	vectorStr := s.VectorToString(embedding)

	// Insert or update embedding for this specific chunk
	query := `
		INSERT INTO content_vectors (content_id, chunk_index, embedding, chunk_text, total_chunks)
		VALUES ($1, $2, $3::vector, $4, $5)
		ON CONFLICT (content_id, chunk_index) 
		DO UPDATE SET 
			embedding = EXCLUDED.embedding,
			chunk_text = EXCLUDED.chunk_text,
			total_chunks = EXCLUDED.total_chunks`

	_, err := s.db.Exec(query, contentID, chunkIndex, vectorStr, chunkText, totalChunks)
	if err != nil {
		return fmt.Errorf("failed to store chunk embedding: %w", err)
	}

	return nil
}

// DeleteContentEmbeddings removes all embeddings for content (all chunks)
func (s *Service) DeleteContentEmbeddings(contentID string) error {
	if !s.enabled {
		return nil // Silently skip if not enabled
	}

	query := `DELETE FROM content_vectors WHERE content_id = $1`
	_, err := s.db.Exec(query, contentID)
	if err != nil {
		return fmt.Errorf("failed to delete embeddings for content %s: %w", contentID, err)
	}

	return nil
}

// GenerateAndStoreContentEmbedding generates and stores embeddings for content using chunking
func (s *Service) GenerateAndStoreContentEmbedding(ctx context.Context, contentID, title, content string) error {
	if !s.enabled {
		return nil // Silently skip if not enabled
	}

	// Delete existing embeddings for this content
	if err := s.DeleteContentEmbeddings(contentID); err != nil {
		return fmt.Errorf("failed to delete existing embeddings: %w", err)
	}

	// Prepare the full text for chunking
	fullText := s.combineContentForEmbedding(title, content)
	cleanText := s.prepareText(fullText)

	// Split into chunks (approximate 200 words per chunk for better precision)
	maxWordsPerChunk := 200
	chunks := s.chunkText(cleanText, maxWordsPerChunk)

	wordCount := len(strings.Fields(cleanText))
	fmt.Printf("Content %s: %d words → %d chunks (max %d words/chunk)\n", contentID, wordCount, len(chunks), maxWordsPerChunk)

	// Generate and store embedding for each chunk
	for i, chunk := range chunks {
		embedding, err := s.GenerateEmbedding(ctx, chunk)
		if err != nil {
			return fmt.Errorf("failed to generate embedding for chunk %d of content %s: %w", i, contentID, err)
		}

		// Store chunk embedding with metadata
		if err := s.StoreContentChunkEmbedding(contentID, i, embedding, chunk, len(chunks)); err != nil {
			return fmt.Errorf("failed to store embedding for chunk %d of content %s: %w", i, contentID, err)
		}

		fmt.Printf("Stored embedding for chunk %d/%d of content %s\n", i+1, len(chunks), contentID)
	}

	return nil
}

// SimilaritySearch performs vector similarity search
func (s *Service) SimilaritySearch(ctx context.Context, query string, limit int) ([]SearchResult, error) {
	if !s.enabled {
		return nil, fmt.Errorf("embedding service is not enabled")
	}

	fmt.Printf("SimilaritySearch - Query: %s, Limit: %d\n", query, limit)

	// Generate embedding for query
	queryEmbedding, err := s.GenerateEmbedding(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to generate query embedding: %w", err)
	}

	fmt.Printf("Generated query embedding with %d dimensions\n", len(queryEmbedding))

	// Convert query embedding to string format
	queryVectorStr := s.VectorToString(queryEmbedding)

	// Perform similarity search using cosine distance (lower distance = more similar)
	searchQuery := `
		SELECT 
			content_id, 
			(embedding <#> $1::vector) as distance,
			chunk_index,
			chunk_text,
			total_chunks
		FROM content_vectors
		WHERE (embedding <#> $1::vector) < 0.5
		ORDER BY (embedding <#> $1::vector) ASC
		LIMIT $2`

	fmt.Printf("Executing similarity search query with vector length: %d chars\n", len(queryVectorStr))
	fmt.Printf("Query vector first 100 chars: %s...\n", queryVectorStr[:100])

	rows, err := s.db.Query(searchQuery, queryVectorStr, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to perform similarity search: %w", err)
	}
	defer rows.Close()

	// Use map to deduplicate by content_id and keep the best (lowest distance) match
	bestResults := make(map[string]SearchResult)
	rowCount := 0
	for rows.Next() {
		var result SearchResult
		var distance float32
		var chunkText sql.NullString
		if err := rows.Scan(&result.ContentID, &distance, &result.ChunkIndex, &chunkText, &result.TotalChunks); err != nil {
			return nil, fmt.Errorf("failed to scan search result: %w", err)
		}

		// Convert cosine distance to similarity (0 distance = 1.0 similarity)
		result.Similarity = 1.0 - distance

		if chunkText.Valid {
			result.ChunkText = chunkText.String
		}
		
		rowCount++
		fmt.Printf("Found result %d: content_id=%s, chunk=%d/%d, distance=%.6f, similarity=%.6f\n",
			rowCount, result.ContentID, result.ChunkIndex+1, result.TotalChunks, distance, result.Similarity)

		// Keep only the best result per content_id (highest similarity = lowest distance)
		if existing, exists := bestResults[result.ContentID]; !exists || result.Similarity > existing.Similarity {
			bestResults[result.ContentID] = result
		}
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating search results: %w", err)
	}

	// Convert map back to slice and sort by similarity (highest first)
	var results []SearchResult
	for _, result := range bestResults {
		results = append(results, result)
	}
	
	// Sort by similarity in descending order (highest similarity first)
	sort.Slice(results, func(i, j int) bool {
		return results[i].Similarity > results[j].Similarity
	})

	fmt.Printf("Total vector search results: %d (deduplicated from %d raw results)\n", len(results), rowCount)
	return results, nil
}

// chunkText splits text into overlapping chunks optimized for embeddings
func (s *Service) chunkText(text string, maxTokens int) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return []string{}
	}

	// If text is short enough, return as single chunk
	if len(words) <= maxTokens {
		return []string{text}
	}

	var chunks []string
	overlapWords := maxTokens / 4 // 25% overlap for context preservation

	for i := 0; i < len(words); {
		end := min(i+maxTokens, len(words))

		chunk := strings.Join(words[i:end], " ")
		chunks = append(chunks, chunk)

		// Move forward with overlap, but ensure progress
		next := i + maxTokens - overlapWords
		if next <= i {
			next = i + 1 // Ensure we always make progress
		}
		i = next

		// Break if we're at the end
		if end == len(words) {
			break
		}
	}

	return chunks
}

// prepareText cleans and prepares text for embedding
func (s *Service) prepareText(text string) string {
	// Remove excessive whitespace
	text = strings.TrimSpace(text)

	// Replace multiple whitespace with single space
	text = strings.Join(strings.Fields(text), " ")

	return text
}

// combineContentForEmbedding combines title and content for embedding generation
func (s *Service) combineContentForEmbedding(title, content string) string {
	// Give more weight to the title by including it twice
	combined := fmt.Sprintf("%s\n\n%s\n\n%s", title, title, content)
	return s.prepareText(combined)
}

// DeleteContentEmbedding removes embedding for content (legacy method - calls DeleteContentEmbeddings)
func (s *Service) DeleteContentEmbedding(contentID string) error {
	return s.DeleteContentEmbeddings(contentID)
}

// RegenerateAllEmbeddings regenerates embeddings for all content
func (s *Service) RegenerateAllEmbeddings(ctx context.Context) (int, error) {
	if !s.enabled {
		return 0, fmt.Errorf("embedding service is not enabled")
	}

	// Get all content
	query := `SELECT id, title, markdown FROM content WHERE published = true`
	rows, err := s.db.Query(query)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch content for embedding regeneration: %w", err)
	}
	defer rows.Close()

	processed := 0
	for rows.Next() {
		var id, title, content string
		if err := rows.Scan(&id, &title, &content); err != nil {
			return processed, fmt.Errorf("failed to scan content: %w", err)
		}

		// Generate and store embedding
		if err := s.GenerateAndStoreContentEmbedding(ctx, id, title, content); err != nil {
			fmt.Printf("Warning: Failed to generate embedding for content %s: %v\n", id, err)
			continue
		}

		processed++

		// Add small delay to avoid rate limiting
		time.Sleep(100 * time.Millisecond)
	}

	if err = rows.Err(); err != nil {
		return processed, fmt.Errorf("error iterating content rows: %w", err)
	}

	return processed, nil
}

// VectorToString converts a Vector to the string format expected by pgvector
func (s *Service) VectorToString(vector Vector) string {
	if len(vector) == 0 {
		return "[]"
	}

	// Build string in format [0.1,0.2,0.3,...]
	var result strings.Builder
	result.WriteString("[")

	for i, val := range vector {
		if i > 0 {
			result.WriteString(",")
		}
		result.WriteString(fmt.Sprintf("%.6f", val))
	}

	result.WriteString("]")
	return result.String()
}
