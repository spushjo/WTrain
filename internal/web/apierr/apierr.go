// Package apierr writes the error envelope of 04-api.md, "Error envelope".
package apierr

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/web/apitypes"
)

// Statuses is the code→status table of 04-api.md, "Error envelope". Each code also
// needs its api.error.<code> key in en-US.json (i18n.TestErrorKeysExist).
var Statuses = map[string]int{
	"bad_request":         http.StatusBadRequest,
	"validation_failed":   http.StatusBadRequest,
	"unauthenticated":     http.StatusUnauthorized,
	"invalid_credentials": http.StatusUnauthorized,
	"forbidden":           http.StatusForbidden,
	"csrf_failed":         http.StatusForbidden,
	"session_required":    http.StatusForbidden,
	"not_found":           http.StatusNotFound,
	"conflict":            http.StatusConflict,
	"payload_too_large":   http.StatusRequestEntityTooLarge,
	"rate_limited":        http.StatusTooManyRequests,
	"internal":            http.StatusInternalServerError,
	"unavailable":         http.StatusServiceUnavailable,
}

// Error is an API error; its HTTP status comes from Statuses.
type Error struct {
	Code    string
	Message string
	Fields  []apitypes.FieldError
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

var (
	Unauthenticated    = &Error{Code: "unauthenticated", Message: "No valid session or token."}
	InvalidCredentials = &Error{Code: "invalid_credentials", Message: "That username and password don't match."}
	Forbidden          = &Error{Code: "forbidden", Message: "The API token lacks the scope this endpoint requires."}
	CSRFFailed         = &Error{Code: "csrf_failed", Message: "The X-CSRF-Token header is missing or does not match the session."}
	SessionRequired    = &Error{Code: "session_required", Message: "This endpoint needs a browser session; API tokens are refused."}
	NotFound           = &Error{Code: "not_found", Message: "No such route or resource."}
	PayloadTooLarge    = &Error{Code: "payload_too_large", Message: "The request body is over 1 MiB."}
	RateLimited        = &Error{Code: "rate_limited", Message: "Too many failed logins; wait before trying again."}
	Internal           = &Error{Code: "internal", Message: "Something went wrong; the server log has the details."}
	Unavailable        = &Error{Code: "unavailable", Message: "The database is not reachable."}
)

// BadRequest is a body or parameter that cannot be read at all.
func BadRequest(message string) *Error {
	return &Error{Code: "bad_request", Message: message}
}

// Validation names the request fields that break the shape or its constraints.
func Validation(fields ...apitypes.FieldError) *Error {
	return &Error{Code: "validation_failed", Message: "Some request fields are invalid.", Fields: fields}
}

// Conflict names the request fields that clash with a uniqueness or state rule.
func Conflict(fields ...apitypes.FieldError) *Error {
	return &Error{Code: "conflict", Message: "The request clashes with existing data.", Fields: fields}
}

// Write answers the request with err's status and envelope and stops the handler chain.
// Any error that is not an *Error is logged with the request id and answered as 500 internal.
func Write(c *gin.Context, err error) {
	var e *Error
	if !errors.As(err, &e) {
		slog.ErrorContext(c.Request.Context(), "unexpected error", "err", err,
			"request_id", c.Writer.Header().Get("X-Request-ID"), "path", c.Request.URL.Path)
		e = Internal
	}
	fields := e.Fields
	if fields == nil {
		fields = []apitypes.FieldError{}
	}
	c.AbortWithStatusJSON(Statuses[e.Code], apitypes.ErrorEnvelope{Error: apitypes.ErrorBody{
		Code:       e.Code,
		Message:    e.Message,
		MessageKey: "api.error." + e.Code,
		Fields:     fields,
		RequestID:  c.Writer.Header().Get("X-Request-ID"),
	}})
}
