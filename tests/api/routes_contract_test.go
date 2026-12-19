package api_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/web"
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
func contractViolations(engine []gin.RouteInfo, registry []web.Route, rows []endpointRow, passing map[string]bool) []string {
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

// TestRouteRegistryContract fails when Gin, the registry and 04-api.md's tables drift apart (ADR-0015).
func TestRouteRegistryContract(t *testing.T) {
	o := web.Options{BasePath: "/", Dist: fstest.MapFS{"index.html": {Data: []byte(`<base href="/">`)}}}
	h, err := web.New(o)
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
	for _, v := range contractViolations(h.(*gin.Engine).Routes(), web.Routes(o), endpointRows(string(api)), passingFeatures(t, features)) {
		t.Error(v)
	}
}

// ginPath turns 04-api.md's {id} into Gin's :id.
func ginPath(path string) string {
	return strings.NewReplacer("{", ":", "}", "").Replace(path)
}
