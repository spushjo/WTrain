package exercisesvc_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/spushjo/wtrain/internal/database/dbtest"
	"github.com/spushjo/wtrain/internal/database/model"
	"github.com/spushjo/wtrain/internal/service/exercisesvc"
	"github.com/spushjo/wtrain/internal/service/workoutsvc"
	"github.com/spushjo/wtrain/internal/web/apierr"
	"github.com/spushjo/wtrain/internal/web/apitypes"
)

type clock struct{ now time.Time }

func (c *clock) Now() time.Time { return c.now }

const startMs = 1797150000000

func setup(t *testing.T) (*exercisesvc.Service, *gorm.DB, *clock, string) {
	t.Helper()
	db := dbtest.InitDB(t)
	c := &clock{now: time.UnixMilli(startMs).UTC()}
	return exercisesvc.New(db, c.Now), db, c, dbtest.CreateUser(t, db, "owner")
}

func pullUp(name string) exercisesvc.Create {
	return exercisesvc.Create{Name: name, Laterality: "bilateral", Measure: "reps", LoadMode: "bodyweight"}
}

func mustCreate(t *testing.T, svc *exercisesvc.Service, userID string, c exercisesvc.Create) exercisesvc.Exercise {
	t.Helper()
	e, err := svc.Create(context.Background(), userID, c)
	if err != nil {
		t.Fatalf("create %q: %v", c.Name, err)
	}
	return e
}

func ptr[T any](v T) *T { return &v }

// trained puts a workout started at startedMs in zone with the exercise in it, holding the given sets.
func trained(t *testing.T, db *gorm.DB, userID, exerciseID string, n int, startedMs int64, zone string, sets ...workoutsvc.SetPut) {
	t.Helper()
	ctx := context.Background()
	workouts := workoutsvc.New(db, func() time.Time { return time.UnixMilli(startMs) })
	workoutID := fmt.Sprintf("019a0f40-0000-7000-8000-%012d", n)
	entryID := fmt.Sprintf("019a0f41-0000-7000-8000-%012d", n)
	if _, _, err := workouts.PutWorkout(ctx, userID, workoutID, workoutsvc.Put{StartedAtMs: startedMs, TimeZone: zone}); err != nil {
		t.Fatalf("put workout %d: %v", n, err)
	}
	if _, _, err := workouts.PutExercise(ctx, userID, entryID, workoutsvc.ExercisePut{WorkoutID: workoutID, ExerciseID: exerciseID}); err != nil {
		t.Fatalf("put workout exercise %d: %v", n, err)
	}
	for i, set := range sets {
		set.WorkoutExerciseID, set.Position = entryID, i
		if _, _, err := workouts.PutSet(ctx, userID, fmt.Sprintf("019a0f42-0000-7000-%04d-%012d", 8000+n, i), set); err != nil {
			t.Fatalf("put set %d of workout %d: %v", i, n, err)
		}
	}
}

func set(kind string, n int) workoutsvc.SetPut {
	return workoutsvc.SetPut{Kind: kind, Reps: ptr(n), Side: "none"}
}

// wantNameTaken checks R5-11: a taken name is 409 conflict naming the name field.
func wantNameTaken(t *testing.T, err error, doing string) {
	t.Helper()
	var e *apierr.Error
	want := []apitypes.FieldError{{Field: "name", Code: "not_unique", Params: map[string]string{}}}
	if !errors.As(err, &e) || e.Code != "conflict" || !reflect.DeepEqual(e.Fields, want) {
		t.Errorf("%s gave %v, want 409 conflict with name not_unique (I-04)", doing, err)
	}
}

func TestCreateExercise(t *testing.T) {
	ctx := context.Background()

	t.Run("stores_the_key_and_the_dictionary_defaults", func(t *testing.T) {
		svc, db, _, owner := setup(t)
		created := mustCreate(t, svc, owner, pullUp("  Pull-up "))
		var row model.Exercise
		if err := db.Take(&row, "id = ?", created.ID).Error; err != nil {
			t.Fatalf("the created exercise %q has no row: %v", created.ID, err)
		}
		want := model.Exercise{
			ID: created.ID, UserID: owner, Name: "Pull-up", NameKey: "pull-up", Laterality: "bilateral", Measure: "reps",
			LoadMode: "bodyweight", DefaultSets: 5, DefaultRestS: 120, CreatedAtMs: startMs, UpdatedAtMs: startMs,
		}
		if row != want || created.Exercise != want || created.SessionCount != 0 || created.LastTrainedLocalDate != nil {
			t.Errorf("stored %+v and returned %+v, want %+v: the trimmed name, its key and 5 sets with 120 s rest", row, created, want)
		}
	})

	t.Run("keeps_the_defaults_sent", func(t *testing.T) {
		svc, _, _, owner := setup(t)
		c := pullUp("Plank")
		c.DefaultSets, c.DefaultRestS = ptr(3), ptr(0)
		if e := mustCreate(t, svc, owner, c); e.DefaultSets != 3 || e.DefaultRestS != 0 {
			t.Errorf("created with %d sets and %d s rest, want the 3 and 0 sent", e.DefaultSets, e.DefaultRestS)
		}
	})

	t.Run("name_key_is_unique_per_user", func(t *testing.T) {
		svc, db, _, owner := setup(t)
		mustCreate(t, svc, owner, pullUp("Pull-up"))
		_, err := svc.Create(ctx, owner, pullUp("  pull-UP "))
		wantNameTaken(t, err, "creating '  pull-UP ' beside 'Pull-up'")
		other := dbtest.CreateUser(t, db, "coach")
		if _, err := svc.Create(ctx, other, pullUp("Pull-up")); err != nil {
			t.Errorf("another user could not create 'Pull-up': %v; names are unique per user only", err)
		}
	})
}

