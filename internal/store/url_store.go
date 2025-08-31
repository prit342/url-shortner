package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	// import mysql driver for database/sql
	_ "github.com/go-sql-driver/mysql"
	"github.com/prit342/url-shortner/internal/domain"
)

var (
	// ErrURLNotFound is returned when a URL is not found in the database.
	ErrURLNotFound = errors.New("URL with short code was not found")
)

// MySQLURLRepo implements the URLRepository interface for MySQL storage.
type mySQLURLRepo struct {
	db *sql.DB
}

// ensure mySQLURLRepo implements the URLRepo interface
var _ URLRepo = (*mySQLURLRepo)(nil)

// Create saves a URL entity to the MySQL database.
func (r *mySQLURLRepo) Create(ctx context.Context, url domain.URL) (*domain.URL, error) {

	if err := url.Validate(); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	query := "INSERT INTO urls (id, code, long_url, created_at, expires_at) VALUES (?, ?, ?, ?, ?);"

	_, err := r.db.ExecContext(ctx, query, url.ID, url.Code, url.LongURL, url.CreatedAt, url.ExpiresAt)

	if err != nil {
		return nil, fmt.Errorf("failed to save URL: %w", err)
	}

	return &domain.URL{
		ID:        url.ID,
		Code:      url.Code,
		LongURL:   url.LongURL,
		CreatedAt: url.CreatedAt,
		ExpiresAt: url.ExpiresAt,
	}, nil
}

// GetURLByShortCode retrieves a URL entity by its short code from the MySQL database.
func (r *mySQLURLRepo) GetURLByShortCode(ctx context.Context, shortCode string) (*domain.URL, error) {
	query := "SELECT id, code, long_url, created_at, expires_at FROM urls WHERE code = ?"
	var url domain.URL
	err := r.db.QueryRowContext(ctx, query, shortCode).
		Scan(&url.ID, &url.Code, &url.LongURL, &url.CreatedAt, &url.ExpiresAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("url with short code %q not found: %w %w",
				shortCode, err, ErrURLNotFound)
		}
		return nil, fmt.Errorf("failed to query for the URL: %w", err)
	}

	return &url, nil
}

// DeleteURLByID - delete a URL entry using its id which is UUID
func (r *mySQLURLRepo) DeleteURLByID(ctx context.Context, id string) error {
	query := `DELETE FROM urls WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete URL with id %s: %w", id, err)
	}

	return nil
}

// GetURLByID retrieves a URL entity by its id.
func (r *mySQLURLRepo) GetURLByID(ctx context.Context, id string) (*domain.URL, error) {
	query := "SELECT id, code, long_url, created_at, expires_at FROM urls WHERE id = ?"
	var url domain.URL
	err := r.db.QueryRowContext(ctx, query, id).
		Scan(&url.ID, &url.Code, &url.LongURL, &url.CreatedAt, &url.ExpiresAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("url with short code %q not found: %w %w",
				id, err, ErrURLNotFound)
		}
		return nil, fmt.Errorf("failed to query for the URL by %s: %w", id, err)
	}

	return &url, nil
}
