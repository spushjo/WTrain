//go:build !race

package api_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/spushjo/wtrain/internal/uuidv7"
	"github.com/spushjo/wtrain/tests/support/webtest"
)

// TestPutSetLatency holds logging a set under 50 ms at p95 with years of history stored
// (07-testing-strategy.md, "Performance checks").
func TestPutSetLatency(t *testing.T) {
	s := webtest.New(t)
	cookie, csrf := s.Login(t)
	var owner string
	if err := s.DB.Table("user").Select("id").Where("username = ?", "owner").Scan(&owner).Error; err != nil || owner == "" {
		t.Fatalf("read the owner's id (err %v)", err)
	}
	pullUp := s.StoreSynthetic(t, owner, 5000)

	const workoutID, entryID = "019a0f40-0000-7000-8000-000000000001", "019a0f41-0000-7000-8000-000000000001"
	for _, put := range [][2]string{
		{"api/v1/workouts/" + workoutID, `{"started_at":"2026-12-13T08:00:00.000Z","time_zone":"Europe/Istanbul"}`},
		{"api/v1/workout-exercises/" + entryID, `{"workout_id":"` + workoutID + `","exercise_id":"` + pullUp + `","position":0}`},
	} {
		if rec := s.As(cookie, csrf, webtest.Request(http.MethodPut, put[0], put[1])); rec.Code != http.StatusCreated {
			t.Fatalf("PUT %s answered %d: %s", put[0], rec.Code, rec.Body)
		}
	}
	took := make([]time.Duration, 200)
	for i := range took {
		body := fmt.Sprintf(`{"workout_exercise_id":"%s","position":%d,"kind":"work","reps":8,"duration_ms":null,"load_g":null,`+
			`"side":"none","rir":null,"completed_at":"2026-12-13T08:20:00.000Z"}`, entryID, i)
		req := webtest.Request(http.MethodPut, "api/v1/sets/"+uuidv7.New(), body)
		start := time.Now()
		rec := s.As(cookie, csrf, req)
		took[i] = time.Since(start)
		if rec.Code != http.StatusCreated {
			t.Fatalf("PUT set %d answered %d: %s", i, rec.Code, rec.Body)
		}
	}
	slices.Sort(took)
	if p95 := took[len(took)*95/100-1]; p95 >= 50*time.Millisecond {
		t.Errorf("p95 of 200 set PUTs is %v, want under 50 ms: logging a set would lag on a long history", p95)
	}
}
