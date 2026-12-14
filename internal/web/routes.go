package web

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/web/apitypes"
	"github.com/spushjo/wtrain/internal/web/controller"
)

// Scope is who may call a route (04-api.md, "Authentication and scopes").
type Scope string

const ScopePublic Scope = "public"

// Route is one entry of THE route registry (ADR-0015); Path is relative to the base path.
type Route struct {
	Method   string
	Path     string
	Scope    Scope
	Handler  gin.HandlerFunc
	Request  any
	Response any
	Summary  string
}

func routes(o Options) []Route {
	return []Route{
		{
			Method: http.MethodGet, Path: "/healthz", Scope: ScopePublic,
			Handler:  controller.Healthz(o.Version, o.SchemaVersion),
			Response: apitypes.Health{},
			Summary:  "Report that the service and its database are up",
		},
	}
}
