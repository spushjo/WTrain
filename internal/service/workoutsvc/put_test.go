package workoutsvc_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/spushjo/wtrain/internal/database/dbtest"
	"github.com/spushjo/wtrain/internal/database/model"
	"github.com/spushjo/wtrain/internal/service/exercisesvc"
	"github.com/spushjo/wtrain/internal/service/workoutsvc"
	"github.com/spushjo/wtrain/internal/web/apierr"
)

type clock struct{ now time.Time }

func (c *clock) Now() time.Time { return c.now }

// 2026-12-13T08:20:00Z, a Sunday morning in Istanbul.
const startMs = 1797150000000

const (
	workoutID  = "019a0f40-0000-7000-8000-000000000001"
	enteredID  = "019a0f41-0000-7000-8000-000000000001"
	istanbul   = "Europe/Istanbul"
	minuteMs   = int64(60_000)
	hourMs     = 60 * minuteMs
	pullUpName = "Pull-up"
)

type fixture struct {
	svc           *workoutsvc.Service
	db            *gorm.DB
	clock         *clock
	owner, other  string
	pullUp, dip   string
	pistol, plank string
	squat         string
	othersPullUp  string
	exercisesByID map[string]string
}

func setup(t *testing.T) fixture {
	t.Helper()
	db := dbtest.InitDB(t)
	c := &clock{now: time.UnixMilli(startMs).UTC()}
	f := fixture{svc: workoutsvc.New(db, c.Now), db: db, clock: c, exercisesByID: map[string]string{}}
	f.owner, f.other = dbtest.CreateUser(t, db, "owner"), dbtest.CreateUser(t, db, "coach")
	exercises := exercisesvc.New(db, c.Now)
	create := func(userID, name string, how ...string) string {
		c := exercisesvc.Create{Name: name, Laterality: "bilateral", Measure: "reps", LoadMode: "bodyweight"}
		for _, h := range how {
			switch h {
			case "unilateral":
				c.Laterality = h
			case "time":
				c.Measure = h
			case "external":
				c.LoadMode = h
			}
		}
		e, err := exercises.Create(context.Background(), userID, c)
		if err != nil {
			t.Fatalf("create exercise %s: %v", name, err)
		}
		f.exercisesByID[e.ID] = name
		return e.ID
	}
	f.pullUp, f.dip, f.othersPullUp = create(f.owner, pullUpName), create(f.owner, "Bar dip"), create(f.other, pullUpName)
	f.pistol, f.plank, f.squat = create(f.owner, "Pistol squat", "unilateral"), create(f.owner, "Plank", "time"), create(f.owner, "Back squat", "external")
	return f
}

func ptr[T any](v T) *T { return &v }

func started(at int64) workoutsvc.Put {
	return workoutsvc.Put{StartedAtMs: at, TimeZone: istanbul}
}

func (f fixture) mustPutWorkout(t *testing.T, userID, id string, p workoutsvc.Put) workoutsvc.Detail {
	t.Helper()
	w, _, err := f.svc.PutWorkout(context.Background(), userID, id, p)
	if err != nil {
		t.Fatalf("put workout %s: %v", id, err)
	}
	return w
}

func (f fixture) mustPutExercise(t *testing.T, userID, id string, p workoutsvc.ExercisePut) workoutsvc.Entry {
	t.Helper()
	e, _, err := f.svc.PutExercise(context.Background(), userID, id, p)
	if err != nil {
		t.Fatalf("put workout exercise %s: %v", id, err)
	}
	return e
}

func (f fixture) storedWorkout(t *testing.T, id string) model.Workout {
	t.Helper()
	var w model.Workout
	if err := f.db.Where("id = ?", id).Take(&w).Error; err != nil {
		t.Fatalf("read workout %s: %v", id, err)
	}
	return w
}

func (f fixture) storedEntry(t *testing.T, id string) model.WorkoutExercise {
	t.Helper()
	var e model.WorkoutExercise
	if err := f.db.Where("id = ?", id).Take(&e).Error; err != nil {
		t.Fatalf("read workout exercise %s: %v", id, err)
	}
	return e
}

