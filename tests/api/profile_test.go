package api_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"testing"

	"github.com/spushjo/wtrain/tests/support/webtest"
)

type profile struct {
	ID               string  `json:"id"`
	Username         string  `json:"username"`
	TimeZone         string  `json:"time_zone"`
	UnitSystem       string  `json:"unit_system"`
	Locale           string  `json:"locale"`
	Theme            string  `json:"theme"`
	Accent           string  `json:"accent"`
	SetupCompletedAt *string `json:"setup_completed_at"`
}

func getProfile(t *testing.T, s *webtest.Server, cookie *http.Cookie) profile {
	t.Helper()
	rec := s.As(cookie, "", webtest.Request(http.MethodGet, "api/v1/profile", ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET profile answered %d %s, want 200", rec.Code, webtest.ErrorCode(rec))
	}
	var p profile
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("GET profile body is not a Profile: %v\n%s", err, rec.Body)
	}
	return p
}

func patchProfile(body string) *http.Request {
	return webtest.Request(http.MethodPatch, "api/v1/profile", body)
}

func TestPatchProfile(t *testing.T) {
	t.Run("rejects_unknown_time_zone", func(t *testing.T) {
		s := webtest.New(t)
		cookie, csrf := s.Login(t)
		rec := s.As(cookie, csrf, patchProfile(`{"time_zone":"Mars/Olympus_Mons"}`))
		if rec.Code != http.StatusBadRequest || webtest.ErrorCode(rec) != "validation_failed" {
			t.Fatalf("an unknown time zone answered %d %s, want 400 validation_failed", rec.Code, webtest.ErrorCode(rec))
		}
		if got, want := webtest.FieldErrors(t, rec), []string{"time_zone invalid_format"}; !reflect.DeepEqual(got, want) {
			t.Errorf("an unknown time zone named fields %v, want %v", got, want)
		}
		if p := getProfile(t, s, cookie); p.TimeZone != "UTC" {
			t.Errorf("a refused patch stored time zone %q, want UTC kept", p.TimeZone)
		}
	})

	t.Run("rejects_values_outside_the_dictionary", func(t *testing.T) {
		for _, tc := range []struct{ name, body, want string }{
			{"empty_time_zone", `{"time_zone":""}`, "time_zone invalid_format"},
			{"machine_local_zone", `{"time_zone":"Local"}`, "time_zone invalid_format"},
			{"unit_system", `{"unit_system":"furlongs"}`, "unit_system invalid_format"},
			{"locale_without_translation", `{"locale":"tlh-001"}`, "locale invalid_format"},
			{"theme", `{"theme":"neon"}`, "theme invalid_format"},
			{"accent", `{"accent":"neon"}`, "accent invalid_format"},
			{"setup_completed_false", `{"setup_completed":false}`, "setup_completed invalid_format"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				s := webtest.New(t)
				cookie, csrf := s.Login(t)
				rec := s.As(cookie, csrf, patchProfile(tc.body))
				if got := webtest.FieldErrors(t, rec); rec.Code != http.StatusBadRequest || !reflect.DeepEqual(got, []string{tc.want}) {
					t.Errorf("%s answered %d with fields %v, want 400 naming [%s]", tc.body, rec.Code, got, tc.want)
				}
			})
		}
	})

	t.Run("finishing_setup_stores_zone_and_units", func(t *testing.T) {
		s := webtest.New(t)
		cookie, csrf := s.Login(t)
		rec := s.As(cookie, csrf, patchProfile(`{"time_zone":"Europe/Istanbul","unit_system":"metric","setup_completed":true}`))
		if rec.Code != http.StatusOK {
			t.Fatalf("finishing setup answered %d %s, want 200", rec.Code, rec.Body)
		}
		at := "2026-12-13T08:20:00.000Z" // webtest's clock, 1797150000000 ms
		want := profile{Username: "owner", TimeZone: "Europe/Istanbul", UnitSystem: "metric", Locale: "en-US", Theme: "system", Accent: "classic", SetupCompletedAt: &at}
		got := getProfile(t, s, cookie)
		got.ID = ""
		if !reflect.DeepEqual(got, want) {
			t.Errorf("GET profile after setup is %+v (setup at %v), want %+v (setup at %s)", got, deref(got.SetupCompletedAt), want, at)
		}
		me := s.As(cookie, "", webtest.Request(http.MethodGet, "api/v1/auth/me", ""))
		var m struct {
			SetupCompleted bool `json:"setup_completed"`
		}
		if err := json.Unmarshal(me.Body.Bytes(), &m); err != nil || !m.SetupCompleted {
			t.Errorf("GET me after setup answered %s, want setup_completed true", me.Body)
		}
	})

	t.Run("settings_switch_to_imperial", func(t *testing.T) {
		s := webtest.New(t)
		cookie, csrf := s.Login(t)
		rec := s.As(cookie, csrf, patchProfile(`{"unit_system":"imperial"}`))
		if rec.Code != http.StatusOK {
			t.Fatalf("switching to imperial answered %d %s, want 200", rec.Code, rec.Body)
		}
		if p := getProfile(t, s, cookie); p.UnitSystem != "imperial" || p.TimeZone != "UTC" {
			t.Errorf("GET profile after the switch has units %q and zone %q, want imperial and UTC unchanged", p.UnitSystem, p.TimeZone)
		}
	})

	t.Run("the_accent_defaults_to_classic_and_is_stored", func(t *testing.T) {
		s := webtest.New(t)
		cookie, csrf := s.Login(t)
		if p := getProfile(t, s, cookie); p.Accent != "classic" {
			t.Fatalf("a new owner's accent is %q, want classic", p.Accent)
		}
		for _, accent := range []string{"ember", "contrast", "classic"} {
			rec := s.As(cookie, csrf, patchProfile(`{"accent":"`+accent+`"}`))
			if rec.Code != http.StatusOK {
				t.Fatalf("setting accent %s answered %d %s, want 200", accent, rec.Code, rec.Body)
			}
			if p := getProfile(t, s, cookie); p.Accent != accent || p.Theme != "system" {
				t.Errorf("GET profile after accent %s has accent %q and theme %q, want it stored and the theme unchanged", accent, p.Accent, p.Theme)
			}
		}
	})

	t.Run("needs_the_csrf_token", func(t *testing.T) {
		s := webtest.New(t)
		cookie, _ := s.Login(t)
		rec := s.As(cookie, "not-the-token", patchProfile(`{"unit_system":"imperial"}`))
		if rec.Code != http.StatusForbidden || webtest.ErrorCode(rec) != "csrf_failed" {
			t.Errorf("a patch with a wrong CSRF token answered %d %s, want 403 csrf_failed", rec.Code, webtest.ErrorCode(rec))
		}
	})
}

func TestGetProfile(t *testing.T) {
	t.Run("needs_a_session", func(t *testing.T) {
		s := webtest.New(t)
		rec := s.Do(webtest.Request(http.MethodGet, "api/v1/profile", ""))
		if rec.Code != http.StatusUnauthorized || webtest.ErrorCode(rec) != "unauthenticated" {
			t.Errorf("GET profile without a session answered %d %s, want 401 unauthenticated", rec.Code, webtest.ErrorCode(rec))
		}
	})
}

func deref(s *string) string {
	if s == nil {
		return "<nil>"
	}
	return *s
}
