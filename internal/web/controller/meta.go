// Package controller holds the thin HTTP handlers, one file per resource group.
package controller

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/web/apierr"
	"github.com/spushjo/wtrain/internal/web/apitypes"
	"github.com/spushjo/wtrain/internal/web/openapi"
)

// Healthz answers GET {base}healthz; schemaVersion doubles as the database probe.
func Healthz(version string, schemaVersion func(context.Context) (int, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), time.Second)
		defer cancel()
		v, err := schemaVersion(ctx)
		if err != nil {
			slog.ErrorContext(ctx, "health check: database unreachable", "err", err)
			apierr.Write(c, apierr.Unavailable)
			return
		}
		c.JSON(http.StatusOK, apitypes.Health{Status: "ok", Version: version, SchemaVersion: v, Database: "ok"})
	}
}

// OpenAPI answers GET {base}api/v1/openapi.json with the embedded document.
func OpenAPI(c *gin.Context) {
	c.Data(http.StatusOK, "application/json; charset=utf-8", openapi.Document)
}