func wantNotFound(t *testing.T, err error, doing string) {
	t.Helper()
	var e *apierr.Error
	if !errors.As(err, &e) || e.Code != "not_found" {
		t.Errorf("%s gave %v, want not_found: another user's row is 404, never 403 (I-01)", doing, err)
	}
}

// TestPutIdempotency checks I-11: create, an identical repeat that changes nothing, a replace, and another user's id.
func TestPutIdempotency(t *testing.T) {
	ctx := context.Background()

	t.Run("workout/create", func(t *testing.T) {
		f := setup(t)
		w, created, err := f.svc.PutWorkout(ctx, f.owner, workoutID, started(startMs-minuteMs))
		if err != nil || !created {
			t.Fatalf("the first PUT gave created %v (err %v), want a new workout (201)", created, err)
		}
		row := f.storedWorkout(t, workoutID)
		if row.UserID != f.owner || row.StartedAtMs != startMs-minuteMs || row.TimeZone != istanbul || row.EndedAtMs != nil ||
			row.CreatedAtMs != startMs || row.UpdatedAtMs != startMs {
			t.Errorf("stored %+v, want the owner's workout started a minute ago in Istanbul, created and updated now", row)
		}
		if w.ID != workoutID || w.LocalDate != "2026-12-13" || len(w.Exercises) != 0 {
			t.Errorf("answered %s dated %s with %d exercises, want %s on 2026-12-13 with none", w.ID, w.LocalDate, len(w.Exercises), workoutID)
		}
	})

	t.Run("workout/repeat", func(t *testing.T) {
		f := setup(t)
		f.mustPutWorkout(t, f.owner, workoutID, started(startMs))
		f.clock.now = f.clock.now.Add(time.Minute)
		_, created, err := f.svc.PutWorkout(ctx, f.owner, workoutID, started(startMs))
		if err != nil || created {
			t.Fatalf("the repeated PUT gave created %v (err %v), want the existing workout (200)", created, err)
		}
		if row := f.storedWorkout(t, workoutID); row.UpdatedAtMs != startMs {
			t.Errorf("an identical repeat moved updated_at_ms to %d, want %d: a replayed write changes nothing", row.UpdatedAtMs, startMs)
		}
	})

	t.Run("workout/replace", func(t *testing.T) {
		f := setup(t)
		f.mustPutWorkout(t, f.owner, workoutID, workoutsvc.Put{StartedAtMs: startMs, TimeZone: istanbul, BodyweightG: ptr(int64(78500)), Notes: "Felt strong"})
		f.clock.now = f.clock.now.Add(time.Hour)
		_, created, err := f.svc.PutWorkout(ctx, f.owner, workoutID, workoutsvc.Put{StartedAtMs: startMs, TimeZone: "UTC", EndedAtMs: ptr(startMs + hourMs)})
		if err != nil || created {
			t.Fatalf("a PUT with a new body gave created %v (err %v), want the replaced workout (200)", created, err)
		}
		row := f.storedWorkout(t, workoutID)
		if row.TimeZone != "UTC" || row.EndedAtMs == nil || *row.EndedAtMs != startMs+hourMs || row.BodyweightG != nil || row.Notes != "" {
			t.Errorf("stored %+v, want every writable field replaced: UTC, ended an hour later, no bodyweight, no notes", row)
		}
		if row.CreatedAtMs != startMs || row.UpdatedAtMs != startMs+hourMs {
			t.Errorf("created %d updated %d, want created kept at %d and updated now (%d)", row.CreatedAtMs, row.UpdatedAtMs, startMs, startMs+hourMs)
		}
	})

	t.Run("workout/other_user", func(t *testing.T) {
		f := setup(t)
		f.mustPutWorkout(t, f.owner, workoutID, started(startMs))
		_, _, err := f.svc.PutWorkout(ctx, f.other, workoutID, workoutsvc.Put{StartedAtMs: startMs + hourMs, TimeZone: "UTC"})
		wantNotFound(t, err, "putting the owner's workout id as another user")
		if row := f.storedWorkout(t, workoutID); row.UserID != f.owner || row.TimeZone != istanbul {
			t.Errorf("another user's PUT left %+v, want the owner's workout untouched", row)
		}
	})

	t.Run("workout_exercise/create", func(t *testing.T) {
		f := setup(t)
		f.mustPutWorkout(t, f.owner, workoutID, started(startMs))
		e, created, err := f.svc.PutExercise(ctx, f.owner, enteredID, workoutsvc.ExercisePut{WorkoutID: workoutID, ExerciseID: f.pullUp})
		if err != nil || !created {
			t.Fatalf("the first PUT gave created %v (err %v), want a new workout exercise (201)", created, err)
		}
		row := f.storedEntry(t, enteredID)
		if row.UserID != f.owner || row.WorkoutID != workoutID || row.ExerciseID != f.pullUp || row.Position != 0 || row.RestTargetS != nil ||
			row.CreatedAtMs != startMs || row.UpdatedAtMs != startMs {
			t.Errorf("stored %+v, want the owner's Pull-up at position 0 of the workout, created and updated now", row)
		}
		if e.ExerciseName != pullUpName {
			t.Errorf("answered exercise name %q, want %q", e.ExerciseName, pullUpName)
		}
	})

	t.Run("workout_exercise/repeat", func(t *testing.T) {
		f := setup(t)
		f.mustPutWorkout(t, f.owner, workoutID, started(startMs))
		put := workoutsvc.ExercisePut{WorkoutID: workoutID, ExerciseID: f.pullUp, RestTargetS: ptr(90)}
		f.mustPutExercise(t, f.owner, enteredID, put)
		f.clock.now = f.clock.now.Add(time.Minute)
		_, created, err := f.svc.PutExercise(ctx, f.owner, enteredID, put)
		if err != nil || created {
			t.Fatalf("the repeated PUT gave created %v (err %v), want the existing workout exercise (200)", created, err)
		}
		if row := f.storedEntry(t, enteredID); row.UpdatedAtMs != startMs {
			t.Errorf("an identical repeat moved updated_at_ms to %d, want %d", row.UpdatedAtMs, startMs)
		}
	})

	t.Run("workout_exercise/replace", func(t *testing.T) {
		f := setup(t)
		f.mustPutWorkout(t, f.owner, workoutID, started(startMs))
		f.mustPutExercise(t, f.owner, enteredID, workoutsvc.ExercisePut{WorkoutID: workoutID, ExerciseID: f.pullUp, RestTargetS: ptr(90), Notes: "grip"})
		f.clock.now = f.clock.now.Add(time.Minute)
		_, created, err := f.svc.PutExercise(ctx, f.owner, enteredID, workoutsvc.ExercisePut{WorkoutID: workoutID, ExerciseID: f.dip, Position: 2})
		if err != nil || created {
			t.Fatalf("a PUT with a new body gave created %v (err %v), want the replaced workout exercise (200)", created, err)
		}
		row := f.storedEntry(t, enteredID)
		if row.ExerciseID != f.dip || row.Position != 2 || row.RestTargetS != nil || row.Notes != "" || row.UpdatedAtMs != startMs+minuteMs {
			t.Errorf("stored %+v, want Bar dip at position 2 with no rest target or notes, updated now", row)
		}
	})

	t.Run("workout_exercise/other_user", func(t *testing.T) {
		f := setup(t)
		f.mustPutWorkout(t, f.owner, workoutID, started(startMs))
		f.mustPutExercise(t, f.owner, enteredID, workoutsvc.ExercisePut{WorkoutID: workoutID, ExerciseID: f.pullUp})
		const othersWorkout = "019a0f40-0000-7000-8000-000000000002"
		f.mustPutWorkout(t, f.other, othersWorkout, started(startMs))
		_, _, err := f.svc.PutExercise(ctx, f.other, enteredID, workoutsvc.ExercisePut{WorkoutID: othersWorkout, ExerciseID: f.othersPullUp})
		wantNotFound(t, err, "putting the owner's workout exercise id as another user")
		if row := f.storedEntry(t, enteredID); row.UserID != f.owner || row.WorkoutID != workoutID {
			t.Errorf("another user's PUT left %+v, want the owner's workout exercise untouched", row)
		}
	})

	t.Run("set/create", func(t *testing.T) {
		f := setup(t)
		entry := f.entryOf(t, f.pullUp)
		s, created, err := f.svc.PutSet(ctx, f.owner, setID, reps(entry, 0, 8))
		if err != nil || !created {
			t.Fatalf("the first PUT gave created %v (err %v), want a new set (201)", created, err)
		}
		row := f.storedSet(t, setID)
		if row.UserID != f.owner || row.WorkoutExerciseID != entry || row.Position != 0 || row.Kind != "work" || row.Reps == nil || *row.Reps != 8 ||
			row.DurationMs != nil || row.LoadG != nil || row.Side != "none" || row.Rir != nil || row.CompletedAtMs == nil || *row.CompletedAtMs != startMs ||
			row.CreatedAtMs != startMs || row.UpdatedAtMs != startMs {
			t.Errorf("stored %+v, want the owner's work set of 8 reps at position 0, completed, created and updated now", row)
		}
		if s.ID != setID || s.Reps == nil || *s.Reps != 8 {
			t.Errorf("answered %+v, want set %s with 8 reps", s, setID)
		}
	})

	t.Run("set/repeat", func(t *testing.T) {
		f := setup(t)
		entry := f.entryOf(t, f.pullUp)
		f.mustPutSet(t, f.owner, setID, reps(entry, 0, 8))
		f.clock.now = f.clock.now.Add(time.Minute)
		_, created, err := f.svc.PutSet(ctx, f.owner, setID, reps(entry, 0, 8))
		if err != nil || created {
			t.Fatalf("the repeated PUT gave created %v (err %v), want the existing set (200)", created, err)
		}
		if row := f.storedSet(t, setID); row.UpdatedAtMs != startMs {
			t.Errorf("an identical repeat moved updated_at_ms to %d, want %d: a replayed set changes nothing", row.UpdatedAtMs, startMs)
		}
	})

	t.Run("set/replace", func(t *testing.T) {
		f := setup(t)
		entry := f.entryOf(t, f.pullUp)
		logged := reps(entry, 0, 8)
		logged.Rir = ptr(2)
		f.mustPutSet(t, f.owner, setID, logged)
		f.clock.now = f.clock.now.Add(time.Minute)
		corrected := workoutsvc.SetPut{WorkoutExerciseID: entry, Position: 0, Kind: "warmup", Reps: ptr(6), LoadG: ptr(int64(5000)), Side: "none"}
		_, created, err := f.svc.PutSet(ctx, f.owner, setID, corrected)
		if err != nil || created {
			t.Fatalf("a PUT with a new body gave created %v (err %v), want the corrected set (200)", created, err)
		}
		row := f.storedSet(t, setID)
		if row.Kind != "warmup" || *row.Reps != 6 || row.LoadG == nil || *row.LoadG != 5000 || row.Rir != nil || row.CompletedAtMs != nil ||
			row.CreatedAtMs != startMs || row.UpdatedAtMs != startMs+minuteMs {
			t.Errorf("stored %+v, want every writable field replaced (a 6-rep warm-up with 5 kg, no rir, not completed), updated now", row)
		}
	})

	t.Run("set/other_user", func(t *testing.T) {
		f := setup(t)
		entry := f.entryOf(t, f.pullUp)
		f.mustPutSet(t, f.owner, setID, reps(entry, 0, 8))
		const othersWorkout, othersEntry = "019a0f40-0000-7000-8000-000000000002", "019a0f41-0000-7000-8000-000000000002"
		f.mustPutWorkout(t, f.other, othersWorkout, started(startMs))
		f.mustPutExercise(t, f.other, othersEntry, workoutsvc.ExercisePut{WorkoutID: othersWorkout, ExerciseID: f.othersPullUp})
		_, _, err := f.svc.PutSet(ctx, f.other, setID, reps(othersEntry, 0, 3))
		wantNotFound(t, err, "putting the owner's set id as another user")
		if row := f.storedSet(t, setID); row.UserID != f.owner || *row.Reps != 8 {
			t.Errorf("another user's PUT left %+v, want the owner's set of 8 untouched", row)
		}
	})
}

