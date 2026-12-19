package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gin-gonic/gin"
)

// endpointRow is one row of an endpoint table in 04-api.md.
type endpointRow struct {
	Method, Path, Scope, Feature string
}

var httpMethods = map[string]bool{
	http.MethodGet: true, http.MethodPost: true, http.MethodPut: true,
	http.MethodPatch: true, http.MethodDelete: true, http.MethodHead: true,
}

// endpointRows reads every table row whose first cell is an HTTP method (04-api.md, "Keeping code…").
func endpointRows(markdown string) []endpointRow {
	var rows []endpointRow
	for line := range strings.Lines(markdown) {
		cells := strings.Split(strings.Trim(strings.TrimSpace(line), "|"), "|")
		if len(cells) < 7 || !httpMethods[strings.TrimSpace(cells[0])] {
			continue
		}
		rows = append(rows, endpointRow{
			Method:  strings.TrimSpace(cells[0]),
			Path:    strings.Trim(strings.TrimSpace(cells[1]), "`"),
			Scope:   strings.TrimSpace(cells[2]),
			Feature: strings.TrimSpace(cells[len(cells)-1]),
		})
	}
	return rows
}

func passingFeatures(t *testing.T, featureList []byte) map[string]bool {
	t.Helper()
	var list struct {
		Features []struct {
			ID     string `json:"id"`
			Passes bool   `json:"passes"`
		} `json:"features"`
	}
	if err := json.Unmarshal(featureList, &list); err != nil {
		t.Fatalf("feature_list.json does not hold a features list: %v", err)
	}
	passing := map[string]bool{}
	for _, f := range list.Features {
		passing[f.ID] = f.Passes
	}
	return passing
}

// contractViolations names, by method and path, every drift between Gin, the registry and 04-api.md (ADR-0015).
func contractViolations(engine []gin.RouteInfo, registry []Route, rows []endpointRow, passing map[string]bool) []string {
	var out []string
	served := map[string]bool{}
	for _, r := range engine {
		served[r.Method+" "+r.Path] = true
	}
	registered, registeredForGin := map[string]bool{}, map[string]bool{}
	for _, r := range registry {
		registered[r.Method+" "+r.Path] = true
		registeredForGin[r.Method+" "+ginPath(r.Path)] = true
	}
	documented := map[string]endpointRow{}
	for _, row := range rows {
		documented[row.Method+" "+row.Path] = row
	}
	for _, r := range engine {
		if key := r.Method + " " + r.Path; !registeredForGin[key] {
			out = append(out, key+" is served by Gin but missing from the registry")
		}
	}
	for _, r := range registry {
		key := r.Method + " " + r.Path
		if !served[r.Method+" "+ginPath(r.Path)] {
			out = append(out, key+" is in the registry but Gin does not serve it")
		}
		row, ok := documented[key]
		switch {
		case !ok:
			out = append(out, key+" is in the registry but has no row in 04-api.md")
		case row.Scope != string(r.Scope):
			out = append(out, fmt.Sprintf("%s has scope %q in the registry but %q in 04-api.md", key, r.Scope, row.Scope))
		}
	}
	for _, row := range rows {
		if key := row.Method + " " + row.Path; passing[row.Feature] && !registered[key] {
			out = append(out, key+" belongs to passing "+row.Feature+" but is missing from the registry")
		}
	}
	return out
}

func TestRouteRegistryContract(t *testing.T) {
	health := Route{Method: http.MethodGet, Path: "/healthz", Scope: ScopePublic}
	healthRow := endpointRow{http.MethodGet, "/healthz", "public", "F-001"}
	healthGin := gin.RouteInfo{Method: http.MethodGet, Path: "/healthz"}
	drift := []struct {
		name     string
		engine   []gin.RouteInfo
		registry []Route
		rows     []endpointRow
		passing  map[string]bool
		want     string
	}{
		{
			name:     "gin_route_missing_from_registry",
			engine:   []gin.RouteInfo{healthGin, {Method: http.MethodPost, Path: "/api/v1/stray"}},
			registry: []Route{health}, rows: []endpointRow{healthRow},
			want: "POST /api/v1/stray is served by Gin but missing from the registry",
		},
		{
			name:     "registry_route_missing_from_gin",
			engine:   nil,
			registry: []Route{health}, rows: []endpointRow{healthRow},
			want: "GET /healthz is in the registry but Gin does not serve it",
		},
		{
			name:     "registry_route_without_api_row",
			engine:   []gin.RouteInfo{healthGin},
			registry: []Route{health}, rows: nil,
			want: "GET /healthz is in the registry but has no row in 04-api.md",
		},
		{
			name:     "registry_scope_differs_from_row",
			engine:   []gin.RouteInfo{healthGin},
			registry: []Route{health}, rows: []endpointRow{{http.MethodGet, "/healthz", "read", "F-001"}},
			want: `GET /healthz has scope "public" in the registry but "read" in 04-api.md`,
		},
		{
			name:     "passing_feature_row_missing_from_registry",
			engine:   []gin.RouteInfo{healthGin},
			registry: []Route{health},
			rows:     []endpointRow{healthRow, {http.MethodGet, "/api/v1/profile", "read", "F-009"}},
			passing:  map[string]bool{"F-001": true, "F-009": true},
			want:     "GET /api/v1/profile belongs to passing F-009 but is missing from the registry",
		},
	}
	for _, tc := range drift {
		t.Run(tc.name, func(t *testing.T) {
			got := contractViolations(tc.engine, tc.registry, tc.rows, tc.passing)
			if len(got) != 1 || got[0] != tc.want {
				t.Errorf("drift was reported as %q, want exactly %q", got, tc.want)
			}
		})
	}

	t.Run("path_parameters_in_gin_form_match_the_api_form", func(t *testing.T) {
		route := Route{Method: http.MethodDelete, Path: "/api/v1/tokens/{id}", Scope: ScopeAdmin}
		got := contractViolations(
			[]gin.RouteInfo{{Method: http.MethodDelete, Path: "/api/v1/tokens/:id"}},
			[]Route{route}, []endpointRow{{http.MethodDelete, "/api/v1/tokens/{id}", "admin", "F-010"}}, nil)
		if len(got) != 0 {
			t.Errorf("Gin's :id and 04-api.md's {id} were reported as drift: %q", got)
		}
	})

	t.Run("live_registry_gin_and_api_tables_agree", func(t *testing.T) {
		o := Options{BasePath: "/", Dist: fstest.MapFS{"index.html": {Data: []byte(`<base href="/">`)}}}
		h, err := New(o)
		if err != nil {
			t.Fatalf("building the server: %v", err)
		}
		api, err := os.ReadFile("../../docs/spec/04-api.md")
		if err != nil {
			t.Fatal(err)
		}
		features, err := os.ReadFile("../../.github/claude/feature_list.json")
		if err != nil {
			t.Fatal(err)
		}
		for _, v := range contractViolations(h.(*gin.Engine).Routes(), Routes(o), endpointRows(string(api)), passingFeatures(t, features)) {
			t.Error(v)
		}
	})
}
