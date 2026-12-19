package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/spushjo/wtrain/internal/uuidv7"
	"github.com/spushjo/wtrain/internal/web/webtest"
)

func TestAccessLog(t *testing.T) {
	t.Run("never_logs_secrets", func(t *testing.T) {
		s := webtest.New(t)
		log := webtest.CaptureLog(t)
		cookie, csrf := s.Login(t)
		newPassword := "a brand new passphrase"
		rec := s.As(cookie, csrf, webtest.Request(http.MethodPut, "api/v1/auth/password",
			`{"current_password":"`+s.Password+`","new_password":"`+newPassword+`"}`))
		if rec.Code != http.StatusNoContent {
			t.Fatalf("changing the password answered %d: %s", rec.Code, rec.Body)
		}
		token := s.Token(t, cookie, csrf, "phone", "read")
		if rec := s.Bearer(token, webtest.Request(http.MethodGet, "api/v1/profile", "")); rec.Code != http.StatusOK {
			t.Fatalf("reading the profile with the token answered %d: %s", rec.Code, rec.Body)
		}

		if lines := log.Lines(t, "http"); len(lines) != 4 {
			t.Fatalf("4 requests wrote %d access log lines, want one each:\n%s", len(lines), log)
		}
		for name, secret := range map[string]string{
			"the first password":    s.Password,
			"the new password":      newPassword,
			"the session cookie":    cookie.Value,
			"the CSRF token":        csrf,
			"the API token":         token,
			"the API token's value": strings.TrimPrefix(token, "wtr_"),
		} {
			if strings.Contains(log.String(), secret) {
				t.Errorf("the log holds %s:\n%s", name, log)
			}
		}
	})

	t.Run("names_the_route_template_and_the_principal", func(t *testing.T) {
		s := webtest.New(t)
		cookie, csrf := s.Login(t)
		token := s.Token(t, cookie, csrf, "phone", "read")
		log := webtest.CaptureLog(t)
		id := uuidv7.New()
		for _, tc := range []struct {
			name, method, route, principal string
			status                         float64
			do                             func() *httptest.ResponseRecorder
		}{
			{"session", "GET", "/api/v1/workouts/{id}", "session", 404, func() *httptest.ResponseRecorder {
				return s.As(cookie, csrf, webtest.Request(http.MethodGet, "api/v1/workouts/"+id, ""))
			}},
			{"token", "GET", "/api/v1/exercises/{id}", "token:" + token[4:12], 404, func() *httptest.ResponseRecorder {
				return s.Bearer(token, webtest.Request(http.MethodGet, "api/v1/exercises/"+id, ""))
			}},
			{"anonymous", "DELETE", "/api/v1/sets/{id}", "anonymous", 401, func() *httptest.ResponseRecorder {
				return s.Do(webtest.Request(http.MethodDelete, "api/v1/sets/"+id, ""))
			}},
			{"no route", "GET", "", "anonymous", 200, func() *httptest.ResponseRecorder {
				return s.Do(webtest.Request(http.MethodGet, "workouts/"+id, ""))
			}},
		} {
			before := len(log.Lines(t, "http"))
			rec := tc.do()
			lines := log.Lines(t, "http")
			if len(lines) != before+1 {
				t.Fatalf("%s: one request wrote %d access log lines, want 1:\n%s", tc.name, len(lines)-before, log)
			}
			line := lines[len(lines)-1]
			requestID := rec.Header().Get("X-Request-ID")
			if requestID == "" {
				t.Errorf("%s: the response has no X-Request-ID to find its log line by", tc.name)
			}
			want := map[string]any{
				"method": tc.method, "route": tc.route, "status": tc.status,
				"request_id": requestID, "principal": tc.principal,
			}
			for key, v := range want {
				if line[key] != v {
					t.Errorf("%s: the access log line's %s is %v, want %v:\n%v", tc.name, key, line[key], v, line)
				}
			}
			if ms, ok := line["duration_ms"].(float64); !ok || ms < 0 {
				t.Errorf("%s: duration_ms is %v, want a number of milliseconds", tc.name, line["duration_ms"])
			}
			if line["bytes"] != float64(rec.Body.Len()) {
				t.Errorf("%s: bytes is %v, want the %d bytes of the body sent", tc.name, line["bytes"], rec.Body.Len())
			}
		}
		if strings.Contains(log.String(), id) {
			t.Errorf("the log holds the raw id %s; routes are logged as registry templates:\n%s", id, log)
		}
	})
}
