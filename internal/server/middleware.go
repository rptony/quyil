package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
)

// loggingMiddleware logs incoming HTTP requests
func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Filter out noisy endpoints to reduce log clutter
		if r.URL.Path != "/api/notifications" {
			log.Printf("[REQUEST] %s %s %s - User-Agent: %s - Accept: %s", 
				r.RemoteAddr, r.Method, r.URL.Path, 
				r.Header.Get("User-Agent"), r.Header.Get("Accept"))
		}
		next.ServeHTTP(w, r)
	})
}

// corsMiddleware adds CORS headers to responses
func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// jsonMiddleware sets JSON content type for API responses
func (s *Server) jsonMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		next.ServeHTTP(w, r)
	})
}

// mcpAuthMiddleware handles authentication for MCP endpoints
func (s *Server) mcpAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Try different authentication methods for MCP
		userID, err := s.authenticateMCPRequest(r)
		if err != nil {
			s.sendMCPError(w, "Authentication failed", err)
			return
		}

		// Store user ID in request context for handlers to use
		ctx := r.Context()
		ctx = context.WithValue(ctx, "userID", userID)
		r = r.WithContext(ctx)

		next.ServeHTTP(w, r)
	})
}

// authenticateMCPRequest validates the API token from various sources
func (s *Server) authenticateMCPRequest(r *http.Request) (string, error) {
	// Method 1: Bearer token in Authorization header
	if authHeader := r.Header.Get("Authorization"); authHeader != "" {
		if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
			token := authHeader[7:]
			return s.auth.ValidateAPIToken(token)
		}
	}

	// Method 2: Token in query parameter
	if token := r.URL.Query().Get("token"); token != "" {
		return s.auth.ValidateAPIToken(token)
	}

	// Method 3: Token in X-API-Token header
	if token := r.Header.Get("X-API-Token"); token != "" {
		return s.auth.ValidateAPIToken(token)
	}

	// Method 4: Token in X-API-Key header (common variant)
	if token := r.Header.Get("X-API-Key"); token != "" {
		return s.auth.ValidateAPIToken(token)
	}

	// Method 5: Basic Auth (token as password, any username)
	if _, token, ok := r.BasicAuth(); ok && token != "" {
		return s.auth.ValidateAPIToken(token)
	}

	return "", fmt.Errorf("no valid API token provided")
}