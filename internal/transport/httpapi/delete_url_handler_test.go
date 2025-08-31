package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/prit342/url-shortner/internal/app"
	"github.com/prit342/url-shortner/internal/config"
	"github.com/prit342/url-shortner/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// TestDeleteURLByIDHandler tests the handler for deleting URLs by their unique identifier
func TestDeleteURLByIDHandler(t *testing.T) {
	testCases := []struct {
		name               string                              // descriptive name for the test case
		urlID              string                              // the URL identifier to pass in the request
		wantHTTPStatusCode int                                 // expected HTTP response status code
		requestMethod      string                              // which HTTP method to use
		mockSetup          func(*mocks.MockURLService, string) // function to configure mock expectations
		addURLParamID      bool                                // should we add the URL parameter into the request
	}{
		{
			name:               "valid deletion request with proper UUID",
			urlID:              "550e6600-e29b-41d4-a716-446655440000", // valid UUID format
			wantHTTPStatusCode: http.StatusOK,                          // handler returns 200 for successful deletion
			requestMethod:      http.MethodDelete,
			mockSetup: func(m *mocks.MockURLService, urlID string) {
				// Configure the mock to expect a call to DeleteURLByID with the specific UUID
				// and return no error (successful deletion)
				m.EXPECT().
					DeleteURLByID(gomock.Any(), urlID).
					Return(nil)
			},
			addURLParamID: true,
		},
		{
			name:               "valid deletion request but wrong HTTP request",
			urlID:              "550e6600-e29b-41d4-a716-446655440000",         // valid UUID format
			wantHTTPStatusCode: http.StatusMethodNotAllowed,                    // handler returns 200 for successful deletion
			requestMethod:      http.MethodGet,                                 // only DELETE is allowed
			mockSetup:          func(m *mocks.MockURLService, urlID string) {}, // we should not hit this in this test case
			addURLParamID:      true,
		},
		{
			name:               "invalid deletion request with wrong UUID",
			urlID:              "550e8400", // in-valid UUID format
			wantHTTPStatusCode: http.StatusBadRequest,
			requestMethod:      http.MethodDelete,                              // only DELETE is allowed
			mockSetup:          func(m *mocks.MockURLService, urlID string) {}, // we should not hit this in this test case
			addURLParamID:      true,
		},
		{
			name:               "valid request but underlying service layer errors out",
			urlID:              "550e6600-f29c-41e4-a716-446655441111", // valid UUID format
			wantHTTPStatusCode: http.StatusInternalServerError,         // handler returns 200 for successful deletion
			requestMethod:      http.MethodDelete,
			mockSetup: func(m *mocks.MockURLService, urlID string) {
				// Configure the mock to expect a call to DeleteURLByID with the specific UUID
				// and return no error (successful deletion)
				m.EXPECT().
					DeleteURLByID(gomock.Any(), urlID).
					Return(errors.New("mimic service layer failuer"))
			},
			addURLParamID: true,
		},
		{
			name:               "empty ID paramter in the request",
			urlID:              "550e6600-f29c-41e4-a716-446655441111", // valid UUID format
			wantHTTPStatusCode: http.StatusBadRequest,                  // handler returns 200 for successful deletion
			requestMethod:      http.MethodDelete,
			mockSetup:          func(m *mocks.MockURLService, urlID string) {},
			addURLParamID:      false, // pass in empty URL paramter of id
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
			tt.mockSetup(mockURLSvc, tt.urlID)

			// create an HTTP GET request to the delete endpoint
			req := httptest.NewRequest(tt.requestMethod, "/v1/urls/"+tt.urlID, nil)

			if tt.addURLParamID {
				// create an empty chi router context to simulate URL parameter extraction
				rctx := chi.NewRouteContext()
				// for paramter called id, the value is always set to tt.urlID
				rctx.URLParams.Add("id", tt.urlID)
				// attach the route context to the HTTP request using chi's special context key
				// this ensures that chi.URLParam(r, "id") works in the handler
				req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
			}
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
			s.deleteURLByID(rr, req)

			// verify the HTTP status code matches our expectation
			require.Equal(t, tt.wantHTTPStatusCode, rr.Result().StatusCode)

		})
	}
}
