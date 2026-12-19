package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/web/apierr"
)

// MaxBody is the largest request body read (06-architecture.md, "Authentication and security").
const MaxBody = 1 << 20

// BodyLimit refuses a body announced over MaxBody at once and stops reading an unannounced one there;
// BindJSON turns that stop into 413.
func BodyLimit(c *gin.Context) {
	if c.Request.ContentLength > MaxBody {
		apierr.Write(c, apierr.PayloadTooLarge)
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxBody)
}
