package analyticssvc_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/spushjo/wtrain/internal/database/dbtest"
	"github.com/spushjo/wtrain/internal/service/analyticssvc"
	"github.com/spushjo/wtrain/internal/service/exercisesvc"
	"github.com/spushjo/wtrain/internal/service/servicetest"
	"github.com/spushjo/wtrain/internal/service/workoutsvc"
)

// summaryReference is the part of tools/reference/expected/reference.json M-10 is checked against.
type summaryReference struct {
	Analytics struct {
		Exercises map[string]struct {
			Last struct {
				Value int64 `json:"value"`
			} `json:"last"`
			CurrentPR struct {
				Value int64 `json:"value"`
			} `json:"current_pr"`
			LastVsPrevious struct {
				Previous   int64 `json:"previous"`
				Last       int64 `json:"last"`
				Delta      int64 `json:"delta"`
				LastIsPR   bool  `json:"last_is_pr"`
				PreviousPR int64 `json:"previous_pr"`
			} `json:"last_vs_previous"`
		} `json:"exercises"`
	} `json:"analytics"`
}

// summaryFixture is the history fixture seeded for an owner, with the services that wrote it.
type summaryFixture struct {
	owner     string
	ids       map[string]string // exercise ids by fixture key
	ref       summaryReference
	svc       *analyticssvc.Service
	exercises *exercisesvc.Service
	workouts  *workoutsvc.Service
	now       time.Time
}

func seedSummaryFixture(t *testing.T) summaryFixture {
	t.Helper()
	f := summaryFixture{now: time.UnixMilli(1797150000000).UTC()}
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "tools", "reference", "expected", "reference.json"))
	if err == nil {
		err = json.Unmarshal(raw, &f.ref)
	}
	if err != nil {
		t.Fatalf("read reference.json: %v", err)
	}
	db := dbtest.InitDB(t)
	clock := func() time.Time { return f.now }
	f.owner = dbtest.CreateUser(t, db, "owner")
	f.svc, f.exercises, f.workouts = analyticssvc.New(db, clock), exercisesvc.New(db, clock), workoutsvc.New(db, clock)
	f.ids = servicetest.SeedHistory(t, servicetest.Services{Exercises: f.exercises, Workouts: f.workouts}, f.owner)
	return f
}

// logWorkout writes a finished workout of one exercise with the given work sets of reps, started at startedAtMs.
func (f summaryFixture) logWorkout(t *testing.T, n int, exerciseID string, startedAtMs int64, reps ...int) string {
	t.Helper()
	ctx := t.Context()
	workoutID, entryID := testID(0x40, n), testID(0x41, n)
	ended := startedAtMs + 30*60*1000
	if _, _, err := f.workouts.PutWorkout(ctx, f.owner, workoutID, workoutsvc.Put{StartedAtMs: startedAtMs, TimeZone: "Europe/Istanbul", EndedAtMs: &ended}); err != nil {
		t.Fatalf("put workout: %v", err)
	}
	if _, _, err := f.workouts.PutExercise(ctx, f.owner, entryID, workoutsvc.ExercisePut{WorkoutID: workoutID, ExerciseID: exerciseID}); err != nil {
		t.Fatalf("put workout exercise: %v", err)
	}
	for i, r := range reps {
		set := workoutsvc.SetPut{WorkoutExerciseID: entryID, Position: i, Kind: "work", Reps: new(r), Side: "none"}
		if _, _, err := f.workouts.PutSet(ctx, f.owner, testID(0x42, n*100+i), set); err != nil {
			t.Fatalf("put set %d: %v", i, err)
		}
	}
	return workoutID
}

func testID(kind, n int) string { return fmt.Sprintf("019b%02x00-0000-7000-8000-%012x", kind, n) }

