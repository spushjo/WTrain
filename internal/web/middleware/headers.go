package middleware

import (
	"crypto/rand"

	"github.com/gin-gonic/gin"
)

const nonceKey = "wtrain.csp_nonce"

// SecurityHeaders sets 06-architecture.md's hardening headers on every response, with a new CSP nonce that
// NonceOf hands to index.html's scripts.
func SecurityHeaders(c *gin.Context) {
	nonce := rand.Text()
	c.Set(nonceKey, nonce)
	h := c.Writer.Header()
	h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'nonce-"+nonce+"'; style-src 'self'; "+
		"img-src 'self' data:; font-src 'self'; connect-src 'self'; worker-src 'self'; manifest-src 'self'; "+
		"frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	if c.Request.TLS != nil {
		h.Set("Strict-Transport-Security", "max-age=31536000")
	}
}

// NonceOf is the CSP nonce SecurityHeaders put in this response's policy.
func NonceOf(c *gin.Context) string {
	return c.GetString(nonceKey)
}
