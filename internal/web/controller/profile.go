package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/service/profilesvc"
	"github.com/spushjo/wtrain/internal/web/apierr"
	"github.com/spushjo/wtrain/internal/web/apitypes"
	"github.com/spushjo/wtrain/internal/web/middleware"
)

// GetProfile answers GET /api/v1/profile.
func GetProfile(profiles *profilesvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		p, err := profiles.Get(c.Request.Context(), middleware.SessionOf(c).UserID)
		if err != nil {
			apierr.Write(c, err)
			return
		}
		c.JSON(http.StatusOK, profileBody(p))
	}
}

// PatchProfile answers PATCH /api/v1/profile.
func PatchProfile(profiles *profilesvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		body := Body[apitypes.ProfilePatch](c)
		p, err := profiles.Patch(c.Request.Context(), middleware.SessionOf(c).UserID, profilesvc.Patch{
			TimeZone: body.TimeZone, UnitSystem: body.UnitSystem, Locale: body.Locale, Theme: body.Theme,
			SetupCompleted: body.SetupCompleted != nil && *body.SetupCompleted,
		})
		if err != nil {
			apierr.Write(c, err)
			return
		}
		c.JSON(http.StatusOK, profileBody(p))
	}
}

func profileBody(p profilesvc.Profile) apitypes.Profile {
	var setupAt *string
	if p.SetupCompletedAtMs != nil {
		at := apitypes.Instant(*p.SetupCompletedAtMs)
		setupAt = &at
	}
	return apitypes.Profile{
		ID: p.ID, Username: p.Username, TimeZone: p.TimeZone, UnitSystem: p.UnitSystem,
		Locale: p.Locale, Theme: p.Theme, SetupCompletedAt: setupAt,
	}
}
