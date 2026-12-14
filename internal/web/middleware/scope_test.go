package middleware_test

import (
	"net/http"
	"testing"

	"github.com/spushjo/wtrain/internal/web/webtest"
)

func TestRequireScope(t *testing.T) {
	t.Run("read_token_cannot_write", func(t *testing.T) {
		s := webtest.New(t)
		cookie, csrf := s.Login(t)
		token := s.Token(t, cookie, csrf, "export-script", "read")
		for _, tc := range []struct {
			method, path, body string
			status             int
			code               string
		}{
			{http.MethodGet, "api/v1/openapi.json", "", http.StatusOK, ""},
			{http.MethodGet, "api/v1/profile", "", http.StatusOK, ""},
			{http.MethodPost, "api/v1/tokens", `{"name":"more","scopes":["admin"],"expires_at":null}`, http.StatusForbidden, "forbidden"},
			{http.MethodGet, "api/v1/tokens", "", http.StatusForbidden, "forbidden"},
			{http.MethodPatch, "api/v1/profile", `{"unit_system":"imperial"}`, http.StatusForbidden, "forbidden"},
		} {
			rec := s.Bearer(token, webtest.Request(tc.method, tc.path, tc.body))
			if rec.Code != tc.status || (tc.code != "" && webtest.ErrorCode(rec) != tc.code) {
				t.Errorf("a read token on %s %s got %d %s, want %d %s", tc.method, tc.path, rec.Code, webtest.ErrorCode(rec), tc.status, tc.code)
			}
		}
	})

	t.Run("token_on_session_endpoint_is_403_session_required", func(t *testing.T) {
		s := webtest.New(t)
		cookie, csrf := s.Login(t)
		token := s.Token(t, cookie, csrf, "everything", "admin", "read", "write")
		for _, tc := range []struct{ method, path, body string }{
			{http.MethodPut, "api/v1/auth/password", `{"current_password":"` + s.Password + `","new_password":"a long sentence of my own"}`},
			{http.MethodGet, "api/v1/auth/sessions", ""},
			{http.MethodGet, "api/v1/auth/me", ""},
		} {
			rec := s.Bearer(token, webtest.Request(tc.method, tc.path, tc.body))
			if rec.Code != http.StatusForbidden || webtest.ErrorCode(rec) != "session_required" {
				t.Errorf("a token with every scope on %s %s got %d %s, want 403 session_required", tc.method, tc.path, rec.Code, webtest.ErrorCode(rec))
			}
		}
		if rec := s.Do(loginAgain(s.Password)); rec.Code != http.StatusOK {
			t.Errorf("the generated password stopped working (%d): the token changed it", rec.Code)
		}
	})

	t.Run("admin_does_not_imply_read", func(t *testing.T) {
		s := webtest.New(t)
		cookie, csrf := s.Login(t)
		token := s.Token(t, cookie, csrf, "admin-only", "admin")
		if rec := s.Bearer(token, webtest.Request(http.MethodGet, "api/v1/profile", "")); rec.Code != http.StatusForbidden || webtest.ErrorCode(rec) != "forbidden" {
			t.Errorf("an admin-only token reading the profile got %d %s, want 403 forbidden: scopes do not imply each other (R5-3)", rec.Code, webtest.ErrorCode(rec))
		}
	})

	t.Run("a_token_needs_no_csrf_header", func(t *testing.T) {
		s := webtest.New(t)
		cookie, csrf := s.Login(t)
		token := s.Token(t, cookie, csrf, "admin", "admin")
		rec := s.Bearer(token, webtest.Request(http.MethodPatch, "api/v1/profile", `{"unit_system":"imperial"}`))
		if rec.Code != http.StatusOK {
			t.Errorf("an admin token patching the profile without X-CSRF-Token got %d %s, want 200", rec.Code, webtest.ErrorCode(rec))
		}
	})
}

func loginAgain(password string) *http.Request {
	return webtest.Request(http.MethodPost, "api/v1/auth/login", `{"username":"owner","password":"`+password+`"}`)
}
