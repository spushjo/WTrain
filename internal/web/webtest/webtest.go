// Package webtest builds the real server over a temporary database for handler tests (07, "Layers").
package webtest

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"gorm.io/gorm"

	"github.com/spushjo/wtrain/internal/database/dbtest"
	"github.com/spushjo/wtrain/internal/service/authsvc"
	"github.com/spushjo/wtrain/internal/service/exercisesvc"
	"github.com/spushjo/wtrain/internal/service/profilesvc"
	"github.com/spushjo/wtrain/internal/service/tokensvc"
	"github.com/spushjo/wtrain/internal/service/workoutsvc"
	"github.com/spushjo/wtrain/internal/web"
	"github.com/spushjo/wtrain/internal/web/middleware"
)

// Base is the base path the test server serves under.
const Base = "/k3d9x2qv/"

// Clock is a settable time source shared by the services and the throttle.
type Clock struct {
	mu  sync.Mutex
	now time.Time
}

// Now is the clock's current time.
func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

// Advance moves the clock forward.
func (c *Clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// Server is the app under test with its owner's generated password.
type Server struct {
	Handler  http.Handler
	DB       *gorm.DB
	Clock    *Clock
	Password string
}

// New builds the server from the real registry; configure adjusts the options first.
func New(t *testing.T, configure ...func(*web.Options)) *Server {
	t.Helper()
	db := dbtest.InitDB(t)
	clock := &Clock{now: time.UnixMilli(1797150000000).UTC()}
	auth := authsvc.New(db, clock.Now)
	password, err := auth.CreateOwner(context.Background())
	if err != nil {
		t.Fatalf("create the owner: %v", err)
	}
	o := web.Options{
		BasePath:      Base,
		Version:       "test",
		Dist:          fstest.MapFS{"index.html": {Data: []byte(`<base href="/">`)}},
		SchemaVersion: func(context.Context) (int, error) { return 1, nil },
		Auth:          auth,
		Profiles:      profilesvc.New(db, clock.Now),
		Tokens:        tokensvc.New(db, clock.Now),
		Exercises:     exercisesvc.New(db, clock.Now),
		Workouts:      workoutsvc.New(db, clock.Now),
		Throttle:      middleware.NewLoginThrottle(clock.Now),
		CookieSecure:  "auto",
	}
	for _, f := range configure {
		f(&o)
	}
	h, err := web.New(o)
	if err != nil {
		t.Fatalf("build the server: %v", err)
	}
	return &Server{Handler: h, DB: db, Clock: clock, Password: password}
}

// Request is a request to path under the base path, with a JSON body when body is not empty.
func Request(method, path, body string) *http.Request {
	req := httptest.NewRequest(method, Base+path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	return req
}

// Do serves req.
func (s *Server) Do(req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	s.Handler.ServeHTTP(rec, req)
	return rec
}

// Login logs the owner in and returns the session cookie and the CSRF token from the Me body.
func (s *Server) Login(t *testing.T) (*http.Cookie, string) {
	t.Helper()
	rec := s.Do(Request(http.MethodPost, "api/v1/auth/login", `{"username":"owner","password":"`+s.Password+`"}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("login answered %d: %s", rec.Code, rec.Body)
	}
	var session *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == "wtrain_session" {
			session = c
		}
	}
	if session == nil {
		t.Fatalf("login set no wtrain_session cookie: %v", rec.Header().Values("Set-Cookie"))
	}
	return session, CSRFToken(t, rec)
}

// As sends req with the session cookie and, for a write, its CSRF token.
func (s *Server) As(cookie *http.Cookie, csrf string, req *http.Request) *httptest.ResponseRecorder {
	req.AddCookie(cookie)
	if req.Method != http.MethodGet {
		req.Header.Set("X-CSRF-Token", csrf)
	}
	return s.Do(req)
}

// FieldErrors is the envelope's fields as "field code" pairs.
func FieldErrors(t *testing.T, rec *httptest.ResponseRecorder) []string {
	t.Helper()
	var env struct {
		Error struct {
			Fields []struct{ Field, Code string } `json:"fields"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("the body is not an error envelope (err %v): %s", err, rec.Body)
	}
	fields := []string{}
	for _, f := range env.Error.Fields {
		fields = append(fields, f.Field+" "+f.Code)
	}
	return fields
}

// CSRFToken reads csrf_token from a Me body.
func CSRFToken(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var me struct {
		CSRFToken string `json:"csrf_token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &me); err != nil || me.CSRFToken == "" {
		t.Fatalf("the body has no csrf_token (err %v): %s", err, rec.Body)
	}
	return me.CSRFToken
}

// ErrorCode is the envelope's code, or the raw body when it is not an envelope.
func ErrorCode(rec *httptest.ResponseRecorder) string {
	var env struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil || env.Error.Code == "" {
		return "(no envelope: " + rec.Body.String() + ")"
	}
	return env.Error.Code
}

// Token creates an API token through the API with the session and returns its plaintext.
func (s *Server) Token(t *testing.T, cookie *http.Cookie, csrf, name string, scopes ...string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"name": name, "scopes": scopes, "expires_at": nil})
	rec := s.As(cookie, csrf, Request(http.MethodPost, "api/v1/tokens", string(body)))
	var created struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); rec.Code != http.StatusCreated || err != nil || created.Token == "" {
		t.Fatalf("creating token %s answered %d: %s", name, rec.Code, rec.Body)
	}
	return created.Token
}

// Bearer sends req with an API token and no cookie.
func (s *Server) Bearer(token string, req *http.Request) *httptest.ResponseRecorder {
	req.Header.Set("Authorization", "Bearer "+token)
	return s.Do(req)
}
