// Package servicetest writes test data through the real services (07-testing-strategy.md, "Fixtures").
package servicetest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/spushjo/wtrain/internal/service/exercisesvc"
	"github.com/spushjo/wtrain/internal/service/workoutsvc"
	"github.com/spushjo/wtrain/internal/web/apitypes"
)

// Services are the services SeedHistory writes through.
type Services struct {
	Exercises *exercisesvc.Service
	Workouts  *workoutsvc.Service
}

// history is testdata/history/history.json: exercises as ExerciseCreate with a key, and workouts,
// workout exercises and sets in the shapes of their PUT bodies with their client ids.
type history struct {
	Exercises []struct {
		Key string `json:"key"`
		apitypes.ExerciseCreate
	} `json:"exercises"`
	Workouts []struct {
		ID string `json:"id"`
		apitypes.WorkoutPut
		Exercises []struct {
			ID       string `json:"id"`
			Exercise string `json:"exercise"`
			apitypes.WorkoutExercisePut
			Sets []struct {
				ID string `json:"id"`
				apitypes.SetPut
			} `json:"sets"`
		} `json:"exercises"`
	} `json:"workouts"`
}

// SeedHistory writes the training-history fixture for userID: it creates the exercises, then replays
// every PUT, so the rows are what the app would store. It returns the exercise ids by fixture key.
func SeedHistory(t *testing.T, s Services, userID string) map[string]string {
	t.Helper()
	ctx := t.Context()
	var h history
	raw, err := os.ReadFile(fixturePath())
	if err == nil {
		err = json.Unmarshal(raw, &h)
	}
	if err != nil {
		t.Fatalf("read the history fixture: %v", err)
	}
	ids := map[string]string{}
	for _, e := range h.Exercises {
		created, err := s.Exercises.Create(ctx, userID, exercisesvc.Create{
			Name: e.Name, Laterality: e.Laterality, Measure: e.Measure, LoadMode: e.LoadMode,
			DefaultSets: e.DefaultSets, DefaultRestS: e.DefaultRestS,
		})
		if err != nil {
			t.Fatalf("seed exercise %s: %v", e.Key, err)
		}
		ids[e.Key] = created.ID
	}
	for _, w := range h.Workouts {
		put := workoutsvc.Put{StartedAtMs: instant(t, w.StartedAt), TimeZone: w.TimeZone, BodyweightG: w.BodyweightG, EndedAtMs: optionalInstant(t, w.EndedAt)}
		if w.Notes != nil {
			put.Notes = *w.Notes
		}
		if _, _, err := s.Workouts.PutWorkout(ctx, userID, w.ID, put); err != nil {
			t.Fatalf("seed workout %s: %v", w.ID, err)
		}
		for _, we := range w.Exercises {
			put := workoutsvc.ExercisePut{WorkoutID: w.ID, ExerciseID: ids[we.Exercise], Position: we.Position, RestTargetS: we.RestTargetS}
			if we.Notes != nil {
				put.Notes = *we.Notes
			}
			if _, _, err := s.Workouts.PutExercise(ctx, userID, we.ID, put); err != nil {
				t.Fatalf("seed workout exercise %s: %v", we.ID, err)
			}
			for _, set := range we.Sets {
				_, _, err := s.Workouts.PutSet(ctx, userID, set.ID, workoutsvc.SetPut{
					WorkoutExerciseID: set.WorkoutExerciseID, Position: set.Position, Kind: set.Kind, Reps: set.Reps,
					DurationMs: set.DurationMs, LoadG: set.LoadG, Side: set.Side, Rir: set.Rir, CompletedAtMs: optionalInstant(t, set.CompletedAt),
				})
				if err != nil {
					t.Fatalf("seed set %s: %v", set.ID, err)
				}
			}
		}
	}
	return ids
}

func fixturePath() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..", "testdata", "history", "history.json")
}

func instant(t *testing.T, s string) int64 {
	t.Helper()
	ms, err := apitypes.ParseInstant(s)
	if err != nil {
		t.Fatalf("fixture instant %q: %v", s, err)
	}
	return ms
}

func optionalInstant(t *testing.T, s *string) *int64 {
	t.Helper()
	if s == nil {
		return nil
	}
	return new(instant(t, *s))
}
