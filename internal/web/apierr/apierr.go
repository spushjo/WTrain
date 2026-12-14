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
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

var (
	NotFound    = &Error{http.StatusNotFound, "not_found", "No such route or resource."}
	Unavailable = &Error{http.StatusServiceUnavailable, "unavailable", "The database is not reachable."}
)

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
	c.AbortWithStatusJSON(e.Status, envelope{body{
		Code:       e.Code,
		Message:    e.Message,
		MessageKey: "api.error." + e.Code,
		Fields:     []apitypes.FieldError{},
		RequestID:  c.Writer.Header().Get("X-Request-ID"),
	}})
}
