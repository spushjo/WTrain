// Package web serves the API, the health check and the embedded SPA under the base path.
package web

import (
	"context"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/service/analyticssvc"
	"github.com/spushjo/wtrain/internal/service/authsvc"
	"github.com/spushjo/wtrain/internal/service/backupsvc"
	"github.com/spushjo/wtrain/internal/service/exercisesvc"
	"github.com/spushjo/wtrain/internal/service/exportsvc"
	"github.com/spushjo/wtrain/internal/service/profilesvc"
	"github.com/spushjo/wtrain/internal/service/tokensvc"
	"github.com/spushjo/wtrain/internal/service/workoutsvc"
	"github.com/spushjo/wtrain/internal/web/controller"
	"github.com/spushjo/wtrain/internal/web/middleware"
)

// ShutdownTimeout bounds the graceful stop after SIGINT or SIGTERM.
const ShutdownTimeout = 10 * time.Second

// Options are what the HTTP layer needs from the rest of the binary.
type Options struct {
	BasePath       string
	Version        string
	Dist           fs.FS
	SchemaVersion  func(context.Context) (int, error)
	Auth           *authsvc.Service
	Profiles       *profilesvc.Service
	Tokens         *tokensvc.Service
	Exercises      *exercisesvc.Service
	Workouts       *workoutsvc.Service
	Analytics      *analyticssvc.Service
	Exports        *exportsvc.Service
	Backups        *backupsvc.Service
	Throttle       *middleware.LoginThrottle
	CookieSecure   string
	TrustedProxies []string
}

// New builds the Gin engine from the route registry.
func New(o Options) (http.Handler, error) {
	fallback, err := spaFallback(o.Dist, o.BasePath)
	if err != nil {
		return nil, err
	}
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	// Gin trusts every proxy until told otherwise; the login throttle keys on the client IP (I1-2).
	if err := engine.SetTrustedProxies(o.TrustedProxies); err != nil {
		return nil, err
	}
	// AccessLog wraps Recover, so a recovered panic still gets its access line, with status 500.
	engine.Use(middleware.RequestID, middleware.AccessLog, middleware.Recover, middleware.SecurityHeaders, middleware.BodyLimit)
	authenticate := middleware.Authenticate(o.Auth, sessionCookies(o))
	base := engine.Group(strings.TrimSuffix(o.BasePath, "/"))
	for _, r := range Routes(o) {
		base.Handle(r.Method, ginPath(r.Path), handlers(r, authenticate)...)
	}
	engine.NoRoute(fallback)
	return engine, nil
}

// handlers names the route for the access log, puts authentication, CSRF and the scope check before every
// non-public route and binds every declared Request, so no route can forget any of them.
func handlers(r Route, authenticate gin.HandlerFunc) []gin.HandlerFunc {
	chain := []gin.HandlerFunc{middleware.Route(r.Path)}
	if r.Scope != ScopePublic {
		chain = append(chain, authenticate, middleware.CSRF, middleware.RequireScope(string(r.Scope)))
	}
	if r.Request != nil {
		chain = append(chain, controller.BindJSON(r.Request))
	}
	return append(chain, r.Handler)
}

// ginPath turns 04-api.md's {id} into Gin's :id.
func ginPath(path string) string {
	return strings.NewReplacer("{", ":", "}", "").Replace(path)
}

func sessionCookies(o Options) middleware.Cookies {
	return middleware.NewCookies(o.BasePath, o.CookieSecure, o.TrustedProxies)
}

// Serve serves h on ln (over TLS when certFile is set) until ctx ends, then shuts down gracefully.
func Serve(ctx context.Context, ln net.Listener, h http.Handler, certFile, keyFile string) error {
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second}
	errc := make(chan error, 1)
	go func() {
		if certFile != "" {
			errc <- srv.ServeTLS(ln, certFile, keyFile)
		} else {
			errc <- srv.Serve(ln)
		}
	}()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-errc; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
