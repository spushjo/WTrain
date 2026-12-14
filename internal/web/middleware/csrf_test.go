package middleware_test

import (
	"net/http"
	"testing"

	"github.com/spushjo/wtrain/internal/web/webtest"
)

func TestCSRF(t *testing.T) {
	for _, tc := range []struct{ name, header string }{
		{"post_without_header_is_403", ""},
		{"post_with_a_wrong_token_is_403", "kq3aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := webtest.New(t)
			cookie, csrf := s.Login(t)
			req := webtest.Request(http.MethodPost, "api/v1/auth/logout", "")
			req.AddCookie(cookie)
			if tc.header != "" {
				req.Header.Set("X-CSRF-Token", tc.header)
			}
			if rec := s.Do(req); rec.Code != http.StatusForbidden || webtest.ErrorCode(rec) != "csrf_failed" {
				t.Errorf("logout with X-CSRF-Token %q answered %d %s, want 403 csrf_failed", tc.header, rec.Code, webtest.ErrorCode(rec))
			}
			req = webtest.Request(http.MethodPost, "api/v1/auth/logout", "")
			req.AddCookie(cookie)
			req.Header.Set("X-CSRF-Token", csrf)
			if rec := s.Do(req); rec.Code != http.StatusNoContent {
				t.Errorf("logout with the session's token answered %d %s, want 204: the refused request must not have ended the session", rec.Code, webtest.ErrorCode(rec))
			}
		})
	}
}
