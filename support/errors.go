// HTTP error helpers map domain failures to 401, 403, 404, and 422.
package support

import "net/http"

type ClientError struct {
	Status  int
	Message string
}

func (e *ClientError) Error() string { return e.Message }

func (e *ClientError) StatusCode() int {
	if e.Status == 0 {
		return http.StatusUnprocessableEntity
	}
	return e.Status
}

func Unprocessable(message string) *ClientError {
	return &ClientError{Status: http.StatusUnprocessableEntity, Message: message}
}

func Forbidden(message string) *ClientError {
	return &ClientError{Status: http.StatusForbidden, Message: message}
}

func Unauthorized(message string) *ClientError {
	return &ClientError{Status: http.StatusUnauthorized, Message: message}
}

func Conflict(message string) *ClientError {
	return &ClientError{Status: http.StatusConflict, Message: message}
}

func NotFound(message string) *ClientError {
	return &ClientError{Status: http.StatusNotFound, Message: message}
}
