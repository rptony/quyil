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

	token := &APIToken{
		UserID:    userID,
		Name:      name,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	}

	// Insert into database using prepared statement
	err := s.tokenQueries.Create.QueryRow(userID, name, tokenHash, expiresAt).Scan(&token.ID, &token.CreatedAt)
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

	var userID string
	var expiresAt *time.Time
	var role string

	// Look up token in database using prepared statement
	err := s.tokenQueries.GetByHash.QueryRow(tokenHash).Scan(&userID, &expiresAt, &role)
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
	rows, err := s.tokenQueries.ListByUser.Query(userID)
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
	result, err := s.tokenQueries.Revoke.Exec(tokenID, userID)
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
	err := s.authQueries.GetUserIDByEmail.QueryRow(email).Scan(&userID)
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
	result, err := s.tokenQueries.RevokeByID.Exec(tokenID)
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
	// Check if user already exists using prepared statement
	var existingID string
	err := s.authQueries.CheckUserExists.QueryRow(email).Scan(&existingID)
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

	// Insert user using prepared statement
	var userID string
	err = s.authQueries.CreateUser.QueryRow(email, string(hashedPassword), role).Scan(&userID)
	if err != nil {
		return "", fmt.Errorf("failed to create user: %w", err)
	}

	return userID, nil
}

// updateTokenLastUsed updates the last_used_at timestamp (async)
func (s *Service) updateTokenLastUsed(tokenHash string) {
	_, err := s.tokenQueries.UpdateLastUsed.Exec(tokenHash)
	if err != nil {
		// Log error but don't fail the request
		fmt.Printf("Failed to update token last used: %v\n", err)
	}
}
