package service

import (
	"context"
	"testing"

	"github.com/prit342/url-shortner/internal/domain"
	"github.com/prit342/url-shortner/internal/mocks"
	"github.com/prit342/url-shortner/internal/store"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestURLService_GetURLByShortCode(t *testing.T) {
	// list of test cases for GetURLByShortCode method
	tests := []struct {
		name       string                   // human-readable test case name
		shortCode  string                   // short code that will be looked up in the database
		mockSetup  func(*mocks.MockURLRepo) // function to configure mock expectations, allows us to mock different scenarios
		wantErr    bool                     // whether we expect an error
		wantErrMsg string                   // partial error string message to verify
	}{
		{
			name:      "success case",
			shortCode: "abc123", // Valid 6-character short code
			mockSetup: func(m *mocks.MockURLRepo) {
				// Create the expected return value from the repository
				expectedURL := &domain.URL{
					ID:      "test-id",
					Code:    "abc123",
					LongURL: "https://example.com",
				}

				// Set expectation on the mock:
				// - Method: GetURLByShortCode
				// - Parameters: any context, specific shortCode "abc123"
				// - Returns: our expectedURL and nil error
				// - Times(1): expect exactly one call (gomock will verify this)
				m.EXPECT().
					GetURLByShortCode(gomock.Any(), "abc123").
					Return(expectedURL, nil).
					Times(1)
			},
			wantErr: false, // We expect this test to succeed
		},
		{
			name:      "not found error",
			shortCode: "notfnd", // Valid format but doesn't exist in "database"
			mockSetup: func(m *mocks.MockURLRepo) {
				// Mock the repository to return the specific "not found" error
				// This simulates when a record doesn't exist in the database
				m.EXPECT().
					GetURLByShortCode(gomock.Any(), "notfnd").
					Return(nil, store.ErrURLNotFound). // Return the sentinel error
					Times(1)
			},
			wantErr:    true,                    // We expect an error
			wantErrMsg: "record does not exist", // The service wraps the error with this message
		},
		{
			name:      "empty short code",
			shortCode: "",                            // Invalid input: empty string
			mockSetup: func(m *mocks.MockURLRepo) {}, // No mock expectation needed
			// Why no mock? Because the service validates input BEFORE calling repository
			// The validation will fail and return early, never reaching the repository
			wantErr:    true,
			wantErrMsg: "cannot be empty", // Expected validation error message
		},
		{
			name:      "invalid length",
			shortCode: "abc",                         // Invalid input: wrong length (3 chars instead of 6)
			mockSetup: func(m *mocks.MockURLRepo) {}, // No mock expectation needed
			// Same as above - validation happens before repository call
			wantErr:    true,
			wantErrMsg: "must be 6 characters long", // Expected validation error message
		},
	}

	// Iterate through each test case
	for _, tt := range tests {
		// Run each test case as a subtest with its name
		// This provides better test output and allows running individual test cases
		t.Run(tt.name, func(t *testing.T) {
			// Create a new gomock controller for THIS specific test case
			// This ensures complete isolation between test cases
			ctrl := gomock.NewController(t)

			// Schedule cleanup - this will verify all mock expectations were met
			// If a mock expectation wasn't called the expected number of times,
			// ctrl.Finish() will fail the test
			defer ctrl.Finish()

			// Create a new mock repository instance tied to this controller
			mockURLRepo := mocks.NewMockURLRepo(ctrl)

			// Execute the mock setup function for this test case
			// This configures what the mock should expect and return
			tt.mockSetup(mockURLRepo)

			// Create the store wrapper that holds our mock repository
			// This mimics the real Store struct but with a mock repository
			mockStore := &store.Store{URLRepo: mockURLRepo}

			// Create the service instance with the mock store
			// From this point, any repository calls will go to our mock
			service, err := NewURLService(mockStore)
			assert.NoError(t, err) // Ensure service creation didn't fail

			// Execute the actual method we're testing
			// This is the "Act" phase of the test
			result, err := service.GetURLByShortCode(context.Background(), tt.shortCode)

			// Assert the results based on our expectations
			if tt.wantErr {
				// We expected an error, so verify:
				assert.Error(t, err)     // An error occurred
				if tt.wantErrMsg != "" { // If we specified an error message
					assert.Contains(t, err.Error(), tt.wantErrMsg) // Verify it contains our expected text
				}
				assert.Nil(t, result) // When there's an error, result should be nil
			} else {
				// We expected success, so verify:
				assert.NoError(t, err)   // No error occurred
				assert.NotNil(t, result) // Result should not be nilcc
			}
		})
	}
}
