package middleware_test

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/spushjo/wtrain/internal/web"
	"github.com/spushjo/wtrain/internal/web/webtest"
)

// The CSP of 06-architecture.md, "Authentication and security", with the request's nonce in script-src.
const cspWithNonce = "default-src 'self'; script-src 'self' 'nonce-%s'; style-src 'self'; img-src 'self' data:; " +
	"font-src 'self'; connect-src 'self'; worker-src 'self'; manifest-src 'self'; frame-ancestors 'none'; " +
	"base-uri 'self'; form-action 'self'"

var cspNonce = regexp.MustCompile(`'nonce-([A-Za-z0-9+/=]+)'`)

const themeScript = `<script>document.documentElement.dataset.theme = "dark";</script>`

func withThemeScript(o *web.Options) {
	o.Dist = fstest.MapFS{"index.html": {Data: []byte(`<base href="/">` + themeScript + `<script type="module" src="./assets/app.js"></script>`)}}
}

func TestSecurityHeaders(t *testing.T) {
	t.Run("csp_has_nonce", func(t *testing.T) {
		s := webtest.New(t, withThemeScript)
		seen := map[string]bool{}
		for range 2 {
			rec := s.Do(webtest.Request(http.MethodGet, "today", ""))
			csp := rec.Header().Get("Content-Security-Policy")
			m := cspNonce.FindStringSubmatch(csp)
			if m == nil {
				t.Fatalf("index.html's CSP has no nonce, so the inline theme script would be blocked: %q", csp)
			}
			nonce := m[1]
			if want := strings.Replace(cspWithNonce, "%s", nonce, 1); csp != want {
				t.Errorf("index.html's CSP is\n%q\nwant 06's policy\n%q", csp, want)
			}
			if len(nonce) < 22 {
				t.Errorf("nonce %q carries fewer than 128 random bits, so it could be guessed", nonce)
			}
			body := rec.Body.String()
			if !strings.Contains(body, `<script nonce="`+nonce+`">document.documentElement`) {
				t.Errorf("the inline theme script does not carry the header's nonce %q, so the browser would block it:\n%s", nonce, body)
			}
			if !strings.Contains(body, `<script nonce="`+nonce+`" type="module" src="./assets/app.js">`) {
				t.Errorf("the module script lost its attributes or the nonce:\n%s", body)
			}
			if seen[nonce] {
				t.Errorf("two requests got the same nonce %q; it must be new on every request", nonce)
			}
			seen[nonce] = true
		}
	})

	t.Run("every_response_has_the_headers", func(t *testing.T) {
		s := webtest.New(t)
		for _, tc := range []struct {
			name string
			req  *http.Request
		}{
			{"json error", webtest.Request(http.MethodGet, "api/v1/auth/me", "")},
			{"health", webtest.Request(http.MethodGet, "healthz", "")},
			{"spa", webtest.Request(http.MethodGet, "today", "")},
			{"outside the base path", httptest.NewRequest(http.MethodGet, "/wp-login.php", nil)},
		} {
			rec := s.Do(tc.req)
			if csp := rec.Header().Get("Content-Security-Policy"); !cspNonce.MatchString(csp) || !strings.HasPrefix(csp, "default-src 'self'; script-src 'self' 'nonce-") {
				t.Errorf("%s: Content-Security-Policy is %q, want 06's policy with a nonce", tc.name, csp)
			}
			for header, want := range map[string]string{
				"X-Content-Type-Options": "nosniff",
				"Referrer-Policy":        "no-referrer",
				"X-Frame-Options":        "DENY",
				"Permissions-Policy":     "camera=(), microphone=(), geolocation=()",
			} {
				if got := rec.Header().Get(header); got != want {
					t.Errorf("%s: %s is %q, want %q", tc.name, header, got, want)
				}
			}
			if hsts := rec.Header().Get("Strict-Transport-Security"); hsts != "" {
				t.Errorf("%s over plain HTTP sent Strict-Transport-Security %q; a browser would then refuse plain HTTP to this host", tc.name, hsts)
			}
		}
	})

	t.Run("hsts_only_over_tls", func(t *testing.T) {
		s := webtest.New(t)
		req := webtest.Request(http.MethodGet, "healthz", "")
		req.TLS = &tls.ConnectionState{}
		if got := s.Do(req).Header().Get("Strict-Transport-Security"); got != "max-age=31536000" {
			t.Errorf("a response over TLS has Strict-Transport-Security %q, want max-age=31536000", got)
		}
	})
}
