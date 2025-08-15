package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// Template API request/response structures
type SetActiveTemplateRequest struct {
	TemplateName string `json:"template_name"`
}

type TemplateResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

type ActiveTemplateResponse struct {
	ActiveTemplate string `json:"active_template"`
}

type TemplateMappingsRequest struct {
	Mappings map[string]string `json:"mappings"`
}

type TemplateMappingsResponse struct {
	Mappings map[string]string `json:"mappings"`
}

type SetBaseURLRequest struct {
	BaseURL string `json:"base_url"`
}

type BaseURLResponse struct {
	BaseURL string `json:"base_url"`
}

// handleGetActiveTemplate returns the currently active template
func (s *Server) handleGetActiveTemplate(w http.ResponseWriter, r *http.Request) {
	if s.settings == nil {
		http.Error(w, "Settings service not available", http.StatusServiceUnavailable)
		return
	}

	activeTemplate, err := s.settings.GetActiveTemplate()
	if err != nil {
		log.Printf("Error getting active template: %v", err)
		http.Error(w, "Failed to get active template", http.StatusInternalServerError)
		return
	}

	response := TemplateResponse{
		Success: true,
		Data: ActiveTemplateResponse{
			ActiveTemplate: activeTemplate,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleSetActiveTemplate sets the active template
func (s *Server) handleSetActiveTemplate(w http.ResponseWriter, r *http.Request) {
	if s.settings == nil {
		http.Error(w, "Settings service not available", http.StatusServiceUnavailable)
		return
	}

	var req SetActiveTemplateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.TemplateName == "" {
		http.Error(w, "Template name is required", http.StatusBadRequest)
		return
	}

	// Set the active template in database
	err := s.settings.SetActiveTemplate(req.TemplateName)
	if err != nil {
		log.Printf("Error setting active template: %v", err)
		http.Error(w, "Failed to set active template", http.StatusInternalServerError)
		return
	}

	// Trigger template reload if template service is available
	if s.template != nil {
		if err := s.template.ReloadTemplateMappings(); err != nil {
			log.Printf("Warning: Failed to reload templates: %v", err)
			// Don't fail the request, just log the warning
		}
	}

	response := TemplateResponse{
		Success: true,
		Message: fmt.Sprintf("Active template set to '%s'", req.TemplateName),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleGetTemplateMappings returns the current template mappings
func (s *Server) handleGetTemplateMappings(w http.ResponseWriter, r *http.Request) {
	if s.settings == nil {
		http.Error(w, "Settings service not available", http.StatusServiceUnavailable)
		return
	}

	mappings, err := s.settings.GetTemplateMappings()
	if err != nil {
		log.Printf("Error getting template mappings: %v", err)
		http.Error(w, "Failed to get template mappings", http.StatusInternalServerError)
		return
	}

	response := TemplateResponse{
		Success: true,
		Data: TemplateMappingsResponse{
			Mappings: mappings,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleSetTemplateMappings updates the template mappings
func (s *Server) handleSetTemplateMappings(w http.ResponseWriter, r *http.Request) {
	if s.settings == nil {
		http.Error(w, "Settings service not available", http.StatusServiceUnavailable)
		return
	}

	var req TemplateMappingsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.Mappings == nil || len(req.Mappings) == 0 {
		http.Error(w, "Template mappings are required", http.StatusBadRequest)
		return
	}

	// Validate mappings - ensure all values end with .html
	for key, value := range req.Mappings {
		if key == "" || value == "" {
			http.Error(w, "Template mapping keys and values cannot be empty", http.StatusBadRequest)
			return
		}
		// Optionally ensure mapping values end with .html
		// This is a business rule that can be adjusted
	}

	// Set the template mappings in database
	err := s.settings.SetTemplateMappings(req.Mappings)
	if err != nil {
		log.Printf("Error setting template mappings: %v", err)
		http.Error(w, "Failed to set template mappings", http.StatusInternalServerError)
		return
	}

	// Trigger template reload if template service is available
	if s.template != nil {
		if err := s.template.ReloadTemplateMappings(); err != nil {
			log.Printf("Warning: Failed to reload templates: %v", err)
			// Don't fail the request, just log the warning
		}
	}

	response := TemplateResponse{
		Success: true,
		Message: "Template mappings updated successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleReloadTemplates manually triggers template reload
func (s *Server) handleReloadTemplates(w http.ResponseWriter, r *http.Request) {
	if s.template == nil {
		http.Error(w, "Template service not available", http.StatusServiceUnavailable)
		return
	}

	err := s.template.ReloadTemplateMappings()
	if err != nil {
		log.Printf("Error reloading templates: %v", err)
		http.Error(w, "Failed to reload templates", http.StatusInternalServerError)
		return
	}

	response := TemplateResponse{
		Success: true,
		Message: "Templates reloaded successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleGetBaseURL returns the current base URL
func (s *Server) handleGetBaseURL(w http.ResponseWriter, r *http.Request) {
	if s.settings == nil {
		http.Error(w, "Settings service not available", http.StatusServiceUnavailable)
		return
	}

	baseURL, err := s.settings.GetBaseURL()
	if err != nil {
		log.Printf("Error getting base URL: %v", err)
		http.Error(w, "Failed to get base URL", http.StatusInternalServerError)
		return
	}

	response := BaseURLResponse{
		BaseURL: baseURL,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleSetBaseURL sets the base URL
func (s *Server) handleSetBaseURL(w http.ResponseWriter, r *http.Request) {
	if s.settings == nil {
		http.Error(w, "Settings service not available", http.StatusServiceUnavailable)
		return
	}

	var req SetBaseURLRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.BaseURL == "" {
		http.Error(w, "Base URL is required", http.StatusBadRequest)
		return
	}

	err := s.settings.SetBaseURL(req.BaseURL)
	if err != nil {
		log.Printf("Error setting base URL: %v", err)
		http.Error(w, "Failed to set base URL", http.StatusInternalServerError)
		return
	}

	response := TemplateResponse{
		Success: true,
		Message: "Base URL updated successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}