package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/prit342/url-shortner/internal/domain"
	store "github.com/prit342/url-shortner/internal/store"
)

const (
	base62Chars             = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	UrlShorteningCodeLength = 6                  // Length of the random prefix for the short URL
	defautlExpiryDuration   = 7 * 24 * time.Hour // Default to 7 days if not specified
)

type URLService interface {
	Create(ctx context.Context, longURL string, expiresAfter time.Duration) (*domain.URL, error)
	GetURLByShortCode(ctx context.Context, shortCode string) (*domain.URL, error)
	GetURLByID(ctx context.Context, id string) (*domain.URL, error)
	DeleteURLByID(ctx context.Context, id string) error
}

// urlService implements the URLService interface.
type urlService struct {
	store *store.Store
}

// NewURLService - NewURLService creates a new instance of URLService.
func NewURLService(s *store.Store) (*urlService, error) {
	if s == nil || s.URLRepo == nil {
		return nil, fmt.Errorf("storage layer not initialised and is nil")
	}
	return &urlService{store: s}, nil
}

// generateRandomBase62 Generates a random Base62 string of the specified length.
func generateRandomBase62(length int) (string, error) {
	result := make([]byte, length)
	max := big.NewInt(int64(len(base62Chars)))
	for i := range result {
		num, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", fmt.Errorf("failed to generate random number: %w", err)
		}
		result[i] = base62Chars[num.Int64()]
	}
	return string(result), nil
}

// Create saves a new long URL and returns the corresponding short URL.
func (s *urlService) Create(
	ctx context.Context,
	longURL string,
	expiresAfter time.Duration,
) (*domain.URL, error) {
	// generate a prefix using Base62 encoding
	prefix, err := generateRandomBase62(UrlShorteningCodeLength)
	if err != nil {
		return nil, fmt.Errorf("failed to generate randon prefix: %w", err)
	}

	createdAt := time.Now()
	if expiresAfter == 0 {
		expiresAfter = defautlExpiryDuration // Default to 7 days if not specified
	}

	// id, err := uuid.NewRandom()
	id, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("failed to generate random ID: %w", err)
	}

	url := domain.URL{
		ID:        id.String(),
		Code:      prefix,
		LongURL:   longURL,
		CreatedAt: createdAt,
		ExpiresAt: createdAt.Add(expiresAfter),
	}
	return s.store.URLRepo.Create(ctx, url)
}

// GetURLByShortCode retrieves the original URL by its corresponding short code
func (s *urlService) GetURLByShortCode(ctx context.Context, shortCode string) (*domain.URL, error) {
	if shortCode == "" {
		return nil, fmt.Errorf("short URL code cannot be empty")
	}

	if len(shortCode) != UrlShorteningCodeLength {
		return nil, fmt.Errorf("short URL code must be %d characters long", UrlShorteningCodeLength)
	}

	d, err := s.store.URLRepo.GetURLByShortCode(ctx, shortCode)

	if err != nil {
		if errors.Is(err, store.ErrURLNotFound) {
			return nil, fmt.Errorf("record does not exist")
		}
		return nil, fmt.Errorf("failed to get record: %w", err)
	}

	return d, nil

}

// DeleteURLByID deletes a URL entry using its ID which is UUID.
func (s *urlService) DeleteURLByID(ctx context.Context, id string) error {

	if _, err := uuid.Parse(id); err != nil {
		return fmt.Errorf("invalid URL id: %w", err)
	}

	if err := s.store.URLRepo.DeleteURLByID(ctx, id); err != nil {
		return fmt.Errorf("failed to delete URL with id %s: %w", id, err)
	}

	return nil
}

// GetURLByID retrieves the URL record based on its unique UUID
func (s *urlService) GetURLByID(ctx context.Context, id string) (*domain.URL, error) {

	if _, err := uuid.Parse(id); err != nil {
		return nil, fmt.Errorf("failed to parse ID: %w", err)
	}

	d, err := s.store.URLRepo.GetURLByID(ctx, id)

	if err != nil {
		if errors.Is(err, store.ErrURLNotFound) {
			return nil, fmt.Errorf("record does not exist")
		}
		return nil, fmt.Errorf("failed to get record: %w", err)
	}

	return d, nil

}
