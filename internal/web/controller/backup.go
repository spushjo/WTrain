package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/service/backupsvc"
	"github.com/spushjo/wtrain/internal/web/apierr"
)

// Backup answers GET /api/v1/backup with a verified copy of the whole database.
func Backup(svc *backupsvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		snap, err := svc.Download(c.Request.Context())
		if err != nil {
			apierr.Write(c, err)
			return
		}
		defer snap.Close()
		c.DataFromReader(http.StatusOK, snap.Size, "application/vnd.sqlite3", snap,
			map[string]string{"Content-Disposition": `attachment; filename="` + snap.Name + `"`})
	}
}
