// Package apierr writes the error envelope of 04-api.md, "Error envelope".
package apierr

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/web/apitypes"
)

// Error is an API error with its HTTP status and envelope code.
type Error struct {
	Status  int
	Code    string
	Message string
	Fields  []apitypes.FieldError
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

var (
	NotFound    = &Error{Status: http.StatusNotFound, Code: "not_found", Message: "No such route or resource."}
	Unavailable = &Error{Status: http.StatusServiceUnavailable, Code: "unavailable", Message: "The database is not reachable."}
)

// BadRequest is a body or parameter that cannot be read at all.
func BadRequest(message string) *Error {
	return &Error{Status: http.StatusBadRequest, Code: "bad_request", Message: message}
}

// Validation names the request fields that break the shape or its constraints.
func Validation(fields ...apitypes.FieldError) *Error {
	return &Error{Status: http.StatusBadRequest, Code: "validation_failed", Message: "Some request fields are invalid.", Fields: fields}
}

type envelope struct {
	Error body `json:"error"`
}

type body struct {
	Code       string                `json:"code"`
	Message    string                `json:"message"`
	MessageKey string                `json:"message_key"`
	Fields     []apitypes.FieldError `json:"fields"`
	RequestID  string                `json:"request_id"`
}

// Write answers the request with e's status and envelope and stops the handler chain.
func Write(c *gin.Context, e *Error) {
	fields := e.Fields
	if fields == nil {
		fields = []apitypes.FieldError{}
	}
	c.AbortWithStatusJSON(e.Status, envelope{body{
		Code:       e.Code,
		Message:    e.Message,
		MessageKey: "api.error." + e.Code,
		Fields:     fields,
		RequestID:  c.Writer.Header().Get("X-Request-ID"),
	}})
}
