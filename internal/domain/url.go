// Package domain defines the core domain model for the URL shortener application.
package domain

import (
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/google/uuid"
)

// URL represents a shortened URL entity in the system.
type URL struct {
	ID        string    // UUID for the user (primary key), older version of mysql does not have native type UUID
	Code      string    // short code for the URL (e.g., abc123)
	LongURL   string    // the original long URL
	CreatedAt time.Time // created at time
	ExpiresAt time.Time // expiry time for the URL
}

// IsExpired checks if the URL has expired based on the current time.
func (u *URL) IsExpired() bool {
	return u.ExpiresAt.Before(time.Now())
}

// Validate checks if the URL entity has valid data.
func (u *URL) Validate() error {

	if _, err := uuid.Parse(u.ID); err != nil {
		return fmt.Errorf("ID needs to be a valid UUID: %w", err)
	}

	if u.Code == "" {
		return errors.New("short URL cannot be empty")
	}
	if u.LongURL == "" {
		return errors.New("long URL cannot be empty")
	}

	if u.CreatedAt.IsZero() {
		return errors.New("created at time cannot be zero")
	}
	if u.ExpiresAt.IsZero() {
		return errors.New("expires at time cannot be zero")
	}
	if u.ExpiresAt.Before(u.CreatedAt) {
		return errors.New("expires at time cannot be before created at time")
	}

	// check valid URL using net package
	if _, err := url.ParseRequestURI(u.LongURL); err != nil {
		return fmt.Errorf("invalid long URL %s: %w", u.LongURL, err)
	}

	return nil
}
