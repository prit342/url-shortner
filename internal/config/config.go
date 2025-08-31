package config

// package config provides configuration management for the URL shortening service.
import (
	"github.com/caarlos0/env/v11"
)

// APPConfig holds the configuration for the application.
type APPConfig struct {
	BaseURL     string `env:"BASE_URL,required"`
	DataSrcName string `env:"DSN,required" `
	AppPort     string `env:"APP_PORT" envDefault:"12345"`
	APIKey      string `env:"API_KEY,required"` // API key for authenticating delete requests
}

// ParseConfiguration - Reads configuration from environment variables
func ParseConfiguration() (*APPConfig, error) {
	var cfg APPConfig
	if err := env.Parse(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
