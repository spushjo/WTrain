package web

import (
	"bytes"
	"fmt"
	"io/fs"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/web/apierr"
)

// spaFallback answers every request no route matched (open-questions.md, R4-8).
func spaFallback(dist fs.FS, basePath string) (gin.HandlerFunc, error) {
	index, err := fs.ReadFile(dist, "index.html")
	if err != nil {
		return nil, fmt.Errorf("embedded frontend has no index.html (run make dist-stub or make build): %w", err)
	}
	index = bytes.Replace(index, []byte(`<base href="/">`), []byte(`<base href="`+basePath+`">`), 1)
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		switch {
		case !strings.HasPrefix(path, basePath):
			c.Status(http.StatusNotFound)
			c.Writer.WriteHeaderNow()
		case strings.HasPrefix(path, basePath+"api/"):
			apierr.Write(c, apierr.NotFound)
		case c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead:
			c.Data(http.StatusOK, "text/html; charset=utf-8", index)
		default:
			apierr.Write(c, apierr.NotFound)
		}
	}, nil
}
