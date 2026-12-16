//go:build !race

package web_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/spushjo/wtrain/internal/analytics"
	"github.com/spushjo/wtrain/internal/database/model"
	"github.com/spushjo/wtrain/internal/uuidv7"
	"github.com/spushjo/wtrain/internal/web/webtest"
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
	pullUp := storeSynthetic(t, s, owner, 5000)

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

// storeSynthetic writes n synthetic workouts of the owner straight into the database, as replaying them
// through the API would take minutes; it returns the id of a bilateral reps exercise.
func storeSynthetic(t *testing.T, s *webtest.Server, owner string, n int) string {
	t.Helper()
	exercises, workouts := analytics.SyntheticHistory(n)
	ids := map[string]string{}
	var rows []model.Exercise
	for i, e := range exercises {
		ids[e.ID] = uuidv7.New()
		rows = append(rows, model.Exercise{
			ID: ids[e.ID], UserID: owner, Name: fmt.Sprintf("Exercise %02d", i), NameKey: e.NameKey,
			Laterality: string(e.Laterality), Measure: string(e.Measure), LoadMode: "bodyweight", DefaultSets: 5, DefaultRestS: 120,
		})
	}
	var ws []model.Workout
	var entries []model.WorkoutExercise
	var sets []model.SetEntry
	for _, w := range workouts {
		wid := uuidv7.New()
		ws = append(ws, model.Workout{ID: wid, UserID: owner, StartedAtMs: w.StartedAtMS, TimeZone: w.TimeZone})
		for _, we := range w.Exercises {
			eid := uuidv7.New()
			entries = append(entries, model.WorkoutExercise{ID: eid, UserID: owner, WorkoutID: wid, ExerciseID: ids[we.ExerciseID], Position: we.Position})
			for pos, set := range we.Sets {
				row := model.SetEntry{
					ID: uuidv7.New(), UserID: owner, WorkoutExerciseID: eid, Position: pos, Kind: string(set.Kind),
					DurationMs: set.DurationMS, LoadG: set.LoadG, Side: string(set.Side),
				}
				if set.Reps != nil {
					row.Reps = new(int(*set.Reps))
				}
				sets = append(sets, row)
			}
		}
	}
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		for _, batch := range []any{&rows, &ws, &entries, &sets} {
			if err := tx.CreateInBatches(batch, 500).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("store %d synthetic workouts: %v", n, err)
	}
	t.Logf("stored %d workouts, %d workout exercises and %d sets", len(ws), len(entries), len(sets))
	return ids[exercises[0].ID]
}
