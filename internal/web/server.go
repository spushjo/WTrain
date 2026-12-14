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

	"github.com/spushjo/wtrain/internal/web/controller"
)

// ShutdownTimeout bounds the graceful stop after SIGINT or SIGTERM.
const ShutdownTimeout = 10 * time.Second

// Options are what the HTTP layer needs from the rest of the binary.
type Options struct {
	BasePath      string
	Version       string
	Dist          fs.FS
	SchemaVersion func(context.Context) (int, error)
}

// New builds the Gin engine from the route registry.
func New(o Options) (http.Handler, error) {
	fallback, err := spaFallback(o.Dist, o.BasePath)
	if err != nil {
		return nil, err
	}
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	base := engine.Group(strings.TrimSuffix(o.BasePath, "/"))
	for _, r := range Routes(o) {
		base.Handle(r.Method, r.Path, handlers(r)...)
	}
	engine.NoRoute(fallback)
	return engine, nil
}

// handlers binds the body of every route that declares a Request, so none can forget to reject unknown fields.
func handlers(r Route) []gin.HandlerFunc {
	if r.Request == nil {
		return []gin.HandlerFunc{r.Handler}
	}
	return []gin.HandlerFunc{controller.BindJSON(r.Request), r.Handler}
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
