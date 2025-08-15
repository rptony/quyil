package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type APIToken struct {
	ID         string     `json:"id"`
	UserID     string     `json:"user_id"`
	Name       string     `json:"name"`
	TokenHash  string     `json:"-"` // Never expose in JSON
	LastUsedAt *time.Time `json:"last_used_at"`
	ExpiresAt  *time.Time `json:"expires_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

// GenerateAPIToken creates a new API token for a user
func (s *Service) GenerateAPIToken(userID, name string) (string, *APIToken, error) {
	// Generate random token: quyil_[32 random chars]
	tokenBytes := make([]byte, 24) // 24 bytes = 48 hex chars, we'll take 32
	if _, err := rand.Read(tokenBytes); err != nil {
		return "", nil, fmt.Errorf("failed to generate random token: %w", err)
	}

	tokenString := "quyil_" + hex.EncodeToString(tokenBytes)[:32]

	// Hash the token for storage
	hash := sha256.Sum256([]byte(tokenString))
	tokenHash := hex.EncodeToString(hash[:])

	// Calculate expiration if configured
	var expiresAt *time.Time
	if s.config.APITokenTTL > 0 {
		expires := time.Now().AddDate(0, 0, s.config.APITokenTTL)
		expiresAt = &expires
	}

	// Insert into database
	query := `
		INSERT INTO api_tokens (user_id, name, token_hash, expires_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at`

	token := &APIToken{
		UserID:    userID,
		Name:      name,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	}

	err := s.db.QueryRow(query, userID, name, tokenHash, expiresAt).Scan(&token.ID, &token.CreatedAt)
	if err != nil {
		return "", nil, fmt.Errorf("failed to create API token: %w", err)
	}

	return tokenString, token, nil
}

// ValidateAPIToken checks if a token is valid and returns the user ID
func (s *Service) ValidateAPIToken(tokenString string) (string, error) {
	// Hash the provided token
	hash := sha256.Sum256([]byte(tokenString))
	tokenHash := hex.EncodeToString(hash[:])

	// Look up token in database
	query := `
		SELECT t.user_id, t.expires_at, u.role
		FROM api_tokens t
		JOIN users u ON t.user_id = u.id
		WHERE t.token_hash = $1
		AND (t.expires_at IS NULL OR t.expires_at > NOW())`

	var userID string
	var expiresAt *time.Time
	var role string

	err := s.db.QueryRow(query, tokenHash).Scan(&userID, &expiresAt, &role)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("invalid token")
		}
		return "", fmt.Errorf("token validation error: %w", err)
	}

	// Update last used timestamp
	go s.updateTokenLastUsed(tokenHash)

	return userID, nil
}

// ListAPITokens returns all tokens for a user (without token values)
func (s *Service) ListAPITokens(userID string) ([]*APIToken, error) {
	query := `
		SELECT id, user_id, name, last_used_at, expires_at, created_at
		FROM api_tokens
		WHERE user_id = $1
		ORDER BY created_at DESC`

	rows, err := s.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list API tokens: %w", err)
	}
	defer rows.Close()

	var tokens []*APIToken
	for rows.Next() {
		token := &APIToken{}
		err := rows.Scan(&token.ID, &token.UserID, &token.Name, &token.LastUsedAt, &token.ExpiresAt, &token.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan API token: %w", err)
		}
		tokens = append(tokens, token)
	}

	return tokens, nil
}

// RevokeAPIToken deletes a token
func (s *Service) RevokeAPIToken(userID, tokenID string) error {
	query := `DELETE FROM api_tokens WHERE id = $1 AND user_id = $2`
	result, err := s.db.Exec(query, tokenID, userID)
	if err != nil {
		return fmt.Errorf("failed to revoke API token: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check revoke result: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("token not found or not owned by user")
	}

	return nil
}

// GetUserIDByEmail finds a user ID by email address
func (s *Service) GetUserIDByEmail(email string) (string, error) {
	var userID string
	query := `SELECT id FROM users WHERE email = $1`
	err := s.db.QueryRow(query, email).Scan(&userID)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("user not found: %s", email)
		}
		return "", fmt.Errorf("database error: %w", err)
	}
	return userID, nil
}

// RevokeAPITokenByID deletes a token by ID (admin function)
func (s *Service) RevokeAPITokenByID(tokenID string) error {
	query := `DELETE FROM api_tokens WHERE id = $1`
	result, err := s.db.Exec(query, tokenID)
	if err != nil {
		return fmt.Errorf("failed to revoke API token: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check revoke result: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("token not found: %s", tokenID)
	}

	return nil
}

// CreateUser creates a new user with hashed password
func (s *Service) CreateUser(email, password, role string) (string, error) {
	// Check if user already exists
	var existingID string
	checkQuery := `SELECT id FROM users WHERE email = $1`
	err := s.db.QueryRow(checkQuery, email).Scan(&existingID)
	if err == nil {
		return "", fmt.Errorf("user with email %s already exists", email)
	}
	if err != sql.ErrNoRows {
		return "", fmt.Errorf("database error checking existing user: %w", err)
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %w", err)
	}

	// Insert user
	query := `
		INSERT INTO users (email, password_hash, role) 
		VALUES ($1, $2, $3) 
		RETURNING id`

	var userID string
	err = s.db.QueryRow(query, email, string(hashedPassword), role).Scan(&userID)
	if err != nil {
		return "", fmt.Errorf("failed to create user: %w", err)
	}

	return userID, nil
}

// updateTokenLastUsed updates the last_used_at timestamp (async)
func (s *Service) updateTokenLastUsed(tokenHash string) {
	query := `UPDATE api_tokens SET last_used_at = NOW() WHERE token_hash = $1`
	_, err := s.db.Exec(query, tokenHash)
	if err != nil {
		// Log error but don't fail the request
		fmt.Printf("Failed to update token last used: %v\n", err)
	}
}
