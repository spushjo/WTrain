package middleware_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/spushjo/wtrain/internal/web/webtest"
)

const mib = 1 << 20

// loginBody is a wrong-password login padded with spaces to exactly size bytes.
func loginBody(size int) string {
	body := `{"username":"owner","password":"not the password"}`
	return body + strings.Repeat(" ", size-len(body))
}

func TestBodyLimit(t *testing.T) {
	t.Run("json_over_1_mib_is_413", func(t *testing.T) {
		s := webtest.New(t)
		rec := s.Do(webtest.Request(http.MethodPost, "api/v1/auth/login", loginBody(mib+1)))
		if rec.Code != http.StatusRequestEntityTooLarge || webtest.ErrorCode(rec) != "payload_too_large" {
			t.Errorf("a login body of 1 MiB + 1 byte answered %d %s, want 413 payload_too_large", rec.Code, webtest.ErrorCode(rec))
		}
	})

	t.Run("exactly_1_mib_is_read", func(t *testing.T) {
		s := webtest.New(t)
		rec := s.Do(webtest.Request(http.MethodPost, "api/v1/auth/login", loginBody(mib)))
		if rec.Code != http.StatusUnauthorized || webtest.ErrorCode(rec) != "invalid_credentials" {
			t.Errorf("a login body of exactly 1 MiB answered %d %s, want 401 invalid_credentials: the limit is 1 MiB inclusive", rec.Code, webtest.ErrorCode(rec))
		}
	})

	t.Run("an_unannounced_length_over_1_mib_is_413", func(t *testing.T) {
		s := webtest.New(t)
		req := webtest.Request(http.MethodPost, "api/v1/auth/login", loginBody(mib+1))
		req.ContentLength = -1 // a chunked body announces no length
		rec := s.Do(req)
		if rec.Code != http.StatusRequestEntityTooLarge || webtest.ErrorCode(rec) != "payload_too_large" {
			t.Errorf("a chunked login body over 1 MiB answered %d %s, want 413 payload_too_large", rec.Code, webtest.ErrorCode(rec))
		}
	})

	t.Run("an_announced_length_over_1_mib_is_413_before_authentication", func(t *testing.T) {
		s := webtest.New(t)
		rec := s.Do(webtest.Request(http.MethodPost, "api/v1/auth/logout", loginBody(mib+1)))
		if rec.Code != http.StatusRequestEntityTooLarge || webtest.ErrorCode(rec) != "payload_too_large" {
			t.Errorf("an anonymous logout with a 1 MiB + 1 byte body answered %d %s, want 413 payload_too_large before any other check", rec.Code, webtest.ErrorCode(rec))
		}
	})
}
