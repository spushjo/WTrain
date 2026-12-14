package middleware

import (
	"slices"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/web/apierr"
)

// RequireScope admits a session to every route and a token only with the route's scope; scopes imply
// nothing else (R5-3). Session routes refuse tokens, so a leaked token cannot lock the owner out.
func RequireScope(scope string) gin.HandlerFunc {
	return func(c *gin.Context) {
		p := PrincipalOf(c)
		switch {
		case p.Session != nil:
		case scope == "session":
			apierr.Write(c, apierr.SessionRequired)
		case !slices.Contains(p.Scopes, scope):
			apierr.Write(c, apierr.Forbidden)
		}
	}
}
