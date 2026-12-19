package api_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/spushjo/wtrain/internal/service/authsvc"
	"github.com/spushjo/wtrain/tests/support/webtest"
)

func TestAuthMiddleware(t *testing.T) {
	t.Run("no_credentials_is_401_and_healthz_is_public", func(t *testing.T) {
		s := webtest.New(t)
		rec := s.Do(webtest.Request(http.MethodGet, "api/v1/openapi.json", ""))
		if rec.Code != http.StatusUnauthorized || webtest.ErrorCode(rec) != "unauthenticated" {
			t.Errorf("openapi.json without a session answered %d %s, want 401 unauthenticated", rec.Code, webtest.ErrorCode(rec))
		}
		if rec := s.Do(webtest.Request(http.MethodGet, "healthz", "")); rec.Code != http.StatusOK {
			t.Errorf("healthz without a session answered %d, want 200: it is public", rec.Code)
		}
		cookie, _ := s.Login(t)
		req := webtest.Request(http.MethodGet, "api/v1/openapi.json", "")
		req.AddCookie(cookie)
		if rec := s.Do(req); rec.Code != http.StatusOK {
			t.Errorf("openapi.json with a session answered %d %s, want 200", rec.Code, webtest.ErrorCode(rec))
		}
	})

	t.Run("a_bearer_token_is_used_instead_of_the_cookie", func(t *testing.T) {
		s := webtest.New(t)
		cookie, _ := s.Login(t)
		req := webtest.Request(http.MethodGet, "api/v1/auth/me", "")
		req.AddCookie(cookie)
		req.Header.Set("Authorization", "Bearer wtr_unknown")
		if rec := s.Do(req); rec.Code != http.StatusUnauthorized || webtest.ErrorCode(rec) != "unauthenticated" {
			t.Errorf("a valid cookie with an unknown bearer token answered %d %s, want 401: only the token counts", rec.Code, webtest.ErrorCode(rec))
		}
	})

	t.Run("an_expired_session_or_token_is_401", func(t *testing.T) {
		s := webtest.New(t)
		cookie, csrf := s.Login(t)
		body := `{"name":"ci","scopes":["read"],"expires_at":"` + s.Clock.Now().Add(time.Hour).UTC().Format("2006-01-02T15:04:05.000Z") + `"}`
		token := s.As(cookie, csrf, webtest.Request(http.MethodPost, "api/v1/tokens", body))
		if token.Code != http.StatusCreated {
			t.Fatalf("POST tokens expiring in an hour answered %d: %s", token.Code, token.Body)
		}
		plaintext := decode[struct{ Token string }](t, token.Body.Bytes()).Token
		s.Clock.Advance(authsvc.SessionTTL + time.Minute)
		req := webtest.Request(http.MethodGet, "api/v1/auth/me", "")
		req.AddCookie(cookie)
		if rec := s.Do(req); rec.Code != http.StatusUnauthorized {
			t.Errorf("a session unused for longer than its 30-day lifetime answered %d, want 401 (I-10)", rec.Code)
		}
		if rec := s.Bearer(plaintext, webtest.Request(http.MethodGet, "api/v1/exercises", "")); rec.Code != http.StatusUnauthorized {
			t.Errorf("a token past its expires_at answered %d, want 401 (I-10)", rec.Code)
		}
	})

	t.Run("use_after_a_minute_reissues_the_cookie", func(t *testing.T) {
		s := webtest.New(t)
		cookie, _ := s.Login(t)
		s.Clock.Advance(2 * time.Minute)
		req := webtest.Request(http.MethodGet, "api/v1/auth/me", "")
		req.AddCookie(cookie)
		rec := s.Do(req)
		var renewed *http.Cookie
		for _, c := range rec.Result().Cookies() {
			if c.Name == "wtrain_session" {
				renewed = c
			}
		}
		want := s.Clock.Now().Add(30 * 24 * time.Hour)
		if rec.Code != http.StatusOK || renewed == nil || renewed.Value != cookie.Value || !renewed.Expires.Equal(want.Truncate(time.Second)) {
			t.Errorf("use after two minutes answered %d with cookie %v, want the same session re-issued until %v (R4-13)", rec.Code, renewed, want)
		}
	})
}
