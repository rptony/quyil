package auth

import (
	"database/sql"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/rptony/quyil/internal/config"
)

// User represents a user in the system
type User struct {
	ID              string    `json:"id" db:"id"`
	Email           string    `json:"email" db:"email"`
	Role            string    `json:"role" db:"role"`
	FirstName       *string   `json:"first_name" db:"first_name"`
	LastName        *string   `json:"last_name" db:"last_name"`
	DisplayName     *string   `json:"display_name" db:"display_name"`
	Bio             *string   `json:"bio" db:"bio"`
	WebsiteURL      *string   `json:"website_url" db:"website_url"`
	AvatarURL       *string   `json:"avatar_url" db:"avatar_url"`
	TwitterUsername *string   `json:"twitter_username" db:"twitter_username"`
	LinkedinURL     *string   `json:"linkedin_url" db:"linkedin_url"`
	GithubUsername  *string   `json:"github_username" db:"github_username"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

type Service struct {
	db     *sql.DB
	config config.AuthConfig
}

func NewService(db *sql.DB, cfg config.AuthConfig) *Service {
	return &Service{
		db:     db,
		config: cfg,
	}
}

func (s *Service) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: Implement authentication check
		next(w, r)
	}
}

// GetUserByID retrieves a user by ID
func (s *Service) GetUserByID(userID string) (*User, error) {
	query := `
		SELECT id, email, role, first_name, last_name, display_name, bio, 
		       website_url, avatar_url, twitter_username, linkedin_url, 
		       github_username, created_at, updated_at
		FROM users 
		WHERE id = $1`
	
	user := &User{}
	err := s.db.QueryRow(query, userID).Scan(
		&user.ID, &user.Email, &user.Role, &user.FirstName, &user.LastName,
		&user.DisplayName, &user.Bio, &user.WebsiteURL, &user.AvatarURL,
		&user.TwitterUsername, &user.LinkedinURL, &user.GithubUsername,
		&user.CreatedAt, &user.UpdatedAt,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // User not found
		}
		return nil, err
	}
	
	return user, nil
}

// GetDisplayName returns the user's display name with fallbacks
func (u *User) GetDisplayName() string {
	if u.DisplayName != nil && *u.DisplayName != "" {
		return *u.DisplayName
	}
	
	if u.FirstName != nil && u.LastName != nil {
		return *u.FirstName + " " + *u.LastName
	}
	
	if u.FirstName != nil {
		return *u.FirstName
	}
	
	// Fallback to email username
	return u.Email
}

// GetSocialProfiles returns a list of the user's social media URLs
func (u *User) GetSocialProfiles() []string {
	var profiles []string
	
	if u.WebsiteURL != nil && *u.WebsiteURL != "" {
		profiles = append(profiles, *u.WebsiteURL)
	}
	
	if u.TwitterUsername != nil && *u.TwitterUsername != "" {
		profiles = append(profiles, "https://twitter.com/"+*u.TwitterUsername)
	}
	
	if u.LinkedinURL != nil && *u.LinkedinURL != "" {
		profiles = append(profiles, *u.LinkedinURL)
	}
	
	if u.GithubUsername != nil && *u.GithubUsername != "" {
		profiles = append(profiles, "https://github.com/"+*u.GithubUsername)
	}
	
	return profiles
}

// UpdateProfile updates user profile fields
func (s *Service) UpdateProfile(userID string, updates map[string]interface{}) error {
	if userID == "" {
		return fmt.Errorf("user ID is required")
	}

	// Build dynamic SET clause based on provided fields
	var setParts []string
	var args []interface{}
	argIndex := 1

	// Handle each possible profile field
	if firstName, ok := updates["first_name"]; ok {
		setParts = append(setParts, fmt.Sprintf("first_name = $%d", argIndex))
		args = append(args, firstName)
		argIndex++
	}

	if lastName, ok := updates["last_name"]; ok {
		setParts = append(setParts, fmt.Sprintf("last_name = $%d", argIndex))
		args = append(args, lastName)
		argIndex++
	}

	if displayName, ok := updates["display_name"]; ok {
		setParts = append(setParts, fmt.Sprintf("display_name = $%d", argIndex))
		args = append(args, displayName)
		argIndex++
	}

	if bio, ok := updates["bio"]; ok {
		setParts = append(setParts, fmt.Sprintf("bio = $%d", argIndex))
		args = append(args, bio)
		argIndex++
	}

	if websiteURL, ok := updates["website_url"]; ok {
		setParts = append(setParts, fmt.Sprintf("website_url = $%d", argIndex))
		args = append(args, websiteURL)
		argIndex++
	}

	if avatarURL, ok := updates["avatar_url"]; ok {
		setParts = append(setParts, fmt.Sprintf("avatar_url = $%d", argIndex))
		args = append(args, avatarURL)
		argIndex++
	}

	if twitterUsername, ok := updates["twitter_username"]; ok {
		setParts = append(setParts, fmt.Sprintf("twitter_username = $%d", argIndex))
		args = append(args, twitterUsername)
		argIndex++
	}

	if linkedinURL, ok := updates["linkedin_url"]; ok {
		setParts = append(setParts, fmt.Sprintf("linkedin_url = $%d", argIndex))
		args = append(args, linkedinURL)
		argIndex++
	}

	if githubUsername, ok := updates["github_username"]; ok {
		setParts = append(setParts, fmt.Sprintf("github_username = $%d", argIndex))
		args = append(args, githubUsername)
		argIndex++
	}

	if len(setParts) == 0 {
		return fmt.Errorf("no fields to update")
	}

	// Add updated_at
	setParts = append(setParts, fmt.Sprintf("updated_at = $%d", argIndex))
	args = append(args, time.Now())
	argIndex++

	// Add user ID for WHERE clause
	args = append(args, userID)

	query := fmt.Sprintf(`
		UPDATE users 
		SET %s 
		WHERE id = $%d`,
		strings.Join(setParts, ", "), argIndex)

	_, err := s.db.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("failed to update user profile: %w", err)
	}

	return nil
}

// GetUserByEmail retrieves a user by email address
func (s *Service) GetUserByEmail(email string) (*User, error) {
	query := `
		SELECT id, email, role, first_name, last_name, display_name, bio, 
		       website_url, avatar_url, twitter_username, linkedin_url, 
		       github_username, created_at, updated_at
		FROM users 
		WHERE email = $1`
	
	user := &User{}
	err := s.db.QueryRow(query, email).Scan(
		&user.ID, &user.Email, &user.Role, &user.FirstName, &user.LastName,
		&user.DisplayName, &user.Bio, &user.WebsiteURL, &user.AvatarURL,
		&user.TwitterUsername, &user.LinkedinURL, &user.GithubUsername,
		&user.CreatedAt, &user.UpdatedAt,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // User not found
		}
		return nil, err
	}
	
	return user, nil
}

// ListUsers lists users with optional filtering and pagination
func (s *Service) ListUsers(limit, offset int) ([]*User, int, error) {
	// Get total count
	var total int
	countQuery := `SELECT COUNT(*) FROM users`
	err := s.db.QueryRow(countQuery).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get user count: %w", err)
	}

	// Get users with pagination
	query := `
		SELECT id, email, role, first_name, last_name, display_name, bio, 
		       website_url, avatar_url, twitter_username, linkedin_url, 
		       github_username, created_at, updated_at
		FROM users 
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2`
	
	rows, err := s.db.Query(query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list users: %w", err)
	}
	defer rows.Close()

	var users []*User
	for rows.Next() {
		user := &User{}
		err := rows.Scan(
			&user.ID, &user.Email, &user.Role, &user.FirstName, &user.LastName,
			&user.DisplayName, &user.Bio, &user.WebsiteURL, &user.AvatarURL,
			&user.TwitterUsername, &user.LinkedinURL, &user.GithubUsername,
			&user.CreatedAt, &user.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, user)
	}

	return users, total, nil
}

// UpdateUserRole updates a user's role
func (s *Service) UpdateUserRole(userID, role string) error {
	query := `UPDATE users SET role = $1, updated_at = $2 WHERE id = $3`
	_, err := s.db.Exec(query, role, time.Now(), userID)
	if err != nil {
		return fmt.Errorf("failed to update user role: %w", err)
	}
	return nil
}
