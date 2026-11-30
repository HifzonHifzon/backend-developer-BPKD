// Package apperr defines business errors that carry a stable error code.
// Domain packages declare their errors with New; the HTTP layer (httpx)
// translates the Kind into a status code. Domain code never imports net/http.
package apperr

// Kind classifies an error for the transport layer.
type Kind int

// Error kinds. httpx maps each kind to one HTTP status code.
const (
	Invalid       Kind = iota + 1 // 400: request is malformed
	NotFound                      // 404: resource does not exist
	Conflict                      // 409: request conflicts with current state
	Unprocessable                 // 422: request is well-formed but breaks a business rule
)

// Error is a business error with a machine-readable code (UPPER_SNAKE_CASE)
// and a human-readable message in Bahasa Indonesia.
type Error struct {
	Kind    Kind
	Code    string
	Message string
}

// New creates a business error.
func New(kind Kind, code, message string) *Error {
	return &Error{Kind: kind, Code: code, Message: message}
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }
