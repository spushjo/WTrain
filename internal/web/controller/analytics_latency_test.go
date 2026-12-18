//go:build !race

package controller_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/spushjo/wtrain/internal/analytics"
	"github.com/spushjo/wtrain/internal/web/apitypes"
	"github.com/spushjo/wtrain/internal/web/webtest"
)

// TestAnalyticsLatency holds the dashboard and the suggestion under 200 ms each with 5 000 workouts
// stored (07-testing-strategy.md, "Performance checks"). Not built with -race, which slows code 2 to 20 times.
func TestAnalyticsLatency(t *testing.T) {
	o := newOwner(t)
	var userID string
	if err := o.s.DB.Table("user").Select("id").Where("username = ?", "owner").Scan(&userID).Error; err != nil || userID == "" {
		t.Fatalf("read the owner's id (err %v)", err)
	}
	o.s.StoreSynthetic(t, userID, 5000)
	_, workouts := analytics.SyntheticHistory(5000)
	asOf := apitypes.Instant(workouts[len(workouts)-1].StartedAtMS + int64(24*time.Hour/time.Millisecond))

	for _, c := range []struct {
		name, path string
		suggests   func(raw []byte) bool
	}{
		{"dashboard", "api/v1/analytics/dashboard", func(raw []byte) bool {
			var d struct {
				NextSession *struct{}  `json:"next_session"`
				DaysSince   []struct{} `json:"days_since"`
			}
			return json.Unmarshal(raw, &d) == nil && d.NextSession != nil && len(d.DaysSince) == 12
		}},
		{"suggestion", "api/v1/suggestions/next", func(raw []byte) bool {
			var s struct {
				Suggestion *struct{} `json:"suggestion"`
			}
			return json.Unmarshal(raw, &s) == nil && s.Suggestion != nil
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			// The fastest of three requests measures the server rather than a busy runner's scheduling.
			best := time.Duration(1<<63 - 1)
			for range 3 {
				req := webtest.Request(http.MethodGet, c.path+"?as_of="+asOf, "")
				start := time.Now()
				rec := o.s.As(o.cookie, o.csrf, req)
				best = min(best, time.Since(start))
				if rec.Code != http.StatusOK || !c.suggests(rec.Body.Bytes()) {
					t.Fatalf("GET %s answered %d without a suggestion for all 12 exercises, so its time means nothing: %.300s", c.path, rec.Code, rec.Body)
				}
			}
			t.Logf("GET %s with 5000 workouts: %v", c.path, best)
			if best >= 200*time.Millisecond {
				t.Errorf("GET %s with 5000 workouts took %v, the budget is 200ms: Today would open slowly on a long history", c.path, best)
			}
		})
	}
}
