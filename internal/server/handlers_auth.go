package server

import (
	"encoding/json"
	"log"
	"net/http"
)

// handleLogin handles user login
func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

// handleLogout handles user logout
func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

// handle2FASetup handles 2FA setup
func (s *Server) handle2FASetup(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

// handle2FAVerify handles 2FA verification
func (s *Server) handle2FAVerify(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

// handleHealth provides a health check endpoint
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{
		"status":  "healthy",
		"version": "0.1.0",
	}); err != nil {
		log.Printf("Failed to encode health response: %v", err)
	}
}

// handleMCPManifest serves the MCP manifest
func (s *Server) handleMCPManifest(w http.ResponseWriter, r *http.Request) {
	log.Printf("[MCP] Manifest requested from %s", r.RemoteAddr)
	manifest := s.mcp.GetManifest()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(manifest); err != nil {
		log.Printf("Failed to encode MCP manifest: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	} else {
		log.Printf("[MCP] Manifest served successfully")
	}
}

// handleNotifications is a stub endpoint to reduce log noise
func (s *Server) handleNotifications(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]any{
		"notifications": []any{},
		"status":        "ok",
	}); err != nil {
		log.Printf("Failed to encode notifications response: %v", err)
	}
}