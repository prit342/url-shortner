package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

// this dummy handler will be wrapped by the middleware
func createHandler(statusCode int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(statusCode)
	}
}

func TestAuthWithAPIKeyMiddleware(t *testing.T) {

	tests := []struct {
		name               string
		apiKey             string
		requestMethod      string
		headerKey          string
		headerValue        string
		wantStatus         int
		responseStatusCode int
	}{
		{
			name:               "valid API key",
			apiKey:             "test-api-key",
			requestMethod:      "DELETE",
			headerKey:          "X-API-Key",
			headerValue:        "test-api-key",
			wantStatus:         http.StatusOK,
			responseStatusCode: http.StatusOK,
		},
		{
			name:               "invalid API key",
			apiKey:             "test-api-key",
			requestMethod:      "DELETE",
			headerKey:          "X-API-Key",
			headerValue:        "wrong-api-key",
			wantStatus:         http.StatusUnauthorized,
			responseStatusCode: http.StatusOK,
		},
		{
			name:          "missing API key",
			apiKey:        "test-api-key",
			requestMethod: "DELETE",
			headerKey:     "X-API-Key",
			headerValue:   "",
			wantStatus:    http.StatusUnauthorized,
		},
		{
			name:          "wrong header for the API key",
			apiKey:        "test-api-key",
			requestMethod: "DELETE",
			headerKey:     "Authorization",
			headerValue:   "Bearer: " + "test-api-key",
			wantStatus:    http.StatusUnauthorized,
		},
		{
			name:               "invalid HTTP request",
			apiKey:             "test-api-key",
			requestMethod:      "PUT",
			headerKey:          "X-API-Key",
			headerValue:        "test-api-key",
			wantStatus:         http.StatusMethodNotAllowed,
			responseStatusCode: http.StatusOK,
		},
		{
			name:               "request should match undelying handler when api keys are correct",
			apiKey:             "test-api-key",
			requestMethod:      "DELETE",
			headerKey:          "X-API-Key",
			headerValue:        "test-api-key",
			wantStatus:         http.StatusBadRequest,
			responseStatusCode: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		tt := tt // caputring inline variable, not needed in newer versions of go
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(tt.requestMethod, "/v1/urls/abc123", nil)
			rr := httptest.NewRecorder()
			// set api key as per our test case
			req.Header.Set(tt.headerKey, tt.headerValue)

			// create the middleware-wrapped handler
			wrappedHandler := authWithAPIKeyMiddleware(tt.apiKey, http.MethodDelete, createHandler(tt.responseStatusCode))
			// call the wrapped handler with our request and response recorder
			wrappedHandler(rr, req)

			require.NotNil(t, rr)
			require.NotNil(t, rr.Result())
			require.Equal(t, tt.wantStatus, rr.Result().StatusCode)
		})
	}
}
