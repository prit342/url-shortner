// Package httpapi provides the HTTP router for the URL shortening service.
package httpapi

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// deleteURLByIDResp - this is the response sent to delete url request
type deleteURLByIDResp struct {
	ok string
}

// deleteURLByID deletes a URL by its UUID
func (s *Server) deleteURLByID(w http.ResponseWriter, r *http.Request) {

	// Limit request body size to 256KB
	r.Body = http.MaxBytesReader(w, r.Body, defaultMaxSize)

	// Only allow DELETE
	// Chi should do this, but helps when we test this handler in isolation
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// Extract the ID from the URL parameters
	id := chi.URLParam(r, "id")
	// If ID is empty
	if id == "" {
		http.Error(w, "short code is required", http.StatusBadRequest)
		return
	}
	// ID needs to be valid UUID
	if _, err := uuid.Parse(id); err != nil {
		http.Error(w, "invalid URL id", http.StatusBadRequest)
		return
	}
	// Call the service layer to delete the URL from storage
	err := s.app.URLService.DeleteURLByID(r.Context(), id)
	if err != nil {
		slog.Error("failed to delete URL", "error", err)
		http.Error(w, "Failed to delete URL", http.StatusInternalServerError)
		return
	}

	// Write the response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK) // this is the default status code, but being explicit

	// we just send a simple response for the time being
	resp := deleteURLByIDResp{ok: "true"}

	if err := encode(resp, w); err != nil {
		http.Error(w, "Failed to marshal response", http.StatusInternalServerError)
		return
	}

}
