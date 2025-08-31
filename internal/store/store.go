package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/prit342/url-shortner/internal/domain"
)

// Store is the struct that embeddes various repos like URLRepo, UserRepo etc.
type Store struct { // exporting this struct to allow access from other packages
	URLRepo URLRepo
}

// URLRepo has methods related to URL
type URLRepo interface {
	Create(ctx context.Context, url domain.URL) (*domain.URL, error)
	GetURLByShortCode(ctx context.Context, stortCode string) (*domain.URL, error)
	DeleteURLByID(ctx context.Context, id string) error
	GetURLByID(ctx context.Context, id string) (*domain.URL, error)
}

// NewStore - creates a new storage based on the database connection
func New(db *sql.DB) (*Store, error) {
	if db == nil {
		return nil, errors.New("database connection cannot be nil")
	}
	return &Store{
		URLRepo: &mySQLURLRepo{db: db},
	}, nil
}
