package web

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"testing/fstest"
)

func spaHandler(t *testing.T) http.Handler {
	t.Helper()
	h, err := New(Options{
		BasePath:      testBase,
		Version:       "dev",
		Dist:          testDist,
		SchemaVersion: func(context.Context) (int, error) { return 0, nil },
	})
	if err != nil {
		t.Fatalf("build handler: %v", err)
	}
	return h
}

func TestSPA(t *testing.T) {
	t.Run("serves_index_with_base_href", func(t *testing.T) {
		h := spaHandler(t)
		for _, path := range []string{testBase, testBase + "anything/deep"} {
			rec := get(t, h, path)
			body := rec.Body.String()
			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s = %d, want 200 with index.html", path, rec.Code)
			}
			if !strings.Contains(body, `<base href="/k3d9x2qv/">`) || strings.Contains(body, `<base href="/">`) {
				t.Errorf("GET %s: base href not substituted with the base path:\n%s", path, body)
			}
			if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
				t.Errorf("GET %s: Content-Type %q, want text/html", path, ct)
			}
		}
	})

	t.Run("path_outside_base_is_404", func(t *testing.T) {
		h := spaHandler(t)
		for _, path := range []string{"/other/", "/healthz", "/k3d9x2qvx/", "/"} {
			rec := get(t, h, path)
			if rec.Code != http.StatusNotFound || rec.Body.Len() != 0 {
				t.Errorf("GET %s = %d with %d body bytes, want a bare 404", path, rec.Code, rec.Body.Len())
			}
		}
	})

	t.Run("unknown_api_path_is_not_found_envelope", func(t *testing.T) {
		rec := get(t, spaHandler(t), testBase+"api/v1/nope")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET under api/ = %d, want 404 rather than index.html", rec.Code)
		}
		e, _ := decodeJSON(t, rec)["error"].(map[string]any)
		if e["code"] != "not_found" || e["message_key"] != "api.error.not_found" {
			t.Errorf("error envelope = %v, want code not_found", e)
		}
	})

	t.Run("dist_without_index_is_refused", func(t *testing.T) {
		_, err := New(Options{BasePath: testBase, Dist: fstest.MapFS{}, SchemaVersion: func(context.Context) (int, error) { return 0, nil }})
		if err == nil || !strings.Contains(err.Error(), "index.html") {
			t.Errorf("New with an empty dist: err = %v, want one naming index.html", err)
		}
	})
}