// TestPutWorkoutExercise checks I-02: a workout exercise joins only the owner's workout and exercise.
func TestPutWorkoutExercise(t *testing.T) {
	ctx := context.Background()
	countEntries := func(t *testing.T, f fixture) int64 {
		t.Helper()
		var n int64
		if err := f.db.Model(&model.WorkoutExercise{}).Count(&n).Error; err != nil {
			t.Fatalf("count workout exercises: %v", err)
		}
		return n
	}

	t.Run("rejects_exercise_of_another_user", func(t *testing.T) {
		f := setup(t)
		f.mustPutWorkout(t, f.owner, workoutID, started(startMs))
		_, _, err := f.svc.PutExercise(ctx, f.owner, enteredID, workoutsvc.ExercisePut{WorkoutID: workoutID, ExerciseID: f.othersPullUp})
		wantNotFound(t, err, "adding another user's exercise to the owner's workout")
		if n := countEntries(t, f); n != 0 {
			t.Errorf("%d workout exercises stored, want none for another user's exercise (I-02)", n)
		}
	})

	t.Run("rejects_workout_of_another_user", func(t *testing.T) {
		f := setup(t)
		const othersWorkout = "019a0f40-0000-7000-8000-000000000002"
		f.mustPutWorkout(t, f.other, othersWorkout, started(startMs))
		_, _, err := f.svc.PutExercise(ctx, f.owner, enteredID, workoutsvc.ExercisePut{WorkoutID: othersWorkout, ExerciseID: f.pullUp})
		wantNotFound(t, err, "adding the owner's exercise to another user's workout")
		if n := countEntries(t, f); n != 0 {
			t.Errorf("%d workout exercises stored, want none in another user's workout (I-02)", n)
		}
	})

	t.Run("rejects_an_unknown_workout", func(t *testing.T) {
		f := setup(t)
		_, _, err := f.svc.PutExercise(ctx, f.owner, enteredID, workoutsvc.ExercisePut{WorkoutID: workoutID, ExerciseID: f.pullUp})
		wantNotFound(t, err, "adding an exercise to a workout that was never put")
	})
}

