package middleware

import (
	"fmt"
	"log/slog"
	"runtime/debug"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/web/apierr"
)

// Recover turns a panic into 500 internal and logs it with its stack and the request id
// (06-architecture.md, "Observability").
func Recover(c *gin.Context) {
	defer func() {
		if p := recover(); p != nil {
			slog.ErrorContext(c.Request.Context(), "panic", "panic", fmt.Sprint(p), "stack", string(debug.Stack()),
				"request_id", c.Writer.Header().Get("X-Request-ID"), "route", c.GetString(routeKey))
			apierr.Write(c, apierr.Internal)
		}
	}()
	c.Next()
}
