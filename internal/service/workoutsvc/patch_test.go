package workoutsvc_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/spushjo/wtrain/internal/service/workoutsvc"
	"github.com/spushjo/wtrain/internal/web/apierr"
)

// wantTimeField checks a 400 whose one field error is field code with param set to the instant want.
func wantTimeField(t *testing.T, err error, field, code, param, want, rule string) {
	t.Helper()
	var e *apierr.Error
	if !errors.As(err, &e) || e.Code != "validation_failed" || len(e.Fields) != 1 {
		t.Fatalf("gave %v, want 400 validation_failed with one field error: %s", err, rule)
	}
	got := e.Fields[0]
	if got.Field != field || got.Code != code || got.Params[param] != want {
		t.Errorf("field error %s %s %v, want %s %s with %s %s: %s", got.Field, got.Code, got.Params, field, code, param, want, rule)
	}
}

// TestPatchWorkout checks that a PATCH changes only the fields it sends, and keeps I-03 across stored and sent values.
func TestPatchWorkout(t *testing.T) {
	ctx := context.Background()

	t.Run("rejects_end_before_start", func(t *testing.T) {
		f := setup(t)
		f.mustPutWorkout(t, f.owner, workoutID, started(startMs))
		_, err := f.svc.PatchWorkout(ctx, f.owner, workoutID, workoutsvc.Patch{EndedAtMs: ptr(int64(startMs - 1))})
		wantTimeField(t, err, "ended_at", "too_early", "min", "2026-12-13T08:20:00.000Z",
			"a workout cannot end before the start it already has (I-03)")
		if row := f.storedWorkout(t, workoutID); row.EndedAtMs != nil {
			t.Errorf("stored ended_at_ms %d after a refused PATCH, want the workout still in progress", *row.EndedAtMs)
		}
	})

	t.Run("finishes_and_keeps_what_it_does_not_send", func(t *testing.T) {
		f := setup(t)
		f.mustPutWorkout(t, f.owner, workoutID, workoutsvc.Put{StartedAtMs: startMs, TimeZone: istanbul, BodyweightG: ptr(int64(78500)), Notes: "Hotel gym"})
		f.clock.now = f.clock.now.Add(time.Hour)
		w, err := f.svc.PatchWorkout(ctx, f.owner, workoutID, workoutsvc.Patch{EndedAtMs: ptr(int64(startMs + hourMs))})
		if err != nil {
			t.Fatalf("finish: %v", err)
		}
		if w.EndedAtMs == nil || *w.EndedAtMs != startMs+hourMs {
			t.Errorf("answered ended_at_ms %v, want %d: Finish ends the workout", w.EndedAtMs, startMs+hourMs)
		}
		row := f.storedWorkout(t, workoutID)
		if row.StartedAtMs != startMs || row.TimeZone != istanbul || row.BodyweightG == nil || *row.BodyweightG != 78500 || row.Notes != "Hotel gym" {
			t.Errorf("stored %+v, want the start, zone, bodyweight and notes the PATCH left out kept", row)
		}
		if row.UpdatedAtMs != startMs+hourMs {
			t.Errorf("updated_at_ms %d, want now (%d)", row.UpdatedAtMs, startMs+hourMs)
		}
	})

	t.Run("may_end_when_it_starts", func(t *testing.T) {
		f := setup(t)
		f.mustPutWorkout(t, f.owner, workoutID, started(startMs))
		if _, err := f.svc.PatchWorkout(ctx, f.owner, workoutID, workoutsvc.Patch{EndedAtMs: ptr(int64(startMs))}); err != nil {
			t.Errorf("ending at the start instant gave %v, want it stored: I-03 allows ended = started", err)
		}
	})

	t.Run("stores_notes_and_bodyweight", func(t *testing.T) {
		f := setup(t)
		f.mustPutWorkout(t, f.owner, workoutID, workoutsvc.Put{StartedAtMs: startMs, TimeZone: istanbul, EndedAtMs: ptr(int64(startMs + hourMs))})
		_, err := f.svc.PatchWorkout(ctx, f.owner, workoutID, workoutsvc.Patch{Notes: ptr("Felt strong"), BodyweightG: ptr(int64(78500))})
		if err != nil {
			t.Fatalf("edit: %v", err)
		}
		row := f.storedWorkout(t, workoutID)
		if row.Notes != "Felt strong" || row.BodyweightG == nil || *row.BodyweightG != 78500 || row.EndedAtMs == nil || *row.EndedAtMs != startMs+hourMs {
			t.Errorf("stored %+v, want notes Felt strong and bodyweight_g 78500 with the end kept", row)
		}
	})

	t.Run("rejects_start_moved_past_the_end", func(t *testing.T) {
		f := setup(t)
		f.mustPutWorkout(t, f.owner, workoutID, workoutsvc.Put{StartedAtMs: startMs, TimeZone: istanbul, EndedAtMs: ptr(int64(startMs + hourMs))})
		_, err := f.svc.PatchWorkout(ctx, f.owner, workoutID, workoutsvc.Patch{StartedAtMs: ptr(int64(startMs + 2*hourMs))})
		wantTimeField(t, err, "started_at", "too_late", "max", "2026-12-13T09:20:00.000Z",
			"a start moved past the stored end is refused on the field the owner changed (I-03)")
		if row := f.storedWorkout(t, workoutID); row.StartedAtMs != startMs {
			t.Errorf("stored started_at_ms %d after a refused PATCH, want %d", row.StartedAtMs, startMs)
		}
	})

	t.Run("an_unknown_one_is_not_found", func(t *testing.T) {
		f := setup(t)
		_, err := f.svc.PatchWorkout(ctx, f.owner, workoutID, workoutsvc.Patch{Notes: ptr("Felt strong")})
		wantNotFound(t, err, "patching a workout that was never put")
	})
}
