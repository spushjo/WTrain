// Package apierr writes the error envelope of 04-api.md, "Error envelope".
package apierr

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/web/apitypes"
)

// Statuses is the code→status table of 04-api.md, "Error envelope". Each code also
// needs its api.error.<code> key in en-US.json (i18n.TestErrorKeysExist).
var Statuses = map[string]int{
	"bad_request":       http.StatusBadRequest,
	"validation_failed": http.StatusBadRequest,
	"not_found":         http.StatusNotFound,
	"unavailable":       http.StatusServiceUnavailable,
}

// Error is an API error; its HTTP status comes from Statuses.
type Error struct {
	Code    string
	Message string
	Fields  []apitypes.FieldError
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

var (
	NotFound    = &Error{Code: "not_found", Message: "No such route or resource."}
	Unavailable = &Error{Code: "unavailable", Message: "The database is not reachable."}
)

// BadRequest is a body or parameter that cannot be read at all.
func BadRequest(message string) *Error {
	return &Error{Code: "bad_request", Message: message}
}

// Validation names the request fields that break the shape or its constraints.
func Validation(fields ...apitypes.FieldError) *Error {
	return &Error{Code: "validation_failed", Message: "Some request fields are invalid.", Fields: fields}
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
	c.AbortWithStatusJSON(Statuses[e.Code], envelope{body{
		Code:       e.Code,
		Message:    e.Message,
		MessageKey: "api.error." + e.Code,
		Fields:     fields,
		RequestID:  c.Writer.Header().Get("X-Request-ID"),
	}})
}
