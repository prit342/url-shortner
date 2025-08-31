// package package httpapi provides the HTTP router for the URL shortening service.
package httpapi

import (
	"log/slog"
	"net/http"
	"net/url"
	"time"
)

// createShortURLResponse represents the response payload for a shortened URL.
type createShortURLResponse struct {
	Code string `json:"short_code"`
	ID   string `json:"id"`
}

// shortenURLRequest represents the request payload for shortening a URL.
type shortenURLRequest struct {
	LongURL      string `json:"long_url"`
	ExpiresAfter string `json:"expires_after"` // Optional expire after duration
}

const (
	// DefaultMaxSize is the default maximum size for request bodies.
	defaultMaxSize = 256 * 1024 // 256KB
)

// createShortURLHandler handles the request to shorten a URL.
func (s *Server) createShortURLHandler(w http.ResponseWriter, r *http.Request) {

	// Limit request body size to 256KB
	r.Body = http.MaxBytesReader(w, r.Body, defaultMaxSize)
	req, err := decode[shortenURLRequest](r.Body, defaultMaxSize) // Decode the request body into req
	if err != nil {
		slog.Error("failed to decode request", "error", err)
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if req.LongURL == "" {
		http.Error(w, "long_url is required in the request JSON", http.StatusBadRequest)
		return
	}

	parsedURL, err := url.Parse(req.LongURL)
	if err != nil {
		http.Error(w, "Invalid long_url in the request JSON", http.StatusBadRequest)
		return
	}

	// we only allow http or https based URLs
	if parsedURL.Scheme == "" || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") {
		http.Error(w, "Invalid log_url in the request JSON", http.StatusBadRequest)
		return
	}

	slog.Info("Received request to shorten URL", "long_url", req.LongURL, "expires_after", req.ExpiresAfter)

	// convert expires_after to a time.Duration if provided
	duration, err := time.ParseDuration(req.ExpiresAfter)
	if err != nil {
		http.Error(w, "Invalid expires_after value in the request JSON", http.StatusBadRequest)
		return
	}

	record, err := s.app.URLService.Create(r.Context(), req.LongURL, duration)
	if err != nil {
		slog.Error("failed to store URL", "error", err)
		http.Error(w, "Failed to shorten URL", http.StatusInternalServerError)
		return
	}

	// Create the response
	response := createShortURLResponse{
		Code: record.Code,
		ID:   record.ID,
	}

	// Write the response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := encode(response, w); err != nil {
		http.Error(w, "Failed to marshal response", http.StatusInternalServerError)
		return
	}

}
