package mcp

import (
	"fmt"

	"github.com/rptony/quyil/internal/auth"
)

// UserProfileUpdateRequest represents a request to update user profile
type UserProfileUpdateRequest struct {
	UserID          string  `json:"user_id"`
	FirstName       *string `json:"first_name,omitempty"`
	LastName        *string `json:"last_name,omitempty"`
	DisplayName     *string `json:"display_name,omitempty"`
	Bio             *string `json:"bio,omitempty"`
	WebsiteURL      *string `json:"website_url,omitempty"`
	AvatarURL       *string `json:"avatar_url,omitempty"`
	TwitterUsername *string `json:"twitter_username,omitempty"`
	LinkedinURL     *string `json:"linkedin_url,omitempty"`
	GithubUsername  *string `json:"github_username,omitempty"`
}

// CreateUserRequest represents a request to create a new user
type CreateUserRequest struct {
	Email           string  `json:"email"`
	Password        string  `json:"password"`
	Role            string  `json:"role"`
	FirstName       *string `json:"first_name,omitempty"`
	LastName        *string `json:"last_name,omitempty"`
	DisplayName     *string `json:"display_name,omitempty"`
	Bio             *string `json:"bio,omitempty"`
	WebsiteURL      *string `json:"website_url,omitempty"`
	AvatarURL       *string `json:"avatar_url,omitempty"`
	TwitterUsername *string `json:"twitter_username,omitempty"`
	LinkedinURL     *string `json:"linkedin_url,omitempty"`
	GithubUsername  *string `json:"github_username,omitempty"`
}

// AuthorsListResponse represents the response for listing authors
type AuthorsListResponse struct {
	Authors []AuthorInfo `json:"authors"`
	Total   int          `json:"total"`
}

// AuthorInfo represents author information for listings
type AuthorInfo struct {
	ID              string   `json:"id"`
	Email           string   `json:"email"`
	Role            string   `json:"role"`
	DisplayName     string   `json:"display_name"`
	FirstName       *string  `json:"first_name"`
	LastName        *string  `json:"last_name"`
	Bio             *string  `json:"bio"`
	WebsiteURL      *string  `json:"website_url"`
	AvatarURL       *string  `json:"avatar_url"`
	SocialProfiles  []string `json:"social_profiles"`
	ContentCount    int      `json:"content_count"`
	LastActiveAt    string   `json:"last_active_at"`
}

// GetUserProfile retrieves a user's profile information
func (s *Service) GetUserProfile(userID string) (*auth.User, error) {
	// Use the auth service to get user by ID
	user, err := s.getUserByID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user profile: %w", err)
	}

	if user == nil {
		return nil, fmt.Errorf("user not found")
	}

	return user, nil
}

