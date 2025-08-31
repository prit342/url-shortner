// package httapi provides the HTTP router for the URL shortening service.
package httpapi

import (
	"net/http"
)

// healthCheckHandler handles the health check request.
func (s *Server) healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	// Implement health check logic here
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
