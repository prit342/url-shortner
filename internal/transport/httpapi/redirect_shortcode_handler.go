package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	urlsvc "github.com/prit342/url-shortner/internal/service"
)

// redirectToLongURLHandler handles public redirect requests from short codes
func (s *Server) redirectToLongURLHandler(w http.ResponseWriter, r *http.Request) {

	// Only allow GET
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract the short code from the URL parameters
	code := chi.URLParam(r, "code")

	if code == "" {
		http.Error(w, "Short code is required", http.StatusBadRequest)
		return
	}

	// Validate short code length
	if len(code) != urlsvc.UrlShorteningCodeLength {
		http.Error(w, "Invalid short code", http.StatusBadRequest)
		return
	}

	// Get the URL data from the service
	urlData, err := s.app.URLService.GetURLByShortCode(r.Context(), code)
	if err != nil {
		slog.Error("failed to retrieve URL for redirect", "code", code, "error", err)
		http.Error(w, "URL not found", http.StatusNotFound)
		return
	}

	// Check if URL has expired
	if !urlData.ExpiresAt.IsZero() && time.Now().After(urlData.ExpiresAt) {
		slog.Info("attempted access to expired URL", "code", code, "expires_at", urlData.ExpiresAt)
		http.Error(w, "URL has expired", http.StatusGone)
		return
	}

	// Log successful redirect for analytics/monitoring
	slog.Info("redirecting to long URL", "code", code, "long_url", urlData.LongURL)

	// Perform the redirect (HTTP 302 Found)
	http.Redirect(w, r, urlData.LongURL, http.StatusFound)
}
