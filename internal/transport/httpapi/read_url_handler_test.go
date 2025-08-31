package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/prit342/url-shortner/internal/app"
	"github.com/prit342/url-shortner/internal/config"
	"github.com/prit342/url-shortner/internal/domain"
	"github.com/prit342/url-shortner/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// TestGetLongURLHandler tests the handler for reteriving URLs by their Short CODE
func TestGetLongURLHandler(t *testing.T) {
	testCases := []struct {
		name               string                              // descriptive name for the test case
		id                 string                              // the URL identifier to pass in the request
		wantHTTPStatusCode int                                 // expected HTTP response status code
		requestMethod      string                              // which HTTP method to use
		mockSetup          func(*mocks.MockURLService, string) // function to configure mock expectations
		wantValidResp      bool
	}{
		{
			name:               "valid request with valid UUID",
			id:                 "99bfe92b-6ff8-4ff1-ac18-51dfcc28f856", // valid UUID
			wantHTTPStatusCode: http.StatusOK,
			requestMethod:      http.MethodGet,
			mockSetup: func(m *mocks.MockURLService, id string) {
				m.EXPECT().
					GetURLByID(gomock.Any(), id).
					Return(&domain.URL{
						ID:        id,
						LongURL:   "https://www.example.com",
						Code:      "abc123",
						CreatedAt: time.Now(),
						ExpiresAt: time.Now().Add(24 * time.Hour),
					}, nil)
			},
		},
		{
			name:               "invalid request with empty id",
			id:                 "",
			wantHTTPStatusCode: http.StatusBadRequest,
			requestMethod:      http.MethodGet,
			mockSetup:          func(m *mocks.MockURLService, urlID string) {}, // we should not hit this in this test case
			wantValidResp:      false,                                          // being explicit here
		},
		{
			name:               "valid request with invalid uuid for ID",
			id:                 "yyyyyxxzzzzzz",
			wantHTTPStatusCode: http.StatusBadRequest,
			requestMethod:      http.MethodGet,
			mockSetup:          func(m *mocks.MockURLService, urlID string) {}, // we should not hit this in this test case
		},
		{
			name:               "request other than GET should fail",
			id:                 "yyyyyxxzzzzzz", // we should never hit this
			wantHTTPStatusCode: http.StatusMethodNotAllowed,
			requestMethod:      http.MethodPost,                                // invalid method, as only GET is allowed
			mockSetup:          func(m *mocks.MockURLService, urlID string) {}, // we should not hit this in this test case
		},
		{
			name:               "valid request but URL service layer fails",
			id:                 "99bfe92b-6ff8-4ff1-ac18-51dfcc28f856", // valid request ID
			wantHTTPStatusCode: http.StatusInternalServerError,
			requestMethod:      http.MethodGet,
			mockSetup: func(m *mocks.MockURLService, id string) {
				// Configure the mock to expect a call to GetURLByID with the specific short code
				// and return no error i.e successful retrieval
				m.EXPECT().
					GetURLByID(gomock.Any(), id).
					Return(nil, errors.New("mimic URLService layer failure"))
			},
		},
	}

	for _, tt := range testCases {
		tt := tt // capture the range variable for parallel execution (not needed in Go 1.21+)
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel() // run test cases in parallel for better performance

			// Set up the mock controller for this test case
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			// create a mock URL service and configure its behaviour
			mockURLSvc := mocks.NewMockURLService(ctrl)
			tt.mockSetup(mockURLSvc, tt.id)

			// create an HTTP GET request to the delete endpoint
			req := httptest.NewRequest(tt.requestMethod, "/v1/urls/"+tt.id, nil)

			rctx := chi.NewRouteContext()
			// for paramter called code, the value is always set to tt.shortCode
			rctx.URLParams.Add("id", tt.id)
			// attach the route context to the HTTP request using chi's special context key
			// this ensures that chi.URLParam(r, "code") works in the handler
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
			// create a response recorder to capture the handler's output
			rr := httptest.NewRecorder()

			// Initialise the application with the mock service and configuration
			appCfg := &config.APPConfig{
				BaseURL:     "http://localhost:12345",
				DataSrcName: "postgres://user:password@localhost:5432/urlshortener",
				AppPort:     "12345",
			}
			a, err := app.New(mockURLSvc, appCfg) // both of the parameters needs to not nil
			require.NoError(t, err)

			// create a server instance with the application
			s := &Server{
				app:     a,
				handler: nil,
			}

			// execute the handler under test
			s.getURLHandler(rr, req)

			// verify the HTTP status code matches our expectation
			require.Equal(t, tt.wantHTTPStatusCode, rr.Result().StatusCode)

			if tt.wantValidResp {
				var resp getURLResponse
				err := json.Unmarshal(rr.Body.Bytes(), &resp)
				require.NoError(t, err)
				require.Equal(t, tt.id, resp.ID)
			}

		})
	}
}
