package workoutsvc_test

import (
	"context"
	"testing"

	"github.com/spushjo/wtrain/internal/service/workoutsvc"
)

// TestActiveWorkout checks 04's GET /workouts/active: the newest unfinished workout started in the last 12 hours.
func TestActiveWorkout(t *testing.T) {
	ctx := context.Background()

	t.Run("only_unfinished_within_12h", func(t *testing.T) {
		f := setup(t)
		id := func(n string) string { return "019a0f40-0000-7000-8000-0000000000" + n }
		f.mustPutWorkout(t, f.owner, id("01"), workoutsvc.Put{StartedAtMs: startMs - hourMs, TimeZone: istanbul, EndedAtMs: ptr(startMs - minuteMs)})
		f.mustPutWorkout(t, f.owner, id("02"), started(startMs-12*hourMs-1))
		f.mustPutWorkout(t, f.owner, id("03"), started(startMs-3*hourMs))
		f.mustPutWorkout(t, f.owner, id("04"), started(startMs-2*hourMs))
		f.mustPutWorkout(t, f.other, id("05"), started(startMs-minuteMs))
		active, err := f.svc.Active(ctx, f.owner)
		if err != nil {
			t.Fatalf("active: %v", err)
		}
		if active == nil || active.ID != id("04") {
			t.Errorf("active workout %v, want %s: the newest unfinished one of the owner from the last 12 hours", active, id("04"))
		}
	})

	t.Run("exactly_12h_old_still_counts", func(t *testing.T) {
		f := setup(t)
		f.mustPutWorkout(t, f.owner, workoutID, started(startMs-12*hourMs))
		if active, err := f.svc.Active(ctx, f.owner); err != nil || active == nil {
			t.Errorf("active workout %v (err %v), want the one started exactly 12 hours ago", active, err)
		}
	})

	t.Run("none_when_every_workout_is_finished_or_old", func(t *testing.T) {
		f := setup(t)
		f.mustPutWorkout(t, f.owner, workoutID, started(startMs-13*hourMs))
		if active, err := f.svc.Active(ctx, f.owner); err != nil || active != nil {
			t.Errorf("active workout %v (err %v), want none: an unfinished workout from 13 hours ago is abandoned", active, err)
		}
	})
}
