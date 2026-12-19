package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/uuidv7"
)

const routeKey = "wtrain.route"

// RequestID names the request in X-Request-ID, which the error envelope and every log line of it repeat.
func RequestID(c *gin.Context) {
	c.Header("X-Request-ID", uuidv7.New())
}

// Route records the registry template the request matched, the only path the access log may name.
func Route(template string) gin.HandlerFunc {
	return func(c *gin.Context) { c.Set(routeKey, template) }
}

// AccessLog writes 06-architecture.md's one line per request; it never reads bodies, cookies or headers
// other than the request id, so no secret can reach it.
func AccessLog(c *gin.Context) {
	start := time.Now()
	c.Next()
	slog.InfoContext(c.Request.Context(), "http",
		"method", c.Request.Method,
		"route", c.GetString(routeKey),
		"status", c.Writer.Status(),
		"duration_ms", time.Since(start).Milliseconds(),
		"bytes", max(c.Writer.Size(), 0),
		"request_id", c.Writer.Header().Get("X-Request-ID"),
		"principal", principalName(c),
	)
}

func principalName(c *gin.Context) string {
	p, ok := c.Get(principalKey)
	switch {
	case !ok:
		return "anonymous"
	case p.(Principal).Session != nil:
		return "session"
	}
	return "token:" + p.(Principal).TokenPrefix
}
