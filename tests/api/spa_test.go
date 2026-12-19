package api_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/spushjo/wtrain/internal/web"
)

func spaHandler(t *testing.T) http.Handler {
	t.Helper()
	h, err := web.New(web.Options{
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
		for _, path := range []string{testBase, testBase + "anything/deep", testBase + "index.html"} {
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

	t.Run("self_closing_base_tag_is_substituted", func(t *testing.T) {
		h, err := web.New(web.Options{
			BasePath:      testBase,
			Dist:          fstest.MapFS{"index.html": {Data: []byte(`<head><base href="/" /></head>`)}},
			SchemaVersion: func(context.Context) (int, error) { return 0, nil },
		})
		if err != nil {
			t.Fatalf("build handler: %v", err)
		}
		if body := get(t, h, testBase).Body.String(); body != `<head><base href="/k3d9x2qv/" /></head>` {
			t.Errorf("index.html as Prettier writes it = %q, want the base path in <base href>", body)
		}
	})

	t.Run("hashed_assets_are_immutable", func(t *testing.T) {
		h := spaHandler(t)
		rec := get(t, h, testBase+"assets/index-B4x9Qz1a.js")
		if rec.Code != http.StatusOK || rec.Body.String() != `console.log("wtrain")` {
			t.Fatalf("GET the hashed script = %d %q, want 200 with the file from dist", rec.Code, rec.Body.String())
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "public, max-age=31536000, immutable" {
			t.Errorf("hashed asset Cache-Control = %q, want it cached for a year as immutable", cc)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/javascript") {
			t.Errorf("hashed script Content-Type = %q, want text/javascript", ct)
		}
		for _, path := range []string{testBase, testBase + "index.html", testBase + "anything/deep"} {
			if cc := get(t, h, path).Header().Get("Cache-Control"); cc != "no-cache" {
				t.Errorf("GET %s: index.html Cache-Control = %q, want no-cache so a new release is picked up", path, cc)
			}
		}
	})

	t.Run("other_dist_files_are_no_cache", func(t *testing.T) {
		rec := get(t, spaHandler(t), testBase+"favicon.svg")
		if rec.Code != http.StatusOK || rec.Body.String() != `<svg xmlns="http://www.w3.org/2000/svg"/>` {
			t.Fatalf("GET favicon.svg = %d %q, want 200 with the file from dist, not index.html", rec.Code, rec.Body.String())
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "no-cache" {
			t.Errorf("unhashed file Cache-Control = %q, want no-cache", cc)
		}
	})

	t.Run("web_manifest_is_manifest_json", func(t *testing.T) {
		rec := get(t, spaHandler(t), testBase+"manifest.webmanifest")
		if rec.Code != http.StatusOK || rec.Body.String() != `{"name":"WTrain"}` {
			t.Fatalf("GET manifest.webmanifest = %d %q, want 200 with the file from dist", rec.Code, rec.Body.String())
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/manifest+json" {
			t.Errorf("web manifest Content-Type = %q, want application/manifest+json so browsers offer to install (R4-28)", ct)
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
		_, err := web.New(web.Options{BasePath: testBase, Dist: fstest.MapFS{}, SchemaVersion: func(context.Context) (int, error) { return 0, nil }})
		if err == nil || !strings.Contains(err.Error(), "index.html") {
			t.Errorf("New with an empty dist: err = %v, want one naming index.html", err)
		}
	})
}