// UpdateUserProfile updates a user's profile information
func (s *Service) UpdateUserProfile(req UserProfileUpdateRequest) (*auth.User, error) {
	// Validate user exists
	existingUser, err := s.getUserByID(req.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	if existingUser == nil {
		return nil, fmt.Errorf("user not found")
	}

	// Update profile in database
	err = s.updateUserProfile(req)
	if err != nil {
		return nil, fmt.Errorf("failed to update user profile: %w", err)
	}

	// Return updated user
	return s.getUserByID(req.UserID)
}

// ListAuthors lists all authors with their content statistics
func (s *Service) ListAuthors(limit, offset int) (*AuthorsListResponse, error) {
	authors, total, err := s.listUsersWithStats(limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list authors: %w", err)
	}

	return &AuthorsListResponse{
		Authors: authors,
		Total:   total,
	}, nil
}

// CreateUser creates a new user with profile information
func (s *Service) CreateUser(req CreateUserRequest) (*auth.User, error) {
	// Validate email doesn't already exist
	existingUser, _ := s.getUserByEmail(req.Email)
	if existingUser != nil {
		return nil, fmt.Errorf("user with email %s already exists", req.Email)
	}

	// Create basic user account
	userID, err := s.createUserAccount(req.Email, req.Password, req.Role)
	if err != nil {
		return nil, fmt.Errorf("failed to create user account: %w", err)
	}

	// Update profile fields if provided
	if s.hasProfileFields(req) {
		profileReq := UserProfileUpdateRequest{
			UserID:          userID,
			FirstName:       req.FirstName,
			LastName:        req.LastName,
			DisplayName:     req.DisplayName,
			Bio:             req.Bio,
			WebsiteURL:      req.WebsiteURL,
			AvatarURL:       req.AvatarURL,
			TwitterUsername: req.TwitterUsername,
			LinkedinURL:     req.LinkedinURL,
			GithubUsername:  req.GithubUsername,
		}

		err = s.updateUserProfile(profileReq)
		if err != nil {
			return nil, fmt.Errorf("failed to set user profile: %w", err)
		}
	}

	// Return the created user
	return s.getUserByID(userID)
}

// UpdateUserRole updates a user's role
func (s *Service) UpdateUserRole(userID, role string) error {
	// Validate user exists
	user, err := s.getUserByID(userID)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	if user == nil {
		return fmt.Errorf("user not found")
	}

	// Validate role
	validRoles := map[string]bool{
		"administrator": true,
		"editor":        true,
		"subscriber":    true,
	}

	if !validRoles[role] {
		return fmt.Errorf("invalid role: %s", role)
	}

	// Update role in database
	return s.updateUserRoleInDB(userID, role)
}

// Helper methods using the auth service

// getUserByID is a wrapper around auth service
func (s *Service) getUserByID(userID string) (*auth.User, error) {
	return s.auth.GetUserByID(userID)
}

// getUserByEmail gets a user by email
func (s *Service) getUserByEmail(email string) (*auth.User, error) {
	return s.auth.GetUserByEmail(email)
}

// createUserAccount creates a basic user account
func (s *Service) createUserAccount(email, password, role string) (string, error) {
	return s.auth.CreateUser(email, password, role)
}

// updateUserProfile updates user profile fields in database
func (s *Service) updateUserProfile(req UserProfileUpdateRequest) error {
	updates := make(map[string]interface{})

	if req.FirstName != nil {
		updates["first_name"] = *req.FirstName
	}
	if req.LastName != nil {
		updates["last_name"] = *req.LastName
	}
	if req.DisplayName != nil {
		updates["display_name"] = *req.DisplayName
	}
	if req.Bio != nil {
		updates["bio"] = *req.Bio
	}
	if req.WebsiteURL != nil {
		updates["website_url"] = *req.WebsiteURL
	}
	if req.AvatarURL != nil {
		updates["avatar_url"] = *req.AvatarURL
	}
	if req.TwitterUsername != nil {
		updates["twitter_username"] = *req.TwitterUsername
	}
	if req.LinkedinURL != nil {
		updates["linkedin_url"] = *req.LinkedinURL
	}
	if req.GithubUsername != nil {
		updates["github_username"] = *req.GithubUsername
	}

	return s.auth.UpdateProfile(req.UserID, updates)
}

// listUsersWithStats lists users with content statistics
func (s *Service) listUsersWithStats(limit, offset int) ([]AuthorInfo, int, error) {
	users, total, err := s.auth.ListUsers(limit, offset)
	if err != nil {
		return nil, 0, err
	}

	var authorsInfo []AuthorInfo
	for _, user := range users {
		// Get content count for this author
		contentCount, _ := s.getAuthorContentCount(user.ID)

		authorInfo := AuthorInfo{
			ID:             user.ID,
			Email:          user.Email,
			Role:           user.Role,
			DisplayName:    user.GetDisplayName(),
			FirstName:      user.FirstName,
			LastName:       user.LastName,
			Bio:            user.Bio,
			WebsiteURL:     user.WebsiteURL,
			AvatarURL:      user.AvatarURL,
			SocialProfiles: user.GetSocialProfiles(),
			ContentCount:   contentCount,
			LastActiveAt:   user.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
		authorsInfo = append(authorsInfo, authorInfo)
	}

	return authorsInfo, total, nil
}

// updateUserRoleInDB updates user role in database
func (s *Service) updateUserRoleInDB(userID, role string) error {
	return s.auth.UpdateUserRole(userID, role)
}

// hasProfileFields checks if any profile fields are provided
func (s *Service) hasProfileFields(req CreateUserRequest) bool {
	return req.FirstName != nil || req.LastName != nil || req.DisplayName != nil ||
		req.Bio != nil || req.WebsiteURL != nil || req.AvatarURL != nil ||
		req.TwitterUsername != nil || req.LinkedinURL != nil || req.GithubUsername != nil
}

// getAuthorContentCount gets the number of content items by an author
func (s *Service) getAuthorContentCount(authorID string) (int, error) {
	// Use the content service to count content by author
	if s.content != nil {
		// This would need a method in content service to count by author
		// For now, return 0
		return 0, nil
	}
	return 0, nil
}