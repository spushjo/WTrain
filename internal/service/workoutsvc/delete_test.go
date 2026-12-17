package workoutsvc_test

import (
	"context"
	"testing"

	"github.com/spushjo/wtrain/internal/database/model"
	"github.com/spushjo/wtrain/internal/service/workoutsvc"
)

func TestDeleteWorkout(t *testing.T) {
	ctx := context.Background()

	t.Run("cascades_to_its_exercises_and_sets", func(t *testing.T) {
		f := setup(t)
		entry := f.entryOf(t, f.pullUp)
		f.mustPutSet(t, f.owner, setID, reps(entry, 0, 8))
		if err := f.svc.DeleteWorkout(ctx, f.owner, workoutID); err != nil {
			t.Fatalf("delete: %v", err)
		}
		_, err := f.svc.Get(ctx, f.owner, workoutID)
		wantNotFound(t, err, "reading a deleted workout")
		if n := f.countSets(t); n != 0 {
			t.Errorf("%d sets outlived their workout, want its sets deleted with it", n)
		}
		var entries int64
		if err := f.db.Model(&model.WorkoutExercise{}).Count(&entries).Error; err != nil || entries != 0 {
			t.Errorf("%d workout exercises outlived their workout (err %v), want none", entries, err)
		}
	})

	t.Run("an_unknown_one_is_not_found", func(t *testing.T) {
		f := setup(t)
		wantNotFound(t, f.svc.DeleteWorkout(ctx, f.owner, workoutID), "deleting a workout that was never put")
	})
}

func TestDeleteWorkoutExercise(t *testing.T) {
	ctx := context.Background()

	t.Run("removes_it_from_its_workout", func(t *testing.T) {
		f := setup(t)
		f.mustPutWorkout(t, f.owner, workoutID, started(startMs))
		f.mustPutExercise(t, f.owner, enteredID, workoutsvc.ExercisePut{WorkoutID: workoutID, ExerciseID: f.pullUp})
		if err := f.svc.DeleteExercise(ctx, f.owner, enteredID); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if w, err := f.svc.Get(ctx, f.owner, workoutID); err != nil || len(w.Exercises) != 0 {
			t.Errorf("the workout still lists %d exercises (err %v) after the delete, want none", len(w.Exercises), err)
		}
	})

	t.Run("cascades_to_sets", func(t *testing.T) {
		f := setup(t)
		entry := f.entryOf(t, f.pullUp)
		f.mustPutSet(t, f.owner, setID, reps(entry, 0, 8))
		f.mustPutSet(t, f.owner, "019a0f42-0000-7000-8000-000000000002", reps(entry, 1, 7))
		if err := f.svc.DeleteExercise(ctx, f.owner, entry); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if n := f.countSets(t); n != 0 {
			t.Errorf("%d sets outlived their workout exercise, want its sets deleted with it", n)
		}
	})

	t.Run("an_unknown_one_is_not_found", func(t *testing.T) {
		f := setup(t)
		wantNotFound(t, f.svc.DeleteExercise(ctx, f.owner, enteredID), "deleting a workout exercise that was never put")
	})
}

func TestDeleteSet(t *testing.T) {
	ctx := context.Background()

	t.Run("removes_it_from_its_workout_exercise", func(t *testing.T) {
		f := setup(t)
		entry := f.entryOf(t, f.pullUp)
		const kept = "019a0f42-0000-7000-8000-000000000002"
		f.mustPutSet(t, f.owner, setID, reps(entry, 0, 8))
		f.mustPutSet(t, f.owner, kept, reps(entry, 1, 7))
		if err := f.svc.DeleteSet(ctx, f.owner, setID); err != nil {
			t.Fatalf("delete: %v", err)
		}
		w, err := f.svc.Get(ctx, f.owner, workoutID)
		if err != nil || len(w.Exercises) != 1 || len(w.Exercises[0].Sets) != 1 || w.Exercises[0].Sets[0].ID != kept {
			t.Errorf("the workout lists %+v (err %v) after the delete, want only set %s left", w.Exercises, err, kept)
		}
	})

	t.Run("an_unknown_one_is_not_found", func(t *testing.T) {
		f := setup(t)
		wantNotFound(t, f.svc.DeleteSet(ctx, f.owner, setID), "deleting a set that was never put")
	})
}
