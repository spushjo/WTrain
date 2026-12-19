// Package servicetest writes test data through the real services (07-testing-strategy.md, "Fixtures").
package servicetest

import (
	"context"
	"encoding/json"
	"fmt"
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

// history is tests/testdata/history/history.json: exercises as ExerciseCreate with a key, and workouts,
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
	ids, err := Seed(t.Context(), s, userID)
	if err != nil {
		t.Fatal(err)
	}
	return ids
}

// Seed is SeedHistory for callers without a test, such as make fixture-db.
func Seed(ctx context.Context, s Services, userID string) (map[string]string, error) {
	var h history
	raw, err := os.ReadFile(fixturePath())
	if err == nil {
		err = json.Unmarshal(raw, &h)
	}
	if err != nil {
		return nil, fmt.Errorf("read the history fixture: %w", err)
	}
	ids := map[string]string{}
	for _, e := range h.Exercises {
		created, err := s.Exercises.Create(ctx, userID, exercisesvc.Create{
			Name: e.Name, Laterality: e.Laterality, Measure: e.Measure, LoadMode: e.LoadMode,
			DefaultSets: e.DefaultSets, DefaultRestS: e.DefaultRestS,
		})
		if err != nil {
			return nil, fmt.Errorf("seed exercise %s: %w", e.Key, err)
		}
		ids[e.Key] = created.ID
	}
	for _, w := range h.Workouts {
		started, err := apitypes.ParseInstant(w.StartedAt)
		if err != nil {
			return nil, fmt.Errorf("workout %s starts at %q: %w", w.ID, w.StartedAt, err)
		}
		ended, err := optionalInstant(w.EndedAt)
		if err != nil {
			return nil, fmt.Errorf("workout %s: %w", w.ID, err)
		}
		put := workoutsvc.Put{StartedAtMs: started, TimeZone: w.TimeZone, BodyweightG: w.BodyweightG, EndedAtMs: ended}
		if w.Notes != nil {
			put.Notes = *w.Notes
		}
		if _, _, err := s.Workouts.PutWorkout(ctx, userID, w.ID, put); err != nil {
			return nil, fmt.Errorf("seed workout %s: %w", w.ID, err)
		}
		for _, we := range w.Exercises {
			put := workoutsvc.ExercisePut{WorkoutID: w.ID, ExerciseID: ids[we.Exercise], Position: we.Position, RestTargetS: we.RestTargetS}
			if we.Notes != nil {
				put.Notes = *we.Notes
			}
			if _, _, err := s.Workouts.PutExercise(ctx, userID, we.ID, put); err != nil {
				return nil, fmt.Errorf("seed workout exercise %s: %w", we.ID, err)
			}
			for _, set := range we.Sets {
				completed, err := optionalInstant(set.CompletedAt)
				if err != nil {
					return nil, fmt.Errorf("set %s: %w", set.ID, err)
				}
				_, _, err = s.Workouts.PutSet(ctx, userID, set.ID, workoutsvc.SetPut{
					WorkoutExerciseID: set.WorkoutExerciseID, Position: set.Position, Kind: set.Kind, Reps: set.Reps,
					DurationMs: set.DurationMs, LoadG: set.LoadG, Side: set.Side, Rir: set.Rir, CompletedAtMs: completed,
				})
				if err != nil {
					return nil, fmt.Errorf("seed set %s: %w", set.ID, err)
				}
			}
		}
	}
	return ids, nil
}

func fixturePath() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "testdata", "history", "history.json")
}

func optionalInstant(s *string) (*int64, error) {
	if s == nil {
		return nil, nil
	}
	ms, err := apitypes.ParseInstant(*s)
	if err != nil {
		return nil, fmt.Errorf("instant %q: %w", *s, err)
	}
	return &ms, nil
}
