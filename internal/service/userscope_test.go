package service_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/spushjo/wtrain/internal/database/dbtest"
	"github.com/spushjo/wtrain/internal/service/analyticssvc"
	"github.com/spushjo/wtrain/internal/service/authsvc"
	"github.com/spushjo/wtrain/internal/service/exercisesvc"
	"github.com/spushjo/wtrain/internal/service/exportsvc"
	"github.com/spushjo/wtrain/internal/service/tokensvc"
	"github.com/spushjo/wtrain/internal/service/workoutsvc"
	"github.com/spushjo/wtrain/internal/web/apierr"
)

func wantNotFound(t *testing.T, err error, doing string) {
	t.Helper()
	var e *apierr.Error
	if !errors.As(err, &e) || e.Code != "not_found" {
		t.Errorf("%s gave %v, want not_found: another user's row is 404, never 403 (I-01)", doing, err)
	}
}

// TestUserScoping checks I-01 for every service method that takes an ID (07-testing-strategy.md, "Invariants").
func TestUserScoping(t *testing.T) {
	ctx := context.Background()
	now := func() time.Time { return time.UnixMilli(1797150000000).UTC() }

	t.Run("tokensvc/other_users_row_is_not_found", func(t *testing.T) {
		db := dbtest.InitDB(t)
		owner, other := dbtest.CreateUser(t, db, "owner"), dbtest.CreateUser(t, db, "coach")
		tokens := tokensvc.New(db, now)
		created, token, err := tokens.Create(ctx, owner, tokensvc.Create{Name: "ci", Scopes: []string{"read"}})
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		wantNotFound(t, tokens.Revoke(ctx, other, created.ID), "revoking the owner's token as another user")
		if listed, err := tokens.List(ctx, other); err != nil || len(listed) != 0 {
			t.Errorf("another user listed %d tokens (err %v), want none of the owner's", len(listed), err)
		}
		if _, err := authsvc.New(db, now).AuthenticateToken(ctx, token); err != nil {
			t.Errorf("the owner's token stopped working after another user's revoke: %v", err)
		}
	})

	t.Run("authsvc/other_users_row_is_not_found", func(t *testing.T) {
		db := dbtest.InitDB(t)
		auth := authsvc.New(db, now)
		password, err := auth.CreateOwner(ctx)
		if err != nil {
			t.Fatalf("create the owner: %v", err)
		}
		other := dbtest.CreateUser(t, db, "coach")
		session, token, err := auth.Login(ctx, "owner", password, "")
		if err != nil {
			t.Fatalf("login: %v", err)
		}
		wantNotFound(t, auth.RevokeSession(ctx, other, session.ID), "revoking the owner's session as another user")
		if listed, err := auth.ListSessions(ctx, other); err != nil || len(listed) != 0 {
			t.Errorf("another user listed %d sessions (err %v), want none of the owner's", len(listed), err)
		}
		if _, err := auth.Authenticate(ctx, token); err != nil {
			t.Errorf("the owner's session ended after another user's revoke: %v", err)
		}
		if _, err := auth.ResetPassword(ctx, other); err != nil {
			t.Fatalf("reset another user's password: %v", err)
		}
		if _, err := auth.Authenticate(ctx, token); err != nil {
			t.Errorf("the owner's session ended after another user's password reset: %v", err)
		}
		if _, _, err := auth.Login(ctx, "owner", password, ""); err != nil {
			t.Errorf("the owner's password stopped working after another user's password reset: %v", err)
		}
	})
	t.Run("exercisesvc/other_users_row_is_not_found", func(t *testing.T) {
		db := dbtest.InitDB(t)
		owner, other := dbtest.CreateUser(t, db, "owner"), dbtest.CreateUser(t, db, "coach")
		exercises := exercisesvc.New(db, now)
		created, err := exercises.Create(ctx, owner, exercisesvc.Create{Name: "Pull-up", Laterality: "bilateral", Measure: "reps", LoadMode: "bodyweight"})
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		_, err = exercises.Get(ctx, other, created.ID)
		wantNotFound(t, err, "reading the owner's exercise as another user")
		archive := true
		_, err = exercises.Patch(ctx, other, created.ID, exercisesvc.Patch{Archived: &archive})
		wantNotFound(t, err, "archiving the owner's exercise as another user")
		if listed, err := exercises.List(ctx, other, true); err != nil || len(listed) != 0 {
			t.Errorf("another user listed %d exercises (err %v), want none of the owner's", len(listed), err)
		}
		if got, err := exercises.Get(ctx, owner, created.ID); err != nil || got.ArchivedAtMs != nil {
			t.Errorf("the owner's exercise is %+v (err %v) after another user's patch, want it unarchived", got, err)
		}
	})

	t.Run("workoutsvc/other_users_row_is_not_found", func(t *testing.T) {
		db := dbtest.InitDB(t)
		owner, other := dbtest.CreateUser(t, db, "owner"), dbtest.CreateUser(t, db, "coach")
		pullUp, err := exercisesvc.New(db, now).Create(ctx, owner, exercisesvc.Create{Name: "Pull-up", Laterality: "bilateral", Measure: "reps", LoadMode: "bodyweight"})
		if err != nil {
			t.Fatalf("create exercise: %v", err)
		}
		workouts := workoutsvc.New(db, now)
		const workoutID, entryID = "019a0f40-0000-7000-8000-000000000001", "019a0f41-0000-7000-8000-000000000001"
		if _, _, err := workouts.PutWorkout(ctx, owner, workoutID, workoutsvc.Put{StartedAtMs: now().UnixMilli(), TimeZone: "UTC"}); err != nil {
			t.Fatalf("put workout: %v", err)
		}
		if _, _, err := workouts.PutExercise(ctx, owner, entryID, workoutsvc.ExercisePut{WorkoutID: workoutID, ExerciseID: pullUp.ID}); err != nil {
			t.Fatalf("put workout exercise: %v", err)
		}
		const setID = "019a0f42-0000-7000-8000-000000000001"
		eight := 8
		set := workoutsvc.SetPut{WorkoutExerciseID: entryID, Kind: "work", Reps: &eight, Side: "none"}
		if _, _, err := workouts.PutSet(ctx, owner, setID, set); err != nil {
			t.Fatalf("put set: %v", err)
		}
		_, err = workouts.Get(ctx, other, workoutID)
		wantNotFound(t, err, "reading the owner's workout as another user")
		_, _, err = workouts.PutSet(ctx, other, "019a0f42-0000-7000-8000-000000000002", set)
		wantNotFound(t, err, "adding a set to the owner's workout exercise as another user")
		wantNotFound(t, workouts.DeleteSet(ctx, other, setID), "deleting the owner's set as another user")
		wantNotFound(t, workouts.DeleteExercise(ctx, other, entryID), "deleting the owner's workout exercise as another user")
		notes := "Not mine"
		_, err = workouts.PatchWorkout(ctx, other, workoutID, workoutsvc.Patch{Notes: &notes})
		wantNotFound(t, err, "editing the owner's workout as another user")
		wantNotFound(t, workouts.DeleteWorkout(ctx, other, workoutID), "deleting the owner's workout as another user")
		if active, err := workouts.Active(ctx, other); err != nil || active != nil {
			t.Errorf("another user's active workout is %v (err %v), want none of the owner's", active, err)
		}
		if page, err := workouts.List(ctx, other, workoutsvc.ListFilter{Limit: 50, ExerciseID: pullUp.ID}); err != nil || len(page.Items) != 0 {
			t.Errorf("another user's history filtered by the owner's exercise lists %d workouts (err %v), want none", len(page.Items), err)
		}
		if w, err := workouts.Get(ctx, owner, workoutID); err != nil || len(w.Exercises) != 1 || len(w.Exercises[0].Sets) != 1 {
			t.Errorf("the owner's workout has %+v (err %v) after another user's deletes, want its exercise and set kept", w.Exercises, err)
		}
	})

	t.Run("analyticssvc/other_users_row_is_not_found", func(t *testing.T) {
		db := dbtest.InitDB(t)
		owner, other := dbtest.CreateUser(t, db, "owner"), dbtest.CreateUser(t, db, "coach")
		pullUp, err := exercisesvc.New(db, now).Create(ctx, owner, exercisesvc.Create{Name: "Pull-up", Laterality: "bilateral", Measure: "reps", LoadMode: "bodyweight"})
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		workouts := workoutsvc.New(db, now)
		const workoutID, entryID = "019a0f40-0000-7000-8000-000000000001", "019a0f41-0000-7000-8000-000000000001"
		if _, _, err := workouts.PutWorkout(ctx, owner, workoutID, workoutsvc.Put{StartedAtMs: now().UnixMilli() - 86400000, TimeZone: "UTC"}); err != nil {
			t.Fatalf("put workout: %v", err)
		}
		if _, _, err := workouts.PutExercise(ctx, owner, entryID, workoutsvc.ExercisePut{WorkoutID: workoutID, ExerciseID: pullUp.ID}); err != nil {
			t.Fatalf("put workout exercise: %v", err)
		}
		eight := 8
		set := workoutsvc.SetPut{WorkoutExerciseID: entryID, Kind: "work", Reps: &eight, Side: "none"}
		if _, _, err := workouts.PutSet(ctx, owner, "019a0f42-0000-7000-8000-000000000001", set); err != nil {
			t.Fatalf("put set: %v", err)
		}
		svc := analyticssvc.New(db, now)
		_, err = svc.Exercise(ctx, other, pullUp.ID, nil)
		wantNotFound(t, err, "reading the analytics of the owner's exercise as another user")
		_, err = svc.WorkoutSummary(ctx, other, workoutID)
		wantNotFound(t, err, "reading the summary of the owner's workout as another user")
		if s, err := svc.WorkoutSummary(ctx, owner, workoutID); err != nil || len(s.Items) != 1 {
			t.Errorf("the owner's summary has %+v (err %v), want the Pull-up", s.Items, err)
		}
		if d, err := svc.Dashboard(ctx, other, nil); err != nil || d.HasNext || d.HasExercises || d.HasWorkouts {
			t.Errorf("another user's dashboard has next %v, exercises %v, workouts %v (err %v), want none of the owner's", d.HasNext, d.HasExercises, d.HasWorkouts, err)
		}
		if s, err := svc.Suggestion(ctx, other, nil); err != nil || s.HasNext {
			t.Errorf("another user is suggested %+v (err %v), want nothing: the Pull-up is the owner's", s.Exercise, err)
		}
		if s, err := svc.Suggestion(ctx, owner, nil); err != nil || !s.HasNext || s.Exercise.ID != pullUp.ID {
			t.Errorf("the owner is suggested %+v (err %v), want the Pull-up trained yesterday", s.Exercise, err)
		}
	})

	t.Run("exportsvc/other_users_rows_are_not_exported", func(t *testing.T) {
		db := dbtest.InitDB(t)
		owner, other := dbtest.CreateUser(t, db, "owner"), dbtest.CreateUser(t, db, "coach")
		pullUp, err := exercisesvc.New(db, now).Create(ctx, owner, exercisesvc.Create{Name: "Pull-up", Laterality: "bilateral", Measure: "reps", LoadMode: "bodyweight"})
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		workouts := workoutsvc.New(db, now)
		workoutID, entryID := "019a0f40-0000-7000-8000-000000000001", "019a0f41-0000-7000-8000-000000000001"
		if _, _, err := workouts.PutWorkout(ctx, owner, workoutID, workoutsvc.Put{StartedAtMs: now().UnixMilli(), TimeZone: "UTC"}); err != nil {
			t.Fatalf("put workout: %v", err)
		}
		if _, _, err := workouts.PutExercise(ctx, owner, entryID, workoutsvc.ExercisePut{WorkoutID: workoutID, ExerciseID: pullUp.ID}); err != nil {
			t.Fatalf("put workout exercise: %v", err)
		}
		set := workoutsvc.SetPut{WorkoutExerciseID: entryID, Kind: "work", Reps: new(8), Side: "none"}
		if _, _, err := workouts.PutSet(ctx, owner, "019a0f42-0000-7000-8000-000000000001", set); err != nil {
			t.Fatalf("put set: %v", err)
		}
		svc := exportsvc.New(db, now)
		var csv bytes.Buffer
		_, write, err := svc.SetsCSV(ctx, other)
		if err == nil {
			err = write(&csv)
		}
		if err != nil || strings.Count(csv.String(), "\n") != 1 {
			t.Errorf("another user's CSV is %q (err %v), want the header alone: the set is the owner's", csv.String(), err)
		}
		full, err := svc.Full(ctx, other)
		if err != nil || full.User.ID != other || len(full.Exercises)+len(full.Workouts) != 0 {
			t.Errorf("another user's export is of %s with %d exercises and %d workouts (err %v), want their own and empty", full.User.ID, len(full.Exercises), len(full.Workouts), err)
		}
	})
}
