package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/prit342/url-shortner/internal/app"
	"github.com/prit342/url-shortner/internal/config"
	"github.com/prit342/url-shortner/internal/domain"
	"github.com/prit342/url-shortner/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// mocked application configuration for dependency injection
var appConfig = config.APPConfig{
	BaseURL:     "http://localhost:12345",
	DataSrcName: "postgres://user:password@localhost:5432/urlshortener",
	AppPort:     "12345",
}

func TestCreateShortURLHandler(t *testing.T) {
	testCases := []struct {
		name               string // name of the test
		wantShortCode      string // whether to check the response body
		requestJson        string // json request to pass to the handle
		wantHTTPStatusCode int    // what status code do we expect
		mockSetup          func(m *mocks.MockURLService)
		wantValidResp      bool // we expect a valid response from the API
	}{
		{
			name:               "valid request",
			wantShortCode:      "abc123",
			requestJson:        `{ "long_url": "https://www.example.com", "expires_after": "1h" }`,
			wantHTTPStatusCode: http.StatusCreated,
			wantValidResp:      true,
			mockSetup: func(m *mocks.MockURLService) {
				m.EXPECT().
					Create(gomock.Any(), "https://www.example.com", gomock.Any()).
					Return(
						&domain.URL{
							ID:        uuid.NewString(),
							Code:      "abc123",
							LongURL:   "http://example.com",
							CreatedAt: time.Now(),
							ExpiresAt: time.Now().Add(15 * time.Hour),
						},
						nil,
					)
			},
		},
		{
			name:               "invalid JSON payload",
			requestJson:        `{ "long_url": "https://www.example.com", "expires_after": "1h"`, // missing closing brace
			wantHTTPStatusCode: http.StatusBadRequest,
			wantValidResp:      false,
			mockSetup:          func(m *mocks.MockURLService) {},
		},
		{
			name:               "invalid expires_after format with invalid string",
			requestJson:        `{ "long_url": "https://www.example.com", "expires_after": "invalid" }`,
			wantHTTPStatusCode: http.StatusBadRequest,
			wantValidResp:      false,
			mockSetup:          func(m *mocks.MockURLService) {},
		},
		{
			name:               "invalid expires_after format with empty string",
			requestJson:        `{ "long_url": "https://www.example.com", "expires_after": "" }`,
			wantHTTPStatusCode: http.StatusBadRequest,
			wantValidResp:      false,
			mockSetup:          func(m *mocks.MockURLService) {},
		},
		{
			name:               "invalid log_url in the request",
			requestJson:        `{ "long_url": "not-a-valid-url", "expires_after": "1h" }`,
			wantHTTPStatusCode: http.StatusBadRequest,
			wantValidResp:      false,
			mockSetup:          func(m *mocks.MockURLService) {},
		},
		{
			name:               "empty long_url in the the request",
			requestJson:        `{ "long_url": "", "expires_after": "1h" }`,
			wantHTTPStatusCode: http.StatusBadRequest,
			wantValidResp:      false,
			mockSetup:          func(m *mocks.MockURLService) {},
		},
		{
			name:               "valid log_url with port in request",
			wantShortCode:      "port123",
			requestJson:        `{ "long_url": "https://example.com:8080/path", "expires_after": "2h" }`,
			wantHTTPStatusCode: http.StatusCreated,
			wantValidResp:      true,
			mockSetup: func(m *mocks.MockURLService) {
				m.EXPECT().
					Create(gomock.Any(), "https://example.com:8080/path", gomock.Any()).
					Return(
						&domain.URL{
							ID:        uuid.NewString(),
							Code:      "port123",
							LongURL:   "https://example.com:8080/path",
							CreatedAt: time.Now(),
							ExpiresAt: time.Now().Add(2 * time.Hour),
						},
						nil,
					)
			},
		},
		{
			name:               "valid long_url with query params in the reqeust",
			wantShortCode:      "query123",
			requestJson:        `{ "long_url": "https://example.com/search?q=test&sort=name", "expires_after": "30m" }`,
			wantHTTPStatusCode: http.StatusCreated,
			wantValidResp:      true,
			mockSetup: func(m *mocks.MockURLService) {
				m.EXPECT().
					Create(gomock.Any(), "https://example.com/search?q=test&sort=name", gomock.Any()).
					Return(
						&domain.URL{
							ID:        uuid.NewString(),
							Code:      "query123",
							LongURL:   "https://example.com/search?q=test&sort=name",
							CreatedAt: time.Now(),
							ExpiresAt: time.Now().Add(30 * time.Minute),
						},
						nil,
					)
			},
		},
		{
			name:               "valid log_url with fragment in request",
			wantShortCode:      "frag123",
			requestJson:        `{ "long_url": "https://example.com/page#section1", "expires_after": "24h" }`,
			wantHTTPStatusCode: http.StatusCreated,
			wantValidResp:      true,
			mockSetup: func(m *mocks.MockURLService) {
				m.EXPECT().
					Create(gomock.Any(), "https://example.com/page#section1", gomock.Any()).
					Return(
						&domain.URL{
							ID:        uuid.NewString(),
							Code:      "frag123",
							LongURL:   "https://example.com/page#section1",
							CreatedAt: time.Now(),
							ExpiresAt: time.Now().Add(24 * time.Hour),
						},
						nil,
					)
			},
		},
		{
			name: "large message body",
			// send large but valid request body
			requestJson:        fmt.Sprintf(`{ "long_url": "https://www.example.com/%s", "expires_after": "1h" }`, strings.Repeat("A", 257*1024)),
			wantHTTPStatusCode: http.StatusBadRequest,
			mockSetup:          func(m *mocks.MockURLService) {},
		},
		{
			name:               "error from the URL service",
			wantShortCode:      "", // we do not expect any short code, as the underlying URL service will return an error
			requestJson:        `{ "long_url": "https://www.example.com", "expires_after": "1h" }`,
			wantHTTPStatusCode: http.StatusInternalServerError,
			wantValidResp:      false,
			mockSetup: func(m *mocks.MockURLService) {
				m.EXPECT().
					Create(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(
						nil,
						errors.New("mocked database error from storage layer"),
					)
			},
		},
	}

	for _, tt := range testCases {
		tt := tt // capture range variable, not need in Go 1.21+
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			mockURLSvc := mocks.NewMockURLService(ctrl)
			tt.mockSetup(mockURLSvc)
			req := httptest.NewRequest("POST", "/v1/urls/", strings.NewReader(tt.requestJson))
			req.Header.Set("Content-Type", "application/json")

			// use a new recorder for each test case
			rr := httptest.NewRecorder()
			// create a new server instance with the mock service
			// and the app config
			a, err := app.New(mockURLSvc, &appConfig)
			require.NoError(t, err)
			// our handlers hang off the server, so we create a new server instance
			s := &Server{
				app:     a,
				handler: nil,
			}
			// call the handler with the recorder and request
			s.createShortURLHandler(rr, req)

			// t.Logf("Response: %v", rr.Body.String())
			// t.Logf("%+v", rr.Result())
			// ensure that the status code is what we expect
			require.Equal(t, tt.wantHTTPStatusCode, rr.Result().StatusCode)

			// we read and unmarshal the JSON into the response type, when we expect
			// a valid response of type createShortURLResponse
			if tt.wantValidResp { // if we exepct and error, we don't unmarshal the response
				var createResp createShortURLResponse
				require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &createResp), err)
				if tt.wantShortCode != "" { // if we want to check the response body
					require.Equal(t, createResp.Code, tt.wantShortCode, "Expected short code to be "+tt.wantShortCode)
					_, err = uuid.Parse(createResp.ID) // we should receive a valid UUID
					require.NoError(t, err)
				}
			}

		})
	}

}
