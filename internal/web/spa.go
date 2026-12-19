package web

import (
	"bytes"
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/web/apierr"
	"github.com/spushjo/wtrain/internal/web/middleware"
)

// spaFallback answers every request no route matched (open-questions.md, R4-8).
func spaFallback(dist fs.FS, basePath string) (gin.HandlerFunc, error) {
	index, err := fs.ReadFile(dist, "index.html")
	if err != nil {
		return nil, fmt.Errorf("embedded frontend has no index.html (run make dist-stub or make build): %w", err)
	}
	// Without the closing ">" this matches both <base href="/"> and Prettier's <base href="/" />.
	index = bytes.Replace(index, []byte(`<base href="/"`), []byte(`<base href="`+basePath+`"`), 1)
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		switch {
		case !strings.HasPrefix(path, basePath):
			c.Status(http.StatusNotFound)
			c.Writer.WriteHeaderNow()
		case strings.HasPrefix(path, basePath+"api/"):
			apierr.Write(c, apierr.NotFound)
		case c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead:
			if name := strings.TrimPrefix(path, basePath); isDistFile(dist, name) {
				serveDistFile(c, dist, name)
				return
			}
			c.Header("Cache-Control", "no-cache")
			nonce := []byte(`<script nonce="` + middleware.NonceOf(c) + `"`)
			c.Data(http.StatusOK, "text/html; charset=utf-8", bytes.ReplaceAll(index, []byte("<script"), nonce))
		default:
			apierr.Write(c, apierr.NotFound)
		}
	}, nil
}

// isDistFile excludes index.html, which is only ever sent with the base path substituted.
func isDistFile(dist fs.FS, name string) bool {
	if name == "index.html" || !fs.ValidPath(name) {
		return false
	}
	info, err := fs.Stat(dist, name)
	return err == nil && info.Mode().IsRegular()
}

// serveDistFile caches Vite's content-hashed assets/ forever and revalidates the rest (06, "Request lifecycle").
func serveDistFile(c *gin.Context, dist fs.FS, name string) {
	if strings.HasPrefix(name, "assets/") {
		c.Header("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		c.Header("Cache-Control", "no-cache")
	}
	// Go's MIME table lacks .webmanifest, and a sniffed text/plain manifest is not installable (R4-28).
	if path.Ext(name) == ".webmanifest" {
		c.Header("Content-Type", "application/manifest+json")
	}
	http.ServeFileFS(c.Writer, c.Request, dist, name)
}