func TestListExercises(t *testing.T) {
	ctx := context.Background()

	t.Run("sorted_by_key_without_archived_unless_asked", func(t *testing.T) {
		svc, _, _, owner := setup(t)
		mustCreate(t, svc, owner, pullUp("pistol squat"))
		archived := mustCreate(t, svc, owner, pullUp("Bar dip"))
		mustCreate(t, svc, owner, pullUp("Pull-up"))
		if _, err := svc.Patch(ctx, owner, archived.ID, exercisesvc.Patch{Archived: ptr(true)}); err != nil {
			t.Fatalf("archive: %v", err)
		}
		names := func(includeArchived bool) []string {
			list, err := svc.List(ctx, owner, includeArchived)
			if err != nil {
				t.Fatalf("list: %v", err)
			}
			out := []string{}
			for _, e := range list {
				out = append(out, e.Name)
			}
			return out
		}
		if got, want := names(false), []string{"pistol squat", "Pull-up"}; !reflect.DeepEqual(got, want) {
			t.Errorf("active list = %v, want %v: by name_key, archived hidden", got, want)
		}
		if got, want := names(true), []string{"Bar dip", "pistol squat", "Pull-up"}; !reflect.DeepEqual(got, want) {
			t.Errorf("list with archived = %v, want %v", got, want)
		}
	})
}

// TestExerciseHistory checks I15-3: a session is a workout exercise with at least one work set, and
// the last one is dated in its workout's own zone.
func TestExerciseHistory(t *testing.T) {
	ctx := context.Background()
	const dayMs = 86_400_000

	t.Run("counts_sessions_with_work_sets", func(t *testing.T) {
		svc, db, _, owner := setup(t)
		e := mustCreate(t, svc, owner, pullUp("Pull-up"))
		untrained := mustCreate(t, svc, owner, pullUp("Bar dip"))
		// 2026-12-10T22:30Z is already the 11th in Istanbul.
		const lateMs = 1797201000000 - 3*dayMs
		trained(t, db, owner, e.ID, 1, lateMs-5*dayMs, "Europe/Istanbul", set("work", 8), set("work", 7))
		trained(t, db, owner, e.ID, 2, lateMs, "Europe/Istanbul", set("warmup", 5), set("work", 8))
		trained(t, db, owner, e.ID, 3, lateMs+dayMs, "UTC", set("warmup", 5))
		trained(t, db, owner, e.ID, 4, lateMs+2*dayMs, "UTC")
		list, err := svc.List(ctx, owner, false)
		if err != nil || len(list) != 2 {
			t.Fatalf("list: %d exercises (err %v), want 2", len(list), err)
		}
		got := map[string]string{}
		for _, x := range list {
			last := "null"
			if x.LastTrainedLocalDate != nil {
				last = *x.LastTrainedLocalDate
			}
			got[x.Name] = fmt.Sprintf("%d sessions, last %s", x.SessionCount, last)
		}
		want := map[string]string{"Pull-up": "2 sessions, last 2026-12-11", "Bar dip": "0 sessions, last null"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("history %v, want %v: a warm-up-only or empty workout is no session", got, want)
		}
		if one, err := svc.Get(ctx, owner, e.ID); err != nil || one.SessionCount != 2 {
			t.Errorf("get answered %d sessions (err %v), want 2 like the list", one.SessionCount, err)
		}
		if one, err := svc.Get(ctx, owner, untrained.ID); err != nil || one.SessionCount != 0 || one.LastTrainedLocalDate != nil {
			t.Errorf("an exercise never trained answered %+v (err %v), want 0 sessions and no date", one, err)
		}
	})
}