func TestGetWorkout(t *testing.T) {
	ctx := context.Background()

	t.Run("local_date_in_its_own_zone_and_exercises_in_position_order", func(t *testing.T) {
		f := setup(t)
		// 2026-12-13T22:30Z is already the 14th in Istanbul (UTC+3) but still the 13th in UTC.
		const lateMs = 1797201000000
		f.mustPutWorkout(t, f.owner, workoutID, started(lateMs))
		f.mustPutExercise(t, f.owner, "019a0f41-0000-7000-8000-000000000003", workoutsvc.ExercisePut{WorkoutID: workoutID, ExerciseID: f.pullUp, Position: 1})
		f.mustPutExercise(t, f.owner, "019a0f41-0000-7000-8000-000000000002", workoutsvc.ExercisePut{WorkoutID: workoutID, ExerciseID: f.dip, Position: 1})
		f.mustPutExercise(t, f.owner, "019a0f41-0000-7000-8000-000000000009", workoutsvc.ExercisePut{WorkoutID: workoutID, ExerciseID: f.pullUp, Position: 0})
		w, err := f.svc.Get(ctx, f.owner, workoutID)
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		if w.LocalDate != "2026-12-14" {
			t.Errorf("local date %s, want 2026-12-14: a workout is dated in its own zone", w.LocalDate)
		}
		var order []string
		for _, e := range w.Exercises {
			order = append(order, e.ID[len(e.ID)-2:]+" "+e.ExerciseName)
		}
		want := []string{"09 Pull-up", "02 Bar dip", "03 Pull-up"}
		if len(order) != len(want) || order[0] != want[0] || order[1] != want[1] || order[2] != want[2] {
			t.Errorf("exercises in order %v, want %v: by position, ties by id", order, want)
		}
	})

	t.Run("sets_in_position_order_with_the_session_value", func(t *testing.T) {
		f := setup(t)
		entry := f.entryOf(t, f.pullUp)
		warmup := reps(entry, 0, 5)
		warmup.Kind = "warmup"
		f.mustPutSet(t, f.owner, "019a0f42-0000-7000-8000-000000000009", reps(entry, 2, 6))
		f.mustPutSet(t, f.owner, "019a0f42-0000-7000-8000-000000000003", reps(entry, 1, 7))
		f.mustPutSet(t, f.owner, "019a0f42-0000-7000-8000-000000000002", reps(entry, 1, 8))
		f.mustPutSet(t, f.owner, "019a0f42-0000-7000-8000-000000000001", warmup)
		w, err := f.svc.Get(ctx, f.owner, workoutID)
		if err != nil || len(w.Exercises) != 1 {
			t.Fatalf("get: %d exercises (err %v), want the Pull-up", len(w.Exercises), err)
		}
		var order []string
		for _, s := range w.Exercises[0].Sets {
			order = append(order, s.ID[len(s.ID)-2:])
		}
		if strings.Join(order, " ") != "01 02 03 09" {
			t.Errorf("sets in order %v, want 01 02 03 09: by position, ties by id", order)
		}
		// M-01 of a bilateral reps exercise: the reps of its work sets, 8 + 7 + 6; the warm-up does not count.
		if v := w.Exercises[0].SessionValue; v == nil || *v != 21 {
			t.Errorf("session value %v, want 21", v)
		}
	})

	t.Run("an_exercise_without_work_sets_has_no_session_value", func(t *testing.T) {
		f := setup(t)
		f.entryOf(t, f.pullUp)
		w, err := f.svc.Get(ctx, f.owner, workoutID)
		if err != nil || len(w.Exercises) != 1 || w.Exercises[0].SessionValue != nil || w.Exercises[0].Sets == nil {
			t.Errorf("an exercise with no sets answered %+v (err %v), want an empty set list and a null session value (M-01)", w.Exercises, err)
		}
	})

	t.Run("unknown_workout_is_not_found", func(t *testing.T) {
		f := setup(t)
		_, err := f.svc.Get(ctx, f.owner, workoutID)
		wantNotFound(t, err, "reading a workout that was never put")
	})
}

