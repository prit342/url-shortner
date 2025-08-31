package httpapi

// errorResponse represents a standard error response structure.
type errorResponse struct {
	Message string `json:"message,omitempty"`
	Status  int    `json:"status,omitempty"`
}

// newErrorResponse creates a new error response with the given message and status code.
func newErrorResponse(message string, status int) *errorResponse {
	return &errorResponse{
		Message: message,
		Status:  status,
	}
}

// implement error interface
func (e *errorResponse) Error() string {
	return e.Message
}

// StatusCode returns the HTTP status code for the error response.
func (e *errorResponse) StatusCode() int {
	return e.Status
}
