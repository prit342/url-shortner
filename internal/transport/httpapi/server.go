// package httapi provides the HTTP router for the URL shortening service.
package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/prit342/url-shortner/internal/app"
)

// Server represents the HTTP server with HTTP-specific configuration.
type Server struct {
	app     *app.Application
	handler http.Handler
}

// New creates a new HTTP server instance.
func New(application *app.Application) (*Server, error) {
	if application == nil || application.URLService == nil {
		return nil, errors.New("application service has not been fully initialised")
	}

	return &Server{
		app: application,
	}, nil
}

// setupRoutes sets up the HTTP routes for the server.
func (s *Server) setupRoutes() {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"}, // Allow all origins
		// AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		// AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		// ExposedHeaders:   []string{"Link"},
		// AllowCredentials: false,
		// MaxAge:           300, // Maximum value not ignored by any of major browsers
	}))

	r.Route("/v1", func(r chi.Router) {
		r.Get("/health", s.healthCheckHandler)
		// Define URL-related routes
		r.Post("/urls", s.createShortURLHandler)
		// following routes are protected by the API Key
		r.Get("/urls/{id}", authWithAPIKeyMiddleware(s.app.Config.APIKey, http.MethodGet, s.getURLHandler))
		r.Delete("/urls/{id}", authWithAPIKeyMiddleware(s.app.Config.APIKey, http.MethodDelete, s.deleteURLByID))
	})

	// Public redirect endpoint (naked path for shorter URLs)
	r.Get("/{code}", s.redirectToLongURLHandler)

	s.handler = r
}

// Run starts the HTTP server and listens for incoming requests.
func (s *Server) Run(ctx context.Context) error {
	s.setupRoutes()
	srv := &http.Server{
		Addr:         "0.0.0.0:" + s.app.Config.AppPort,
		Handler:      s.handler,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}

	slog.Info("Starting HTTP server", "address", srv.Addr)
	// TODO: add graceful shutdown handling
	return srv.ListenAndServe()
}