const setID = "019a0f42-0000-7000-8000-000000000001"

// reps is a work set of n reps on a bilateral exercise, logged now.
func reps(entryID string, position, n int) workoutsvc.SetPut {
	return workoutsvc.SetPut{
		WorkoutExerciseID: entryID, Position: position, Kind: "work", Reps: ptr(n), Side: "none", CompletedAtMs: ptr(int64(startMs)),
	}
}

// entryOf starts the owner's workout with exerciseID in it and returns the workout exercise id.
func (f fixture) entryOf(t *testing.T, exerciseID string) string {
	t.Helper()
	f.mustPutWorkout(t, f.owner, workoutID, started(startMs))
	f.mustPutExercise(t, f.owner, enteredID, workoutsvc.ExercisePut{WorkoutID: workoutID, ExerciseID: exerciseID})
	return enteredID
}

func (f fixture) mustPutSet(t *testing.T, userID, id string, p workoutsvc.SetPut) {
	t.Helper()
	if _, _, err := f.svc.PutSet(context.Background(), userID, id, p); err != nil {
		t.Fatalf("put set %s: %v", id, err)
	}
}

func (f fixture) storedSet(t *testing.T, id string) model.SetEntry {
	t.Helper()
	var s model.SetEntry
	if err := f.db.Where("id = ?", id).Take(&s).Error; err != nil {
		t.Fatalf("read set %s: %v", id, err)
	}
	return s
}