func TestPatchExercise(t *testing.T) {
	ctx := context.Background()

	t.Run("rename_onto_existing_name_conflicts", func(t *testing.T) {
		svc, _, _, owner := setup(t)
		mustCreate(t, svc, owner, pullUp("Pull-up"))
		dip := mustCreate(t, svc, owner, pullUp("Bar dip"))
		_, err := svc.Patch(ctx, owner, dip.ID, exercisesvc.Patch{Name: ptr("pull-up")})
		wantNameTaken(t, err, "renaming 'Bar dip' to 'pull-up'")
		if got, _ := svc.Get(ctx, owner, dip.ID); got.Name != "Bar dip" {
			t.Errorf("the refused rename left the name %q, want 'Bar dip'", got.Name)
		}
		renamed, err := svc.Patch(ctx, owner, dip.ID, exercisesvc.Patch{Name: ptr("Ring dip")})
		if err != nil || renamed.Name != "Ring dip" || renamed.NameKey != "ring dip" {
			t.Errorf("renaming to 'Ring dip' gave %+v (err %v), want name 'Ring dip' and key 'ring dip'", renamed, err)
		}
	})

	t.Run("a_new_spelling_of_its_own_name_is_no_conflict", func(t *testing.T) {
		svc, _, _, owner := setup(t)
		e := mustCreate(t, svc, owner, pullUp("Pull-up"))
		if got, err := svc.Patch(ctx, owner, e.ID, exercisesvc.Patch{Name: ptr("Pull-Up")}); err != nil || got.Name != "Pull-Up" {
			t.Errorf("respelling its own name gave %+v (err %v), want the name 'Pull-Up'", got, err)
		}
	})

	t.Run("default_rest_changes", func(t *testing.T) {
		svc, _, c, owner := setup(t)
		e := mustCreate(t, svc, owner, pullUp("Pull-up"))
		c.now = c.now.Add(time.Minute)
		got, err := svc.Patch(ctx, owner, e.ID, exercisesvc.Patch{DefaultRestS: ptr(90)})
		want := e
		want.DefaultRestS, want.UpdatedAtMs = 90, startMs+60_000
		if err != nil || got != want {
			t.Errorf("patching the rest to 90 s gave %+v (err %v), want %+v: only the rest and updated_at change", got, err, want)
		}
		if stored, _ := svc.Get(ctx, owner, e.ID); stored != want {
			t.Errorf("stored %+v after the patch, want %+v", stored, want)
		}
	})

	t.Run("laterality_locked_with_history", func(t *testing.T) {
		svc, db, _, owner := setup(t)
		e := mustCreate(t, svc, owner, pullUp("Pull-up"))
		trained(t, db, owner, e.ID, 1, startMs, "UTC", set("work", 8))
		for _, p := range []exercisesvc.Patch{{Laterality: ptr("unilateral")}, {Measure: ptr("time")}} {
			_, err := svc.Patch(ctx, owner, e.ID, p)
			var ae *apierr.Error
			if !errors.As(err, &ae) || ae.Code != "conflict" {
				t.Errorf("patching %+v of an exercise with sets gave %v, want 409 conflict: it would change the meaning of history", p, err)
			}
		}
		if stored, _ := svc.Get(ctx, owner, e.ID); stored.Laterality != "bilateral" || stored.Measure != "reps" {
			t.Errorf("the refused patches left %s %s, want bilateral reps", stored.Laterality, stored.Measure)
		}
		same := exercisesvc.Patch{Laterality: ptr("bilateral"), Measure: ptr("reps"), DefaultSets: ptr(3)}
		if got, err := svc.Patch(ctx, owner, e.ID, same); err != nil || got.DefaultSets != 3 {
			t.Errorf("a form resending the same laterality and measure gave %+v (err %v), want the change of sets to 3 saved", got, err)
		}
	})

	t.Run("laterality_changes_while_there_are_no_sets", func(t *testing.T) {
		svc, db, _, owner := setup(t)
		e := mustCreate(t, svc, owner, pullUp("Pistol squat"))
		trained(t, db, owner, e.ID, 1, startMs, "UTC")
		got, err := svc.Patch(ctx, owner, e.ID, exercisesvc.Patch{Laterality: ptr("unilateral"), Measure: ptr("time")})
		if err != nil || got.Laterality != "unilateral" || got.Measure != "time" {
			t.Errorf("patching an exercise without sets gave %+v (err %v), want unilateral time", got, err)
		}
	})

	t.Run("archiving_keeps_its_instant_and_unarchiving_clears_it", func(t *testing.T) {
		svc, _, c, owner := setup(t)
		e := mustCreate(t, svc, owner, pullUp("Pull-up"))
		first, err := svc.Patch(ctx, owner, e.ID, exercisesvc.Patch{Archived: ptr(true)})
		if err != nil || first.ArchivedAtMs == nil || *first.ArchivedAtMs != startMs {
			t.Fatalf("archiving gave %+v (err %v), want archived_at_ms %d", first, err, startMs)
		}
		c.now = c.now.Add(time.Hour)
		if again, _ := svc.Patch(ctx, owner, e.ID, exercisesvc.Patch{Archived: ptr(true)}); again.ArchivedAtMs == nil || *again.ArchivedAtMs != startMs {
			t.Errorf("archiving again moved archived_at_ms to %v, want it kept at %d", again.ArchivedAtMs, startMs)
		}
		if back, _ := svc.Patch(ctx, owner, e.ID, exercisesvc.Patch{Archived: ptr(false)}); back.ArchivedAtMs != nil {
			t.Errorf("unarchiving left archived_at_ms %d, want null", *back.ArchivedAtMs)
		}
	})
}
