package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/service/authsvc"
	"github.com/spushjo/wtrain/internal/web/apierr"
	"github.com/spushjo/wtrain/internal/web/apitypes"
	"github.com/spushjo/wtrain/internal/web/middleware"
)

// Login answers POST /api/v1/auth/login: Me and the session cookie.
func Login(auth *authsvc.Service, cookies middleware.Cookies) gin.HandlerFunc {
	return func(c *gin.Context) {
		body := Body[apitypes.LoginRequest](c)
		me, token, err := auth.Login(c.Request.Context(), body.Username, body.Password, c.Request.UserAgent())
		if err != nil {
			apierr.Write(c, err)
			return
		}
		cookies.Set(c, token, me.ExpiresAt)
		c.JSON(http.StatusOK, meBody(me))
	}
}

// LoginUsername is the username a login attempt names, which the throttle counts.
func LoginUsername(c *gin.Context) string { return Body[apitypes.LoginRequest](c).Username }

// Me answers GET /api/v1/auth/me.
func Me(auth *authsvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		me, err := auth.Me(c.Request.Context(), middleware.SessionOf(c))
		if err != nil {
			apierr.Write(c, err)
			return
		}
		c.JSON(http.StatusOK, meBody(me))
	}
}

// Logout answers POST /api/v1/auth/logout: the session ends and the cookie is cleared.
func Logout(auth *authsvc.Service, cookies middleware.Cookies) gin.HandlerFunc {
	return func(c *gin.Context) {
		session := middleware.SessionOf(c)
		if err := auth.Logout(c.Request.Context(), session.UserID, session.ID); err != nil {
			apierr.Write(c, err)
			return
		}
		cookies.Clear(c)
		c.Status(http.StatusNoContent)
	}
}

func meBody(me authsvc.Me) apitypes.Me {
	var setupAt *string
	if me.User.SetupCompletedAtMs != nil {
		at := apitypes.Instant(*me.User.SetupCompletedAtMs)
		setupAt = &at
	}
	return apitypes.Me{
		User: apitypes.Profile{
			ID: me.User.ID, Username: me.User.Username, TimeZone: me.User.TimeZone, UnitSystem: me.User.UnitSystem,
			Locale: me.User.Locale, Theme: me.User.Theme, SetupCompletedAt: setupAt,
		},
		CSRFToken:          me.CSRFToken,
		MustChangePassword: me.User.PasswordChangedAtMs == nil,
		SetupCompleted:     me.User.SetupCompletedAtMs != nil,
	}
}
