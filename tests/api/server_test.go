package api_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/spushjo/wtrain/internal/database"
	"github.com/spushjo/wtrain/internal/web"
)

const testBase = "/k3d9x2qv/"

var testDist = fstest.MapFS{
	"index.html":               {Data: []byte(`<!doctype html><html><head><base href="/"><title>WTrain</title></head><body></body></html>`)},
	"assets/index-B4x9Qz1a.js": {Data: []byte(`console.log("wtrain")`)},
	"favicon.svg":              {Data: []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`)},
	"manifest.webmanifest":     {Data: []byte(`{"name":"WTrain"}`)},
}

// migratedDataDir is a data directory whose wtrain.db is at schema version 2, held open as a server holds it.
func migratedDataDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	db, err := database.Open(dir)
	if err != nil {
		t.Fatalf("open temp database: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	create := func(name string) func(*sql.Tx) error {
		return func(tx *sql.Tx) error { _, err := tx.Exec("CREATE TABLE " + name + " (id INTEGER)"); return err }
	}
	err = database.Migrate(context.Background(), db, []database.Migration{
		{Version: 1, Name: "one", Up: create("one")},
		{Version: 2, Name: "two", Up: create("two")},
	}, "1.2.3", filepath.Join(dir, "backups"))
	if err != nil {
		t.Fatalf("migrate temp database: %v", err)
	}
	return dir
}

func newTestHandler(t *testing.T, dataDir string) http.Handler {
	t.Helper()
	h, err := web.New(web.Options{
		BasePath:      testBase,
		Version:       "1.2.3",
		Dist:          testDist,
		SchemaVersion: func(ctx context.Context) (int, error) { return database.Probe(ctx, dataDir) },
	})
	if err != nil {
		t.Fatalf("build handler: %v", err)
	}
	return h
}

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func decodeJSON(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not JSON: %v\n%s", err, rec.Body.String())
	}
	return body
}

func TestHealthz(t *testing.T) {
	t.Run("returns_ok_with_version", func(t *testing.T) {
		h := newTestHandler(t, migratedDataDir(t))
		rec := get(t, h, testBase+"healthz")
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %shealthz = %d, want 200\n%s", testBase, rec.Code, rec.Body.String())
		}
		want := map[string]any{"status": "ok", "version": "1.2.3", "schema_version": float64(2), "database": "ok"}
		if got := decodeJSON(t, rec); !reflect.DeepEqual(got, want) {
			t.Errorf("health body = %v, want %v", got, want)
		}
	})

	t.Run("database_unreachable_is_503", func(t *testing.T) {
		dir := migratedDataDir(t)
		h := newTestHandler(t, dir)
		if rec := get(t, h, testBase+"healthz"); rec.Code != http.StatusOK {
			t.Fatalf("health before the file is damaged = %d, want 200", rec.Code)
		}
		// The open pool keeps the file and its WAL open, as a running server does.
		garbage := bytes.Repeat([]byte{0xAB}, 8192)
		for _, name := range []string{"wtrain.db", "wtrain.db-wal"} {
			if err := os.WriteFile(filepath.Join(dir, name), garbage, 0o600); err != nil {
				t.Fatalf("damage %s: %v", name, err)
			}
		}
		rec := get(t, h, testBase+"healthz")
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("health with an unreadable database file = %d, want 503\n%s", rec.Code, rec.Body.String())
		}
		if e, _ := decodeJSON(t, rec)["error"].(map[string]any); e["code"] != "unavailable" {
			t.Errorf("error envelope = %v, want code unavailable", e)
		}
	})
}
