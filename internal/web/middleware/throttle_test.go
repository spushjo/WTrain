package middleware_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/web/middleware"
	"github.com/spushjo/wtrain/internal/web/webtest"
)

// throttled serves a login stand-in that accepts only the password "right" behind the throttle.
func throttled(t *testing.T) (*gin.Engine, *webtest.Clock) {
	t.Helper()
	clock := &webtest.Clock{}
	clock.Advance(time.Duration(1797150000000) * time.Millisecond)
	throttle := middleware.NewLoginThrottle(clock.Now)
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	engine.POST("/login", throttle.Guard(
		func(c *gin.Context) string { return c.Query("user") },
		func(c *gin.Context) {
			if c.Query("password") == "right" {
				c.Status(http.StatusOK)
				return
			}
			c.Status(http.StatusUnauthorized)
		}))
	return engine, clock
}

func attempt(engine *gin.Engine, ip, user, password string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/login?user="+user+"&password="+password, nil)
	req.RemoteAddr = ip + ":40000"
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func TestLoginThrottle(t *testing.T) {
	t.Run("sixth_attempt_is_429", func(t *testing.T) {
		engine, clock := throttled(t)
		for i := range 5 {
			if rec := attempt(engine, "192.0.2.1", "owner", "wrong"); rec.Code != http.StatusUnauthorized {
				t.Fatalf("failed attempt %d answered %d, want 401", i+1, rec.Code)
			}
			clock.Advance(time.Minute)
		}
		rec := attempt(engine, "192.0.2.1", "owner", "right")
		// The first failure leaves the 15-minute window 10 minutes after the fifth.
		if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") != "600" {
			t.Errorf("sixth attempt with the right password answered %d, Retry-After %q; want 429 and 600 seconds",
				rec.Code, rec.Header().Get("Retry-After"))
		}
		if code := webtest.ErrorCode(rec); code != "rate_limited" {
			t.Errorf("the 429 body has code %s, want rate_limited", code)
		}
	})

	t.Run("each_username_and_each_ip_has_its_own_count", func(t *testing.T) {
		engine, _ := throttled(t)
		for i := range 5 {
			attempt(engine, fmt.Sprintf("192.0.2.%d", i+1), "owner", "wrong")
		}
		if rec := attempt(engine, "198.51.100.7", "owner", "right"); rec.Code != http.StatusTooManyRequests {
			t.Errorf("five failures for owner from five addresses, then a sixth from a new one answered %d, want 429", rec.Code)
		}
		for i := range 5 {
			attempt(engine, "203.0.113.9", fmt.Sprintf("user%d", i), "wrong")
		}
		if rec := attempt(engine, "203.0.113.9", "someone", "right"); rec.Code != http.StatusTooManyRequests {
			t.Errorf("five failures from one address, then a new username from it answered %d, want 429", rec.Code)
		}
		if rec := attempt(engine, "198.51.100.8", "another", "right"); rec.Code != http.StatusOK {
			t.Errorf("a fresh username from a fresh address answered %d, want 200", rec.Code)
		}
	})

	t.Run("the_window_passes", func(t *testing.T) {
		engine, clock := throttled(t)
		for range 5 {
			attempt(engine, "192.0.2.1", "owner", "wrong")
		}
		clock.Advance(15 * time.Minute)
		if rec := attempt(engine, "192.0.2.1", "owner", "right"); rec.Code != http.StatusOK {
			t.Errorf("an attempt 15 minutes after the fifth failure answered %d, want 200", rec.Code)
		}
	})

	t.Run("a_success_clears_the_count", func(t *testing.T) {
		engine, _ := throttled(t)
		for range 4 {
			attempt(engine, "192.0.2.1", "owner", "wrong")
		}
		attempt(engine, "192.0.2.1", "owner", "right")
		for range 4 {
			attempt(engine, "192.0.2.1", "owner", "wrong")
		}
		if rec := attempt(engine, "192.0.2.1", "owner", "right"); rec.Code != http.StatusOK {
			t.Errorf("after 4 failures, a success and 4 more failures, a login answered %d, want 200: the success clears the count", rec.Code)
		}
	})

	t.Run("spoofed_forwarded_for_is_ignored", func(t *testing.T) {
		s := webtest.New(t)
		login := func(user, forwardedFor string) *httptest.ResponseRecorder {
			req := webtest.Request(http.MethodPost, "api/v1/auth/login", `{"username":"`+user+`","password":"x"}`)
			req.RemoteAddr = "203.0.113.9:40000"
			req.Header.Set("X-Forwarded-For", forwardedFor)
			return s.Do(req)
		}
		for i := range 5 {
			login(fmt.Sprintf("user%d", i), fmt.Sprintf("198.51.100.%d", i))
		}
		if rec := login("user5", "198.51.100.99"); rec.Code != http.StatusTooManyRequests {
			t.Errorf("a sixth failure from one untrusted peer answered %d, want 429: X-Forwarded-For from it must not count as a new address", rec.Code)
		}
	})
}
