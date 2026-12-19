package middleware

import (
	"crypto/subtle"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/service/authsvc"
	"github.com/spushjo/wtrain/internal/web/apierr"
)

const (
	// SessionCookie is the browser session's cookie (04-api.md, "Authentication and scopes").
	SessionCookie = "wtrain_session"
	principalKey  = "wtrain.principal"
)

// Cookies sets and clears the session cookie under the base path.
type Cookies struct {
	Path string
	// Secure is WTRAIN_COOKIE_SECURE: auto, true or false.
	Secure  string
	trusted []*net.IPNet
}

// NewCookies parses the trusted proxy CIDRs, which config.Load has validated.
func NewCookies(path, secure string, trustedProxies []string) Cookies {
	c := Cookies{Path: path, Secure: secure}
	for _, cidr := range trustedProxies {
		if _, n, err := net.ParseCIDR(cidr); err == nil {
			c.trusted = append(c.trusted, n)
		}
	}
	return c
}

// Set issues the session cookie; a session is issued or renewed for SessionTTL, ending at expires.
func (k Cookies) Set(c *gin.Context, token string, expires time.Time) {
	k.write(c, token, expires, int(authsvc.SessionTTL.Seconds()))
}

// Clear tells the browser to drop the session cookie.
func (k Cookies) Clear(c *gin.Context) {
	k.write(c, "", time.Unix(0, 0), -1)
}

func (k Cookies) write(c *gin.Context, value string, expires time.Time, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: SessionCookie, Value: value, Path: k.Path, Expires: expires, MaxAge: maxAge,
		HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: k.secure(c.Request),
	})
}

// secure follows WTRAIN_COOKIE_SECURE=auto: TLS here, or https reported by a trusted proxy.
func (k Cookies) secure(r *http.Request) bool {
	switch k.Secure {
	case "true":
		return true
	case "false":
		return false
	}
	if r.TLS != nil {
		return true
	}
	if r.Header.Get("X-Forwarded-Proto") != "https" {
		return false
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(host)
	for _, n := range k.trusted {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

// Authenticate admits a request with a live API token or session cookie; a bearer token outranks the cookie
// (04-api.md, "Authentication and scopes"). A session's use slides its expiry.
func Authenticate(auth *authsvc.Service, cookies Cookies) gin.HandlerFunc {
	return func(c *gin.Context) {
		if header := c.GetHeader("Authorization"); header != "" {
			bearer, ok := strings.CutPrefix(header, "Bearer ")
			if !ok {
				apierr.Write(c, apierr.Unauthenticated)
				return
			}
			token, err := auth.AuthenticateToken(c.Request.Context(), bearer)
			if err != nil {
				apierr.Write(c, err)
				return
			}
			c.Set(principalKey, Principal{UserID: token.UserID, Scopes: token.Scopes, TokenPrefix: token.Prefix})
			return
		}
		cookie, err := c.Cookie(SessionCookie)
		if err != nil {
			apierr.Write(c, apierr.Unauthenticated)
			return
		}
		session, err := auth.Authenticate(c.Request.Context(), cookie)
		if err != nil {
			apierr.Write(c, err)
			return
		}
		if session.Renewed {
			cookies.Set(c, cookie, session.ExpiresAt)
		}
		c.Set(principalKey, Principal{UserID: session.UserID, Session: &session})
	}
}

// Principal is who a request acts for: a browser session, which has every scope, or an API token's scopes.
type Principal struct {
	UserID      string
	Session     *authsvc.Session
	Scopes      []string
	TokenPrefix string
}

// PrincipalOf is the principal Authenticate admitted.
func PrincipalOf(c *gin.Context) Principal {
	return c.MustGet(principalKey).(Principal)
}

// SessionOf is the browser session of a route that RequireScope("session") guards.
func SessionOf(c *gin.Context) authsvc.Session {
	return *PrincipalOf(c).Session
}

// CSRF refuses a session request that may change state unless X-CSRF-Token matches the session's token.
// A bearer token is not sent by the browser on its own, so it needs no CSRF header.
func CSRF(c *gin.Context) {
	session := PrincipalOf(c).Session
	if session == nil || c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead {
		return
	}
	want := session.CSRFToken
	if subtle.ConstantTimeCompare([]byte(c.GetHeader("X-CSRF-Token")), []byte(want)) != 1 {
		apierr.Write(c, apierr.CSRFFailed)
	}
}
