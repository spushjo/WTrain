package controller_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/spushjo/wtrain/internal/web"
	"github.com/spushjo/wtrain/internal/web/webtest"
)

type operation struct {
	Security []map[string][]string `json:"security"`
}

func getOpenAPI(t *testing.T) (*httptest.ResponseRecorder, map[string]map[string]operation) {
	t.Helper()
	s := webtest.New(t)
	cookie, _ := s.Login(t)
	req := webtest.Request(http.MethodGet, "api/v1/openapi.json", "")
	req.AddCookie(cookie)
	rec := s.Do(req)
	var doc struct {
		OpenAPI string                          `json:"openapi"`
		Paths   map[string]map[string]operation `json:"paths"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatalf("GET openapi.json answered %d with a body that is not JSON: %v\n%.300s", rec.Code, err, rec.Body)
	}
	if !strings.HasPrefix(doc.OpenAPI, "3.1.") {
		t.Errorf("the document declares openapi %q, want 3.1", doc.OpenAPI)
	}
	return rec, doc.Paths
}

func TestOpenAPI(t *testing.T) {
	t.Run("requires_read_scope", func(t *testing.T) {
		var scope web.Scope
		for _, r := range web.Routes(web.Options{}) {
			if r.Method == http.MethodGet && r.Path == "/api/v1/openapi.json" {
				scope = r.Scope
			}
		}
		if scope != web.ScopeRead {
			t.Errorf("the registry gives GET /api/v1/openapi.json scope %q, want %q", scope, web.ScopeRead)
		}
		_, paths := getOpenAPI(t)
		got, _ := json.Marshal(paths["/api/v1/openapi.json"]["get"].Security)
		if want := `[{"session":[]},{"bearer":["read"]}]`; string(got) != want {
			t.Errorf("the document says GET /api/v1/openapi.json needs %s, want a session or a token with read: %s", got, want)
		}
	})

	t.Run("serves_the_embedded_document_listing_every_registry_route", func(t *testing.T) {
		rec, paths := getOpenAPI(t)
		if rec.Code != http.StatusOK {
			t.Errorf("GET openapi.json answered %d, want 200", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
			t.Errorf("GET openapi.json has Content-Type %q, want JSON", ct)
		}
		for _, r := range web.Routes(web.Options{}) {
			if _, ok := paths[r.Path][strings.ToLower(r.Method)]; !ok {
				t.Errorf("the served document does not list %s %s", r.Method, r.Path)
			}
		}
	})
}
