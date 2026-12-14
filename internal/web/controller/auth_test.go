package controller_test

import (
	"crypto/tls"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/spushjo/wtrain/internal/web"
	"github.com/spushjo/wtrain/internal/web/webtest"
)

func loginRequest(password string) *http.Request {
	return webtest.Request(http.MethodPost, "api/v1/auth/login", `{"username":"owner","password":"`+password+`"}`)
}

func TestLogin(t *testing.T) {
	t.Run("cookie_flags", func(t *testing.T) {
		for _, tc := range []struct {
			name, cookieSecure, remote, forwardedProto string
			tls, wantSecure                            bool
		}{
			{name: "plain_http", cookieSecure: "auto"},
			{name: "served_over_tls", cookieSecure: "auto", tls: true, wantSecure: true},
			{name: "forced_on", cookieSecure: "true", wantSecure: true},
			{name: "forced_off_over_tls", cookieSecure: "false", tls: true},
			{name: "https_from_trusted_proxy", cookieSecure: "auto", remote: "192.0.2.10", forwardedProto: "https", wantSecure: true},
			{name: "https_claimed_by_untrusted_peer", cookieSecure: "auto", remote: "203.0.113.9", forwardedProto: "https"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				s := webtest.New(t, func(o *web.Options) {
					o.CookieSecure = tc.cookieSecure
					o.TrustedProxies = []string{"192.0.2.0/24"}
				})
				req := loginRequest(s.Password)
				if tc.tls {
					req.TLS = &tls.ConnectionState{}
				}
				if tc.remote != "" {
					req.RemoteAddr = tc.remote + ":40000"
				}
				req.Header.Set("X-Forwarded-Proto", tc.forwardedProto)
				rec := s.Do(req)
				if rec.Code != http.StatusOK {
					t.Fatalf("login answered %d %s, want 200", rec.Code, webtest.ErrorCode(rec))
				}
				header := rec.Header().Get("Set-Cookie")
				expires := s.Clock.Now().Add(30 * 24 * time.Hour).Format(http.TimeFormat)
				for _, attr := range []string{"wtrain_session=", "Path=" + webtest.Base, "Expires=" + expires, "Max-Age=2592000", "HttpOnly", "SameSite=Strict"} {
					if !strings.Contains(header, attr) {
						t.Errorf("Set-Cookie %q lacks %q", header, attr)
					}
				}
				if got := strings.Contains(header, "; Secure"); got != tc.wantSecure {
					t.Errorf("Set-Cookie %q has Secure %v, want %v", header, got, tc.wantSecure)
				}
			})
		}
	})

	t.Run("answers_me_for_the_new_session", func(t *testing.T) {
		s := webtest.New(t)
		rec := s.Do(loginRequest(s.Password))
		var me struct {
			User struct {
				ID, Username, TimeZone string
				SetupCompletedAt       *string `json:"setup_completed_at"`
			}
			CSRFToken          string `json:"csrf_token"`
			MustChangePassword bool   `json:"must_change_password"`
			SetupCompleted     bool   `json:"setup_completed"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &me); err != nil {
			t.Fatalf("login body is not Me: %v\n%s", err, rec.Body)
		}
		var csrf string
		s.DB.Table("auth_session").Select("csrf_token").Scan(&csrf)
		if me.User.Username != "owner" || me.User.ID == "" || me.User.SetupCompletedAt != nil ||
			!me.MustChangePassword || me.SetupCompleted || me.CSRFToken != csrf {
			t.Errorf("login answered %+v, want the owner who must change the password, setup not done, and the session's CSRF token", me)
		}
	})

	t.Run("wrong_password_is_401_invalid_credentials", func(t *testing.T) {
		s := webtest.New(t)
		rec := s.Do(loginRequest(s.Password + "x"))
		if rec.Code != http.StatusUnauthorized || webtest.ErrorCode(rec) != "invalid_credentials" || rec.Header().Get("Set-Cookie") != "" {
			t.Errorf("a wrong password answered %d %s with Set-Cookie %q, want 401 invalid_credentials and no cookie",
				rec.Code, webtest.ErrorCode(rec), rec.Header().Get("Set-Cookie"))
		}
	})
}

func TestMe(t *testing.T) {
	t.Run("returns_the_owner_and_the_sessions_csrf_token", func(t *testing.T) {
		s := webtest.New(t)
		cookie, csrf := s.Login(t)
		req := webtest.Request(http.MethodGet, "api/v1/auth/me", "")
		req.AddCookie(cookie)
		rec := s.Do(req)
		if rec.Code != http.StatusOK || webtest.CSRFToken(t, rec) != csrf || !strings.Contains(rec.Body.String(), `"username":"owner"`) {
			t.Errorf("GET me answered %d %s, want 200 with the owner and the login's csrf_token", rec.Code, rec.Body)
		}
	})
}

func TestLogout(t *testing.T) {
	t.Run("clears_the_cookie_and_deletes_the_session", func(t *testing.T) {
		s := webtest.New(t)
		cookie, csrf := s.Login(t)
		req := webtest.Request(http.MethodPost, "api/v1/auth/logout", "")
		req.AddCookie(cookie)
		req.Header.Set("X-CSRF-Token", csrf)
		rec := s.Do(req)
		cleared := rec.Header().Get("Set-Cookie")
		if rec.Code != http.StatusNoContent || !strings.HasPrefix(cleared, "wtrain_session=;") ||
			!strings.Contains(cleared, "Max-Age=0") || !strings.Contains(cleared, "Path="+webtest.Base) {
			t.Errorf("logout answered %d with Set-Cookie %q, want 204 and the cookie cleared at the base path", rec.Code, cleared)
		}
		var sessions int64
		s.DB.Table("auth_session").Count(&sessions)
		if sessions != 0 {
			t.Errorf("%d session rows remain after logout, want 0", sessions)
		}
		req = webtest.Request(http.MethodGet, "api/v1/auth/me", "")
		req.AddCookie(cookie)
		if rec := s.Do(req); rec.Code != http.StatusUnauthorized {
			t.Errorf("the logged-out cookie got %d from GET me, want 401", rec.Code)
		}
	})
}

func changePassword(current, next string) *http.Request {
	return webtest.Request(http.MethodPut, "api/v1/auth/password", `{"current_password":"`+current+`","new_password":"`+next+`"}`)
}

func TestChangePassword(t *testing.T) {
	t.Run("ends_other_sessions_and_clears_must_change_password", func(t *testing.T) {
		s := webtest.New(t)
		cookie, csrf := s.Login(t)
		other, _ := s.Login(t)
		rec := s.As(cookie, csrf, changePassword(s.Password, "twelve chars"))
		if rec.Code != http.StatusNoContent {
			t.Fatalf("a 12-character new password answered %d %s, want 204", rec.Code, rec.Body)
		}
		me := s.As(cookie, "", webtest.Request(http.MethodGet, "api/v1/auth/me", ""))
		if me.Code != http.StatusOK || !strings.Contains(me.Body.String(), `"must_change_password":false`) {
			t.Errorf("GET me after the change answered %d %s, want 200 with must_change_password false", me.Code, me.Body)
		}
		if rec := s.As(other, "", webtest.Request(http.MethodGet, "api/v1/auth/me", "")); rec.Code != http.StatusUnauthorized {
			t.Errorf("the other session got %d after the password change, want 401", rec.Code)
		}
	})

	t.Run("rejects_a_new_password_the_owner_may_not_choose", func(t *testing.T) {
		for _, tc := range []struct{ name, next, want string }{
			{"eleven_characters", "eleven char", "new_password too_short"},
			{"129_characters", strings.Repeat("x", 129), "new_password too_long"},
			{"twelve_characters_counted_as_letters_not_bytes", strings.Repeat("é", 11), "new_password too_short"},
			{"equal_to_the_current_one", "", "new_password same_as_current"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				s := webtest.New(t)
				cookie, csrf := s.Login(t)
				next := tc.next
				if next == "" {
					next = s.Password
				}
				rec := s.As(cookie, csrf, changePassword(s.Password, next))
				if got := webtest.FieldErrors(t, rec); rec.Code != http.StatusBadRequest || webtest.ErrorCode(rec) != "validation_failed" ||
					!reflect.DeepEqual(got, []string{tc.want}) {
					t.Errorf("new password %q answered %d %s with fields %v, want 400 validation_failed naming [%s]",
						next, rec.Code, webtest.ErrorCode(rec), got, tc.want)
				}
				if rec := s.Do(loginRequest(s.Password)); rec.Code != http.StatusOK {
					t.Errorf("the generated password stopped working after a refused change: %d", rec.Code)
				}
			})
		}
	})

	t.Run("wrong_current_password_is_401_and_keeps_the_session", func(t *testing.T) {
		s := webtest.New(t)
		cookie, csrf := s.Login(t)
		rec := s.As(cookie, csrf, changePassword("not the password", "twelve chars"))
		if rec.Code != http.StatusUnauthorized || webtest.ErrorCode(rec) != "invalid_credentials" || rec.Header().Get("Set-Cookie") != "" {
			t.Errorf("a wrong current password answered %d %s with Set-Cookie %q, want 401 invalid_credentials and the cookie left alone",
				rec.Code, webtest.ErrorCode(rec), rec.Header().Get("Set-Cookie"))
		}
		if rec := s.As(cookie, "", webtest.Request(http.MethodGet, "api/v1/auth/me", "")); rec.Code != http.StatusOK {
			t.Errorf("a wrong current password ended the session: GET me answered %d", rec.Code)
		}
	})
}

func TestSessions(t *testing.T) {
	t.Run("revoke_other_session", func(t *testing.T) {
		s := webtest.New(t)
		login := func(userAgent string) *http.Cookie {
			req := loginRequest(s.Password)
			req.Header.Set("User-Agent", userAgent)
			rec := s.Do(req)
			for _, c := range rec.Result().Cookies() {
				if c.Name == "wtrain_session" {
					return c
				}
			}
			t.Fatalf("login as %s set no cookie: %d %s", userAgent, rec.Code, rec.Body)
			return nil
		}
		phone := login("Mozilla/5.0 (iPhone)")
		s.Clock.Advance(time.Hour)
		laptopReq := loginRequest(s.Password)
		laptopReq.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux)")
		laptopRec := s.Do(laptopReq)
		laptop := laptopRec.Result().Cookies()[0]
		csrf := webtest.CSRFToken(t, laptopRec)

		req := webtest.Request(http.MethodGet, "api/v1/auth/sessions", "")
		req.AddCookie(laptop)
		rec := s.Do(req)
		var list struct {
			Items []struct {
				ID         string `json:"id"`
				UserAgent  string `json:"user_agent"`
				Current    bool   `json:"current"`
				LastSeenAt string `json:"last_seen_at"`
			}
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &list); rec.Code != http.StatusOK || err != nil || len(list.Items) != 2 {
			t.Fatalf("GET sessions answered %d (err %v): %s, want both sessions", rec.Code, err, rec.Body)
		}
		got := list.Items
		if got[0].UserAgent != "Mozilla/5.0 (X11; Linux)" || !got[0].Current || got[0].LastSeenAt != "2026-12-13T09:20:00.000Z" ||
			got[1].UserAgent != "Mozilla/5.0 (iPhone)" || got[1].Current {
			t.Fatalf("sessions are %+v, want the laptop marked current, then the phone", got)
		}

		if rec := s.As(laptop, csrf, webtest.Request(http.MethodDelete, "api/v1/auth/sessions/"+got[1].ID, "")); rec.Code != http.StatusNoContent {
			t.Fatalf("DELETE the phone's session answered %d %s, want 204", rec.Code, webtest.ErrorCode(rec))
		}
		for name, cookie := range map[string]*http.Cookie{"revoked phone": phone, "laptop": laptop} {
			req := webtest.Request(http.MethodGet, "api/v1/auth/me", "")
			req.AddCookie(cookie)
			want := map[string]int{"revoked phone": http.StatusUnauthorized, "laptop": http.StatusOK}[name]
			if rec := s.Do(req); rec.Code != want {
				t.Errorf("the %s session got %d from GET me, want %d", name, rec.Code, want)
			}
		}
	})

	t.Run("unknown_session_is_404", func(t *testing.T) {
		s := webtest.New(t)
		cookie, csrf := s.Login(t)
		rec := s.As(cookie, csrf, webtest.Request(http.MethodDelete, "api/v1/auth/sessions/019a0f3d-0000-7000-8000-00000000ffff", ""))
		if rec.Code != http.StatusNotFound || webtest.ErrorCode(rec) != "not_found" {
			t.Errorf("DELETE of an unknown session answered %d %s, want 404 not_found", rec.Code, webtest.ErrorCode(rec))
		}
	})
}
