// HTTP error helpers map domain failures to 401, 403, 404, and 422.
package support

import "net/http"

// ClientError is a domain failure with an HTTP status and a client-safe message.
type ClientError struct {
	Status  int
	Message string
}

// Error returns the client-safe message.
func (e *ClientError) Error() string { return e.Message }

// StatusCode returns the HTTP status, defaulting to 422 when Status is unset.
func (e *ClientError) StatusCode() int {
	if e.Status == 0 {
		return http.StatusUnprocessableEntity
	}
	return e.Status
}

// Unprocessable returns a 422 client error.
func Unprocessable(message string) *ClientError {
	return &ClientError{Status: http.StatusUnprocessableEntity, Message: message}
}

// Forbidden returns a 403 client error.
func Forbidden(message string) *ClientError {
	return &ClientError{Status: http.StatusForbidden, Message: message}
}

// Unauthorized returns a 401 client error.
func Unauthorized(message string) *ClientError {
	return &ClientError{Status: http.StatusUnauthorized, Message: message}
}

// Conflict returns a 409 client error.
func Conflict(message string) *ClientError {
	return &ClientError{Status: http.StatusConflict, Message: message}
}

// NotFound returns a 404 client error.
func NotFound(message string) *ClientError {
	return &ClientError{Status: http.StatusNotFound, Message: message}
}
