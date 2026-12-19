package middleware_test

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/spushjo/wtrain/internal/web"
	"github.com/spushjo/wtrain/internal/web/webtest"
)

// brokenDist serves index.html and panics on any other file, standing for a handler with a bug.
type brokenDist struct{}

func (brokenDist) Open(name string) (fs.File, error) {
	if name == "index.html" {
		return fstest.MapFS{name: {Data: []byte(`<base href="/">`)}}.Open(name)
	}
	panic("the dist file system broke reading " + name)
}

func TestRecover(t *testing.T) {
	t.Run("panic_is_500_with_request_id", func(t *testing.T) {
		s := webtest.New(t, func(o *web.Options) { o.Dist = brokenDist{} })
		log := webtest.CaptureLog(t)
		rec := s.Do(webtest.Request(http.MethodGet, "favicon.ico", ""))

		requestID := rec.Header().Get("X-Request-ID")
		var env struct {
			Error struct {
				Code      string `json:"code"`
				RequestID string `json:"request_id"`
			} `json:"error"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil || rec.Code != http.StatusInternalServerError ||
			env.Error.Code != "internal" {
			t.Fatalf("a panicking handler answered %d %s, want 500 with the internal envelope", rec.Code, rec.Body)
		}
		if requestID == "" || env.Error.RequestID != requestID {
			t.Errorf("the envelope's request_id is %q and X-Request-ID %q; both must name the request", env.Error.RequestID, requestID)
		}
		panics := log.Lines(t, "panic")
		if len(panics) != 1 {
			t.Fatalf("the panic wrote %d panic log lines, want 1:\n%s", len(panics), log)
		}
		if panics[0]["request_id"] != requestID {
			t.Errorf("the panic log line has request_id %v, want the response's %q", panics[0]["request_id"], requestID)
		}
		if stack, _ := panics[0]["stack"].(string); !strings.Contains(stack, "brokenDist.Open") {
			t.Errorf("the panic log line's stack does not reach the handler that panicked:\n%v", panics[0])
		}
		if !strings.Contains(panics[0]["panic"].(string), "broke reading favicon.ico") {
			t.Errorf("the panic log line does not say what panicked: %v", panics[0]["panic"])
		}
		if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("the 500 lost the security headers: %v", rec.Header())
		}
		access := log.Lines(t, "http")
		if len(access) != 1 || access[0]["status"] != float64(http.StatusInternalServerError) {
			t.Errorf("the panicking request's access log lines are %v, want one with status 500", access)
		}
	})
}
