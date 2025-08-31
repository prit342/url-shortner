package domain

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestURL_IsExpired(t *testing.T) {
	now := time.Now()

	tests := map[string]struct {
		url  URL
		want bool
	}{
		"expired_url": {
			url: URL{
				ExpiresAt: now.Add(-1 * time.Hour),
			},
			want: true,
		},
		"not_expired_url": {
			url: URL{
				ExpiresAt: now.Add(1 * time.Hour),
			},
			want: false,
		},
		"expires_exactly_now": {
			url: URL{
				ExpiresAt: now,
			},
			want: true, // should expire as the test case runs in future
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got := tc.url.IsExpired()
			if got != tc.want {
				t.Errorf("want %v, got %v", tc.want, got)
			}
		})
	}
}

func TestURL_Validate(t *testing.T) {
	validUUID := uuid.New().String()
	now := time.Now()
	future := now.Add(24 * time.Hour)

	tests := map[string]struct {
		url     URL
		wantErr bool
		errMsg  string
	}{
		"valid_url": {
			url: URL{
				ID:        validUUID,
				Code:      "abc123",
				LongURL:   "https://example.com",
				CreatedAt: now,
				ExpiresAt: future,
			},
			wantErr: false,
		},
		"invalid_uuid": {
			url: URL{
				ID:        "invalid-uuid",
				Code:      "abc123",
				LongURL:   "https://example.com",
				CreatedAt: now,
				ExpiresAt: future,
			},
			wantErr: true,
			errMsg:  "ID needs to be a valid UUID",
		},
		"empty_code": {
			url: URL{
				ID:        validUUID,
				Code:      "",
				LongURL:   "https://example.com",
				CreatedAt: now,
				ExpiresAt: future,
			},
			wantErr: true,
			errMsg:  "short URL cannot be empty",
		},
		"empty_long_url": {
			url: URL{
				ID:        validUUID,
				Code:      "abc123",
				LongURL:   "",
				CreatedAt: now,
				ExpiresAt: future,
			},
			wantErr: true,
			errMsg:  "long URL cannot be empty",
		},
		"zero_created_at": {
			url: URL{
				ID:        validUUID,
				Code:      "abc123",
				LongURL:   "https://example.com",
				CreatedAt: time.Time{},
				ExpiresAt: future,
			},
			wantErr: true,
			errMsg:  "created at time cannot be zero",
		},
		"zero_expires_at": {
			url: URL{
				ID:        validUUID,
				Code:      "abc123",
				LongURL:   "https://example.com",
				CreatedAt: now,
				ExpiresAt: time.Time{},
			},
			wantErr: true,
			errMsg:  "expires at time cannot be zero",
		},
		"expires_before_created": {
			url: URL{
				ID:        validUUID,
				Code:      "abc123",
				LongURL:   "https://example.com",
				CreatedAt: future,
				ExpiresAt: now,
			},
			wantErr: true,
			errMsg:  "expires at time cannot be before created at time",
		},
		"invalid_long_url_format": {
			url: URL{
				ID:        validUUID,
				Code:      "abc123",
				LongURL:   "not-a-valid-url",
				CreatedAt: now,
				ExpiresAt: future,
			},
			wantErr: true,
			errMsg:  "invalid long URL",
		},
		"valid_http_url": {
			url: URL{
				ID:        validUUID,
				Code:      "xyz789",
				LongURL:   "http://example.com/path?query=value",
				CreatedAt: now,
				ExpiresAt: future,
			},
			wantErr: false,
		},
		"valid_https_url_with_port": {
			url: URL{
				ID:        validUUID,
				Code:      "def456",
				LongURL:   "https://example.com:8080/path",
				CreatedAt: now,
				ExpiresAt: future,
			},
			wantErr: false,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			err := tc.url.Validate()

			if tc.wantErr {
				if err == nil {
					t.Errorf("expected error but got none")
					return
				}
				if tc.errMsg != "" && !strings.Contains(err.Error(), tc.errMsg) {
					t.Errorf("expected error message to start with %q, got %q", tc.errMsg, err.Error())
				}
				return
			}
			if err != nil {
				t.Errorf("expected no error but got: %v", err)
			}

		})
	}
}
