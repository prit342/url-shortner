package app

import (
	"errors"

	"github.com/prit342/url-shortner/internal/config"
	"github.com/prit342/url-shortner/internal/service"
)

// Application represents the core application with all dependencies.
// This struct is shared across different transport layers (HTTP, gRPC, etc.)
type Application struct {
	URLService service.URLService
	Config     *config.APPConfig
}

// New creates a new application instance with the given services.
func New(
	urlService service.URLService,
	config *config.APPConfig,
) (*Application, error) {
	if urlService == nil {
		return nil, errors.New("urlService cannot be nil")
	}

	if config == nil {
		return nil, errors.New("config cannot be nil")
	}

	return &Application{
		URLService: urlService,
		Config:     config,
	}, nil
}
