package httpapi

import "net/http"

const (
	// HeaderAPIKey is the HTTP header key where the API key is expected
	apiKeyHeader = "X-API-Key"
)

// authWithAPIKeyMiddleware is a middleware that checks for a valid API key in the request headers.
func authWithAPIKeyMiddleware(apiKey string, allowedHTTPMethod string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only intercept DELETE requests
		if r.Method != allowedHTTPMethod {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		keyPassed := r.Header.Get(apiKeyHeader)
		if apiKey != keyPassed {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		// Call the next handler if authentication is successful
		next(w, r)
	}
}
