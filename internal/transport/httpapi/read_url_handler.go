// package httpapi provides the HTTP router for the URL shortening service.
package httpapi

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// getURLResponse represents the response payload for URL metadata.
type getURLResponse struct {
	ID        string `json:"id"`
	Code      string `json:"code"`
	LongURL   string `json:"long_url"`
	CreatedAt string `json:"created_at"`
	ExpiresAt string `json:"expires_at"`
}

// getURLHandler reads URL metadata by UUID (admin/API use)
func (s *Server) getURLHandler(w http.ResponseWriter, r *http.Request) {

	// limit request body size to 256KB
	r.Body = http.MaxBytesReader(w, r.Body, defaultMaxSize)

	// Only allow GET
	// chi should do this, but helps when we test this handler in isolation
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract the UUID from the URL parameters
	id := chi.URLParam(r, "id")

	if id == "" {
		http.Error(w, "URL ID is required", http.StatusBadRequest)
		return
	}

	// Validate UUID format
	if _, err := uuid.Parse(id); err != nil {
		http.Error(w, "invalid URL ID", http.StatusBadRequest)
		return
	}

	data, err := s.app.URLService.GetURLByID(r.Context(), id)
	if err != nil {
		slog.Error("failed to read URL metadata", "id", id, "error", err)
		http.Error(w, "Failed to read URL", http.StatusInternalServerError)
		return
	}

	// Create the response with full metadata
	response := getURLResponse{
		ID:        data.ID,
		Code:      data.Code,
		LongURL:   data.LongURL,
		CreatedAt: data.CreatedAt.Format("2006-01-02T15:04:05Z"),
		ExpiresAt: data.ExpiresAt.Format("2006-01-02T15:04:05Z"),
	}

	// Write the response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := encode(response, w); err != nil {
		http.Error(w, "Failed to marshal response", http.StatusInternalServerError)
		return
	}
}