func (f fixture) countSets(t *testing.T) int64 {
	t.Helper()
	var n int64
	if err := f.db.Model(&model.SetEntry{}).Count(&n).Error; err != nil {
		t.Fatalf("count sets: %v", err)
	}
	return n
}

// wantFields checks a 400 validation_failed whose field errors are exactly want, as "field code" pairs.
func wantFields(t *testing.T, err error, want []string, rule string) {
	t.Helper()
	var e *apierr.Error
	if !errors.As(err, &e) || e.Code != "validation_failed" {
		t.Fatalf("gave %v, want 400 validation_failed: %s", err, rule)
	}
	got := []string{}
	for _, field := range e.Fields {
		got = append(got, field.Field+" "+field.Code)
	}
	if strings.Join(got, ", ") != strings.Join(want, ", ") {
		t.Errorf("field errors %v, want %v: %s", got, want, rule)
	}
}

// TestPutSet checks the rules between a set and its exercise (I-05 to I-08) and that a set joins only
// the owner's workout exercise (I-02).
func TestPutSet(t *testing.T) {
	ctx := context.Background()

	t.Run("side_must_match_laterality", func(t *testing.T) {
		f := setup(t)
		oneSided := f.entryOf(t, f.pistol)
		_, _, err := f.svc.PutSet(ctx, f.owner, setID, reps(oneSided, 0, 8))
		wantFields(t, err, []string{"side side_mismatch"}, "side none on a unilateral exercise (I-05)")
		var e *apierr.Error
		if errors.As(err, &e) && len(e.Fields) == 1 && e.Fields[0].Params["laterality"] != "unilateral" {
			t.Errorf("side_mismatch params %v, want laterality unilateral for the copy", e.Fields[0].Params)
		}
		each := reps(oneSided, 0, 8)
		each.Side = "each"
		f.mustPutSet(t, f.owner, setID, each)

		const both = "019a0f41-0000-7000-8000-000000000002"
		f.mustPutExercise(t, f.owner, both, workoutsvc.ExercisePut{WorkoutID: workoutID, ExerciseID: f.pullUp, Position: 1})
		left := reps(both, 0, 8)
		left.Side = "left"
		_, _, err = f.svc.PutSet(ctx, f.owner, "019a0f42-0000-7000-8000-000000000002", left)
		wantFields(t, err, []string{"side side_mismatch"}, "a side on a bilateral exercise (I-05)")
		if n := f.countSets(t); n != 1 {
			t.Errorf("%d sets stored, want only the each-side set", n)
		}
	})

	t.Run("reps_required_on_reps_exercise", func(t *testing.T) {
		f := setup(t)
		entry := f.entryOf(t, f.pullUp)
		timed := workoutsvc.SetPut{WorkoutExerciseID: entry, Kind: "work", DurationMs: ptr(int64(45000)), Side: "none"}
		_, _, err := f.svc.PutSet(ctx, f.owner, setID, timed)
		wantFields(t, err, []string{"duration_ms must_be_null", "reps required"}, "a reps exercise needs reps and no duration (I-06)")
		if n := f.countSets(t); n != 0 {
			t.Errorf("%d sets stored, want none", n)
		}
	})

	t.Run("time_exercise_requires_duration_and_no_reps", func(t *testing.T) {
		f := setup(t)
		_, _, err := f.svc.PutSet(ctx, f.owner, setID, reps(f.entryOf(t, f.plank), 0, 45))
		wantFields(t, err, []string{"duration_ms required", "reps must_be_null"}, "a timed exercise needs a duration and no reps (I-07)")
	})

	t.Run("external_load_required", func(t *testing.T) {
		f := setup(t)
		entry := f.entryOf(t, f.squat)
		_, _, err := f.svc.PutSet(ctx, f.owner, setID, reps(entry, 0, 5))
		wantFields(t, err, []string{"load_g required"}, "an external-load exercise needs a load (I-08)")
		loaded := reps(entry, 0, 5)
		loaded.LoadG = ptr(int64(60000))
		f.mustPutSet(t, f.owner, setID, loaded)
	})

	t.Run("rejects_workout_exercise_of_another_user", func(t *testing.T) {
		f := setup(t)
		const othersWorkout, othersEntry = "019a0f40-0000-7000-8000-000000000002", "019a0f41-0000-7000-8000-000000000002"
		f.mustPutWorkout(t, f.other, othersWorkout, started(startMs))
		f.mustPutExercise(t, f.other, othersEntry, workoutsvc.ExercisePut{WorkoutID: othersWorkout, ExerciseID: f.othersPullUp})
		_, _, err := f.svc.PutSet(ctx, f.owner, setID, reps(othersEntry, 0, 8))
		wantNotFound(t, err, "adding a set to another user's workout exercise")
		if n := f.countSets(t); n != 0 {
			t.Errorf("%d sets stored, want none in another user's workout exercise (I-02)", n)
		}
	})
}
