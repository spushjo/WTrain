// Package middleware holds the request checks that run before a route's handler (06, "Request lifecycle").
package middleware

import (
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/web/apierr"
)

const (
	maxFailures    = 5
	throttleWindow = 15 * time.Minute
)

// LoginThrottle counts failed logins per username and per client IP in a sliding window, in memory (R4-14).
type LoginThrottle struct {
	now      func() time.Time
	mu       sync.Mutex
	failures map[string][]time.Time
}

// NewLoginThrottle returns an empty throttle reading time from now.
func NewLoginThrottle(now func() time.Time) *LoginThrottle {
	return &LoginThrottle{now: now, failures: map[string][]time.Time{}}
}

// Guard answers 429 before next runs while the username or the client IP has 5 recent failures;
// next's 401 counts as a failure and its 200 clears both counts.
func (t *LoginThrottle) Guard(username func(*gin.Context) string, next gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		keys := []string{"user:" + strings.ToLower(username(c)), "ip:" + c.ClientIP()}
		if wait := t.wait(keys); wait > 0 {
			c.Header("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
			apierr.Write(c, apierr.RateLimited)
			return
		}
		next(c)
		switch c.Writer.Status() {
		case http.StatusUnauthorized:
			t.record(keys)
		case http.StatusOK:
			t.clear(keys)
		}
	}
}

func (t *LoginThrottle) wait(keys []string) time.Duration {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := t.now()
	var wait time.Duration
	for _, k := range keys {
		recent := t.recent(k, now)
		if len(recent) >= maxFailures {
			wait = max(wait, recent[len(recent)-maxFailures].Add(throttleWindow).Sub(now))
		}
	}
	return wait
}

func (t *LoginThrottle) record(keys []string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := t.now()
	for k := range t.failures {
		t.recent(k, now)
	}
	for _, k := range keys {
		t.failures[k] = append(t.failures[k], now)
	}
}

func (t *LoginThrottle) clear(keys []string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, k := range keys {
		delete(t.failures, k)
	}
}

// recent drops k's failures that left the window, and k itself when none remain.
func (t *LoginThrottle) recent(k string, now time.Time) []time.Time {
	list := t.failures[k]
	i := 0
	for i < len(list) && !list[i].Add(throttleWindow).After(now) {
		i++
	}
	if i == len(list) {
		delete(t.failures, k)
		return nil
	}
	t.failures[k] = list[i:]
	return list[i:]
}