func TestWorkoutSummary(t *testing.T) {
	t.Run("pull_up_40_after_39", func(t *testing.T) {
		f := seedSummaryFixture(t)
		pullUp := f.ref.Analytics.Exercises["pull-up"]
		id := f.logWorkout(t, 1, f.ids["pull-up"], f.now.UnixMilli()-3600*1000, 8, 8, 8, 8, 8)
		s, err := f.svc.WorkoutSummary(t.Context(), f.owner, id)
		if err != nil {
			t.Fatalf("summary of the finished Pull-up workout: %v", err)
		}
		if len(s.Items) != 1 {
			t.Fatalf("the summary has %d items, want 1 for the workout's one exercise", len(s.Items))
		}
		got := s.Items[0]
		if got.ExerciseID != f.ids["pull-up"] || got.Name != "Pull-up" {
			t.Errorf("the item is exercise %s %q, want the Pull-up", got.ExerciseID, got.Name)
		}
		// 40 and +1 are the criterion's; 39 is the fixture's last Pull-up and its current PR.
		if pullUp.Last.Value != 39 || pullUp.CurrentPR.Value != 39 {
			t.Fatalf("reference.json has Pull-up's last %d and best %d; the criterion is written for 39 and 39", pullUp.Last.Value, pullUp.CurrentPR.Value)
		}
		want := analyticssvc.SummaryItem{
			ExerciseID: f.ids["pull-up"], Name: "Pull-up",
			Value: new(int64(40)), PreviousValue: new(pullUp.Last.Value), Delta: new(int64(1)), PreviousBest: new(pullUp.CurrentPR.Value), IsPR: true,
		}
		if !sameItem(got, want) {
			t.Errorf("8, 8, 8, 8, 8 after the fixture reads %s, want %s: 40 beats the last session and the best, 39", show(got), show(want))
		}
	})

	t.Run("fixture_last_sessions_match_reference", func(t *testing.T) {
		f := seedSummaryFixture(t)
		for key, id := range f.ids {
			p, err := f.svc.Exercise(t.Context(), f.owner, id, nil)
			if err != nil || len(p.Points) == 0 {
				t.Fatalf("progress of %s: %d points (err %v)", key, len(p.Points), err)
			}
			s, err := f.svc.WorkoutSummary(t.Context(), f.owner, p.Points[len(p.Points)-1].WorkoutID)
			if err != nil {
				t.Fatalf("summary of %s's last workout: %v", key, err)
			}
			w := f.ref.Analytics.Exercises[key].LastVsPrevious
			want := analyticssvc.SummaryItem{
				ExerciseID: id, Value: new(w.Last), PreviousValue: new(w.Previous), Delta: new(w.Delta), PreviousBest: new(w.PreviousPR), IsPR: w.LastIsPR,
			}
			found := false
			for _, item := range s.Items {
				if item.ExerciseID == id {
					found = true
					want.Name = item.Name
					if !sameItem(item, want) {
						t.Errorf("%s's last session reads %s, want reference last_vs_previous %s", key, show(item), show(want))
					}
				}
			}
			if !found {
				t.Errorf("the summary of %s's last workout has no %s item: %+v", key, key, s.Items)
			}
		}
	})

	t.Run("first_session_has_no_previous", func(t *testing.T) {
		f := seedSummaryFixture(t)
		ring, err := f.exercises.Create(t.Context(), f.owner, exercisesvc.Create{Name: "Ring row", Laterality: "bilateral", Measure: "reps", LoadMode: "bodyweight"})
		if err != nil {
			t.Fatalf("create Ring row: %v", err)
		}
		id := f.logWorkout(t, 2, ring.ID, f.now.UnixMilli()-3600*1000, 10, 10, 9)
		s, err := f.svc.WorkoutSummary(t.Context(), f.owner, id)
		if err != nil || len(s.Items) != 1 {
			t.Fatalf("summary of a first Ring row: %+v (err %v)", s.Items, err)
		}
		want := analyticssvc.SummaryItem{ExerciseID: ring.ID, Name: "Ring row", Value: new(int64(29))}
		if !sameItem(s.Items[0], want) {
			t.Errorf("a first session reads %s, want %s: no previous value, change or best, and the baseline is no PR", show(s.Items[0]), show(want))
		}
	})

	t.Run("an_exercise_without_work_sets_has_no_value", func(t *testing.T) {
		f := seedSummaryFixture(t)
		id := f.logWorkout(t, 3, f.ids["pull-up"], f.now.UnixMilli()-3600*1000)
		s, err := f.svc.WorkoutSummary(t.Context(), f.owner, id)
		if err != nil || len(s.Items) != 1 {
			t.Fatalf("summary of a Pull-up with no sets: %+v (err %v)", s.Items, err)
		}
		want := analyticssvc.SummaryItem{ExerciseID: f.ids["pull-up"], Name: "Pull-up"}
		if !sameItem(s.Items[0], want) {
			t.Errorf("a session without work sets reads %s, want %s: M-01 is undefined, so nothing is compared", show(s.Items[0]), show(want))
		}
	})

	t.Run("items_follow_the_workout_order", func(t *testing.T) {
		f := seedSummaryFixture(t)
		ctx := t.Context()
		workoutID := testID(0x40, 4)
		if _, _, err := f.workouts.PutWorkout(ctx, f.owner, workoutID, workoutsvc.Put{StartedAtMs: f.now.UnixMilli() - 3600*1000, TimeZone: "UTC"}); err != nil {
			t.Fatalf("put workout: %v", err)
		}
		// Plank first: by name and by creation, Bar dip would come first.
		for i, key := range []string{"plank", "bar-dip"} {
			put := workoutsvc.ExercisePut{WorkoutID: workoutID, ExerciseID: f.ids[key], Position: i}
			if _, _, err := f.workouts.PutExercise(ctx, f.owner, testID(0x41, 10+i), put); err != nil {
				t.Fatalf("put %s: %v", key, err)
			}
		}
		s, err := f.svc.WorkoutSummary(ctx, f.owner, workoutID)
		if err != nil {
			t.Fatalf("summary: %v", err)
		}
		var got []string
		for _, item := range s.Items {
			got = append(got, item.Name)
		}
		if len(got) != 2 || got[0] != "Plank" || got[1] != "Bar dip" {
			t.Errorf("a workout of Plank then Bar dip has items %v, want [Plank Bar dip], its position order", got)
		}
	})
}

func sameItem(a, b analyticssvc.SummaryItem) bool {
	eq := func(x, y *int64) bool { return (x == nil) == (y == nil) && (x == nil || *x == *y) }
	return a.ExerciseID == b.ExerciseID && a.Name == b.Name && eq(a.Value, b.Value) && eq(a.PreviousValue, b.PreviousValue) &&
		eq(a.Delta, b.Delta) && eq(a.PreviousBest, b.PreviousBest) && a.IsPR == b.IsPR
}

func show(i analyticssvc.SummaryItem) string {
	n := func(p *int64) any {
		if p == nil {
			return "null"
		}
		return *p
	}
	b, _ := json.Marshal(map[string]any{
		"name": i.Name, "value": n(i.Value), "previous_value": n(i.PreviousValue), "delta": n(i.Delta), "previous_best": n(i.PreviousBest), "is_pr": i.IsPR,
	})
	return string(b)
}
