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

// ChangePassword answers PUT /api/v1/auth/password; the owner's other sessions end.
func ChangePassword(auth *authsvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		session, body := middleware.SessionOf(c), Body[apitypes.ChangePasswordRequest](c)
		if err := auth.ChangePassword(c.Request.Context(), session.UserID, session.ID, body.CurrentPassword, body.NewPassword); err != nil {
			apierr.Write(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

// ListSessions answers GET /api/v1/auth/sessions, marking the session that asks.
func ListSessions(auth *authsvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		session := middleware.SessionOf(c)
		list, err := auth.ListSessions(c.Request.Context(), session.UserID)
		if err != nil {
			apierr.Write(c, err)
			return
		}
		items := make([]apitypes.AuthSession, 0, len(list))
		for _, s := range list {
			items = append(items, apitypes.AuthSession{
				ID: s.ID, CreatedAt: apitypes.Instant(s.CreatedAtMs), LastSeenAt: apitypes.Instant(s.LastSeenAtMs),
				ExpiresAt: apitypes.Instant(s.ExpiresAtMs), UserAgent: s.UserAgent, Current: s.ID == session.ID,
			})
		}
		c.JSON(http.StatusOK, apitypes.AuthSessionList{Items: items})
	}
}

// RevokeSession answers DELETE /api/v1/auth/sessions/{id}: that session's next request gets 401.
func RevokeSession(auth *authsvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := auth.RevokeSession(c.Request.Context(), middleware.SessionOf(c).UserID, c.Param("id")); err != nil {
			apierr.Write(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func meBody(me authsvc.Me) apitypes.Me {
	return apitypes.Me{
		User:               profileBody(me.User),
		CSRFToken:          me.CSRFToken,
		MustChangePassword: me.User.PasswordChangedAtMs == nil,
		SetupCompleted:     me.User.SetupCompletedAtMs != nil,
	}
}
