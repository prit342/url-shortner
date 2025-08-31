package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/prit342/url-shortner/internal/app"
	"github.com/prit342/url-shortner/internal/config"
	"github.com/prit342/url-shortner/internal/domain"
	"github.com/prit342/url-shortner/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// TestRedirectToLongURLHandler tests the handler for redirecting short codes to original URLs
func TestRedirectToLongURLHandler(t *testing.T) {
	testCases := []struct {
		name               string                              // name of the test case
		shortCode          string                              // the short code to pass in the request
		requestMethod      string                              // HTTP method to use
		wantHTTPStatusCode int                                 // expected HTTP response status code
		wantLocation       string                              // expected Location header for redirects
		mockSetup          func(*mocks.MockURLService, string) // function to configure mock expectations
	}{
		{
			name:               "valid redirect with proper short code",
			shortCode:          "AbC123",
			requestMethod:      http.MethodGet,
			wantHTTPStatusCode: http.StatusFound,
			wantLocation:       "https://www.example.com",
			mockSetup: func(m *mocks.MockURLService, shortCode string) {
				// Configure the mock to expect a call to GetURLByShortCode with the specific code
				// and return a valid URL that hasn't expired
				// the mocks are generated using "make gen-mocks" command in the Makefile
				m.EXPECT().
					GetURLByShortCode(gomock.Any(), shortCode).
					Return(
						&domain.URL{
							ID:        uuid.NewString(),
							Code:      shortCode,
							LongURL:   "https://www.example.com",
							CreatedAt: time.Now(),
							ExpiresAt: time.Now().Add(24 * time.Hour), // Valid for 24 hours
						},
						nil,
					)
			},
		},
		{
			name:               "invalid HTTP method",
			shortCode:          "AbC123",
			requestMethod:      http.MethodPost,
			wantHTTPStatusCode: http.StatusMethodNotAllowed,
			wantLocation:       "",
			mockSetup:          func(m *mocks.MockURLService, code string) {}, // No mock calls expected
		},
		{
			name:               "empty short code",
			shortCode:          "",
			requestMethod:      http.MethodGet,
			wantHTTPStatusCode: http.StatusBadRequest,
			wantLocation:       "",
			mockSetup:          func(m *mocks.MockURLService, code string) {}, // No mock calls expected
		},
		{
			name:               "invalid short code length",
			shortCode:          "abc", // Too short
			requestMethod:      http.MethodGet,
			wantHTTPStatusCode: http.StatusBadRequest,
			wantLocation:       "",
			mockSetup:          func(m *mocks.MockURLService, code string) {}, // No mock calls expected
		},
		{
			name:               "URL not found in database",
			shortCode:          "NotFnd",
			requestMethod:      http.MethodGet,
			wantHTTPStatusCode: http.StatusNotFound,
			wantLocation:       "",
			mockSetup: func(m *mocks.MockURLService, code string) {
				// Configure the mock to return an error simulating URL not found
				m.EXPECT().
					GetURLByShortCode(gomock.Any(), code).
					Return(nil, errors.New("URL not found"))
			},
		},
		{
			name:               "expired URL",
			shortCode:          "Expird",
			requestMethod:      http.MethodGet,
			wantHTTPStatusCode: http.StatusGone,
			wantLocation:       "",
			mockSetup: func(m *mocks.MockURLService, code string) {
				// Configure the mock to return an expired URL
				m.EXPECT().
					GetURLByShortCode(gomock.Any(), code).
					Return(
						&domain.URL{
							ID:        uuid.NewString(),
							Code:      code,
							LongURL:   "https://www.expired.com",
							CreatedAt: time.Now().Add(-48 * time.Hour), // Created 48 hours ago
							ExpiresAt: time.Now().Add(-24 * time.Hour), // Expired 24 hours ago
						},
						nil,
					)
			},
		},
		{
			name:               "URL with zero expiration time (never expires)",
			shortCode:          "Never1",
			requestMethod:      http.MethodGet,
			wantHTTPStatusCode: http.StatusFound,
			wantLocation:       "https://www.never-expires.com",
			mockSetup: func(m *mocks.MockURLService, code string) {
				// Configure the mock to return a URL with zero expiration time
				m.EXPECT().
					GetURLByShortCode(gomock.Any(), code).
					Return(
						&domain.URL{
							ID:        uuid.NewString(),
							Code:      code,
							LongURL:   "https://www.never-expires.com",
							CreatedAt: time.Now(),
							ExpiresAt: time.Time{}, // Zero time means never expires
						},
						nil,
					)
			},
		},
	}

	for _, tt := range testCases {
		tt := tt // Capture the range variable for parallel execution
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel() // Run test cases in parallel for better performance

			// Set up the mock controller for this test case
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			// Create a mock URL service and configure its behaviour
			mockURLSvc := mocks.NewMockURLService(ctrl)
			tt.mockSetup(mockURLSvc, tt.shortCode)

			// Create an HTTP request with the specified method
			req := httptest.NewRequest(tt.requestMethod, "/"+tt.shortCode, nil)

			// Create an empty chi router context to simulate URL parameter extraction
			rctx := chi.NewRouteContext()
			// For parameter called "code", the value is set to tt.shortCode
			rctx.URLParams.Add("code", tt.shortCode)
			// Attach the route context to the HTTP request using chi's special context key
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

			// Create a response recorder to capture the handler's output
			rr := httptest.NewRecorder()

			// Initialise the application with the mock service and configuration
			appCfg := &config.APPConfig{
				BaseURL:     "http://localhost:12345",
				DataSrcName: "postgres://user:password@localhost:5432/urlshortener", // this any be anything
				AppPort:     "12345",
			}
			a, err := app.New(mockURLSvc, appCfg)
			require.NoError(t, err)

			// Create a server instance with the application
			s := &Server{
				app:     a,
				handler: nil,
			}

			// Execute the handler under test
			s.redirectToLongURLHandler(rr, req)

			// Verify the HTTP status code matches our expectation
			require.Equal(t, tt.wantHTTPStatusCode, rr.Result().StatusCode)

			// For successful redirects, verify the Location header
			if tt.wantLocation != "" {
				location := rr.Header().Get("Location")
				require.Equal(t, tt.wantLocation, location, "Expected Location header to match")
			}
		})
	}
}
