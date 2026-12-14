package controller_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/spushjo/wtrain/internal/web/webtest"
)

type apiToken struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	TokenPrefix string   `json:"token_prefix"`
	Scopes      []string `json:"scopes"`
	ExpiresAt   *string  `json:"expires_at"`
	LastUsedAt  *string  `json:"last_used_at"`
	CreatedAt   string   `json:"created_at"`
	RevokedAt   *string  `json:"revoked_at"`
}

func createToken(body string) *http.Request {
	return webtest.Request(http.MethodPost, "api/v1/tokens", body)
}

func listTokens(t *testing.T, s *webtest.Server, cookie *http.Cookie) []apiToken {
	t.Helper()
	req := webtest.Request(http.MethodGet, "api/v1/tokens", "")
	req.AddCookie(cookie)
	rec := s.Do(req)
	var list struct{ Items []apiToken }
	if err := json.Unmarshal(rec.Body.Bytes(), &list); rec.Code != http.StatusOK || err != nil {
		t.Fatalf("GET tokens answered %d (err %v): %s", rec.Code, err, rec.Body)
	}
	return list.Items
}

func TestCreateToken(t *testing.T) {
	t.Run("answers_201_with_the_token_shown_once", func(t *testing.T) {
		s := webtest.New(t)
		cookie, csrf := s.Login(t)
		rec := s.As(cookie, csrf, createToken(`{"name":"export-script","scopes":["read"],"expires_at":null}`))
		var created struct {
			APIToken apiToken `json:"api_token"`
			Token    string   `json:"token"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &created); rec.Code != http.StatusCreated || err != nil {
			t.Fatalf("POST tokens answered %d (err %v): %s, want 201 CreatedToken", rec.Code, err, rec.Body)
		}
		want := apiToken{
			ID: created.APIToken.ID, Name: "export-script", TokenPrefix: created.Token[4:12], Scopes: []string{"read"},
			CreatedAt: "2026-12-13T08:20:00.000Z",
		}
		if !strings.HasPrefix(created.Token, "wtr_") || len(created.Token) != 47 || !reflect.DeepEqual(created.APIToken, want) {
			t.Errorf("created %+v with token %q, want %+v and a wtr_ token of 47 characters", created.APIToken, created.Token, want)
		}
		if listed, _ := json.Marshal(listTokens(t, s, cookie)); strings.Contains(string(listed), created.Token[4:]) {
			t.Errorf("GET tokens shows the token's secret part: %s", listed)
		}
	})

	t.Run("rejects_what_the_dictionary_does_not_allow", func(t *testing.T) {
		for _, tc := range []struct {
			name, body string
			want       []string
		}{
			{"empty_name", `{"name":"","scopes":["read"],"expires_at":null}`, []string{"name required"}},
			{"name_over_64_characters", `{"name":"` + strings.Repeat("n", 65) + `","scopes":["read"],"expires_at":null}`, []string{"name too_long"}},
			{"no_scope", `{"name":"ci","scopes":[],"expires_at":null}`, []string{"scopes required"}},
			{"unknown_scope", `{"name":"ci","scopes":["read","root"],"expires_at":null}`, []string{"scopes invalid_format"}},
			{"unreadable_expiry", `{"name":"ci","scopes":["read"],"expires_at":"next week"}`, []string{"expires_at invalid_format"}},
			{"past_expiry", `{"name":"ci","scopes":["read"],"expires_at":"2026-12-13T08:19:59.000Z"}`, []string{"expires_at too_early"}},
			{"several_in_name_order", `{"name":"","scopes":[],"expires_at":"soon"}`, []string{"expires_at invalid_format", "name required", "scopes required"}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				s := webtest.New(t)
				cookie, csrf := s.Login(t)
				rec := s.As(cookie, csrf, createToken(tc.body))
				if got := webtest.FieldErrors(t, rec); rec.Code != http.StatusBadRequest || !reflect.DeepEqual(got, tc.want) {
					t.Errorf("POST tokens with %s answered %d %v, want 400 %v", tc.body, rec.Code, got, tc.want)
				}
			})
		}
	})

	t.Run("a_taken_name_is_409_on_name", func(t *testing.T) {
		s := webtest.New(t)
		cookie, csrf := s.Login(t)
		s.Token(t, cookie, csrf, "ci", "read")
		rec := s.As(cookie, csrf, createToken(`{"name":"ci","scopes":["write"],"expires_at":null}`))
		if got := webtest.FieldErrors(t, rec); rec.Code != http.StatusConflict || webtest.ErrorCode(rec) != "conflict" || !reflect.DeepEqual(got, []string{"name not_unique"}) {
			t.Errorf("a second token named ci answered %d %s %v, want 409 conflict [name not_unique]", rec.Code, webtest.ErrorCode(rec), got)
		}
	})
}

func TestTokens(t *testing.T) {
	t.Run("list_shows_last_use_and_a_revoked_token_gets_401", func(t *testing.T) {
		s := webtest.New(t)
		cookie, csrf := s.Login(t)
		token := s.Token(t, cookie, csrf, "export-script", "read")
		s.Clock.Advance(time.Hour)
		if rec := s.Bearer(token, webtest.Request(http.MethodGet, "api/v1/openapi.json", "")); rec.Code != http.StatusOK {
			t.Fatalf("the new token got %d from openapi.json, want 200", rec.Code)
		}
		listed := listTokens(t, s, cookie)
		if len(listed) != 1 || listed[0].LastUsedAt == nil || *listed[0].LastUsedAt != "2026-12-13T09:20:00.000Z" ||
			listed[0].TokenPrefix != token[4:12] || !reflect.DeepEqual(listed[0].Scopes, []string{"read"}) || listed[0].RevokedAt != nil {
			t.Fatalf("listed %+v, want one live read token with prefix %s last used at 09:20", listed, token[4:12])
		}

		revoke := func() int {
			return s.As(cookie, csrf, webtest.Request(http.MethodDelete, "api/v1/tokens/"+listed[0].ID, "")).Code
		}
		if code := revoke(); code != http.StatusNoContent {
			t.Fatalf("DELETE tokens/{id} answered %d, want 204", code)
		}
		rec := s.Bearer(token, webtest.Request(http.MethodGet, "api/v1/openapi.json", ""))
		if rec.Code != http.StatusUnauthorized || webtest.ErrorCode(rec) != "unauthenticated" {
			t.Errorf("the revoked token got %d %s, want 401 unauthenticated", rec.Code, webtest.ErrorCode(rec))
		}
		if code := revoke(); code != http.StatusNoContent {
			t.Errorf("a second DELETE answered %d, want 204 (R5-2)", code)
		}
		if after := listTokens(t, s, cookie); len(after) != 1 || after[0].RevokedAt == nil || *after[0].RevokedAt != "2026-12-13T09:20:00.000Z" {
			t.Errorf("after revoking, listed %+v, want the token kept with revoked_at 09:20", after)
		}
	})

	t.Run("unknown_token_is_404", func(t *testing.T) {
		s := webtest.New(t)
		cookie, csrf := s.Login(t)
		rec := s.As(cookie, csrf, webtest.Request(http.MethodDelete, "api/v1/tokens/019a0f3e-0000-7000-8000-00000000ffff", ""))
		if rec.Code != http.StatusNotFound || webtest.ErrorCode(rec) != "not_found" {
			t.Errorf("DELETE of an unknown token answered %d %s, want 404 not_found", rec.Code, webtest.ErrorCode(rec))
		}
	})
}
