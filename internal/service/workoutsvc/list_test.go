package workoutsvc_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/spushjo/wtrain/internal/database/dbtest"
	"github.com/spushjo/wtrain/internal/service/exercisesvc"
	"github.com/spushjo/wtrain/internal/service/servicetest"
	"github.com/spushjo/wtrain/internal/service/workoutsvc"
)

// listReference is the part of tools/reference/expected/reference.json the history list is checked against.
type listReference struct {
	Fixture struct {
		Counts struct {
			Workouts int `json:"workouts"`
		} `json:"counts"`
	} `json:"fixture"`
	Analytics struct {
		Exercises map[string]struct {
			Dates    []string `json:"dates"`
			Values   []int64  `json:"values"`
			WorkSets []int    `json:"work_sets"`
		} `json:"exercises"`
	} `json:"analytics"`
}

func readListReference(t *testing.T) listReference {
	t.Helper()
	var ref listReference
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "tools", "reference", "expected", "reference.json"))
	if err == nil {
		err = json.Unmarshal(raw, &ref)
	}
	if err != nil {
		t.Fatalf("read reference.json: %v", err)
	}
	return ref
}

// seededList is a fresh owner with the history fixture seeded, and its exercise ids by fixture key.
func seededList(t *testing.T) (fixture, map[string]string) {
	t.Helper()
	db := dbtest.InitDB(t)
	c := &clock{now: time.UnixMilli(startMs).UTC()}
	f := fixture{svc: workoutsvc.New(db, c.Now), db: db, clock: c}
	f.owner = dbtest.CreateUser(t, db, "owner")
	keys := servicetest.SeedHistory(t, servicetest.Services{Exercises: exercisesvc.New(db, c.Now), Workouts: f.svc}, f.owner)
	return f, keys
}

func (f fixture) mustList(t *testing.T, userID string, filter workoutsvc.ListFilter) workoutsvc.Page {
	t.Helper()
	page, err := f.svc.List(t.Context(), userID, filter)
	if err != nil {
		t.Fatalf("list workouts %+v: %v", filter, err)
	}
	return page
}

func localDates(items []workoutsvc.Summary) []string {
	dates := make([]string, len(items))
	for i, w := range items {
		dates[i] = w.LocalDate
	}
	return dates
}

func listID(n int) string { return fmt.Sprintf("019b4000-0000-7000-8000-%012x", n) }

func TestListWorkouts(t *testing.T) {
	t.Run("keyset_cursor_is_stable", func(t *testing.T) {
		f := setup(t)
		for n := range 31 {
			f.mustPutWorkout(t, f.owner, listID(n), started(startMs-int64(31-n)*24*hourMs))
		}
		first := f.mustList(t, f.owner, workoutsvc.ListFilter{Limit: 30})
		if len(first.Items) != 30 || first.Next == nil {
			t.Fatalf("the first page of 31 workouts has %d items and next %v, want 30 and a cursor", len(first.Items), first.Next)
		}
		if first.Items[0].ID != listID(30) || first.Items[29].ID != listID(1) {
			t.Errorf("the first page runs %s to %s, want the newest (%s) to the 30th (%s)", first.Items[0].ID, first.Items[29].ID, listID(30), listID(1))
		}
		f.mustPutWorkout(t, f.owner, listID(99), started(startMs))
		second := f.mustList(t, f.owner, workoutsvc.ListFilter{Limit: 30, After: first.Next})
		if len(second.Items) != 1 || second.Items[0].ID != listID(0) || second.Next != nil {
			t.Errorf("the second page after a new workout is %v with next %v, want only the 31st (%s) and no cursor: "+
				"a workout added in between must not shift the pages", ids(second.Items), second.Next, listID(0))
		}
	})

	t.Run("same_start_breaks_ties_by_id", func(t *testing.T) {
		f := setup(t)
		for n := range 3 {
			f.mustPutWorkout(t, f.owner, listID(n), started(startMs-hourMs))
		}
		first := f.mustList(t, f.owner, workoutsvc.ListFilter{Limit: 2})
		second := f.mustList(t, f.owner, workoutsvc.ListFilter{Limit: 2, After: first.Next})
		got := append(ids(first.Items), ids(second.Items)...)
		if want := []string{listID(2), listID(1), listID(0)}; !slices.Equal(got, want) || second.Next != nil {
			t.Errorf("three workouts started at once page as %v (next %v), want %v: id breaks the tie, none twice or lost", got, second.Next, want)
		}
	})

	t.Run("fixture_filter_by_exercise_and_month", func(t *testing.T) {
		f, keys := seededList(t)
		ref := readListReference(t)
		page := f.mustList(t, f.owner, workoutsvc.ListFilter{Limit: 30, ExerciseID: keys["pull-up"], From: "2026-11-01", To: "2026-11-30"})
		var want []string
		for _, d := range ref.Analytics.Exercises["pull-up"].Dates {
			if strings.HasPrefix(d, "2026-11-") {
				want = append([]string{d}, want...)
			}
		}
		if got := localDates(page.Items); !slices.Equal(got, want) || page.Next != nil {
			t.Errorf("Pull-up in November lists %v (next %v), want the reference's %v newest first", got, page.Next, want)
		}
	})

	t.Run("fixture_lists_every_workout_with_its_totals", func(t *testing.T) {
		f, keys := seededList(t)
		ref := readListReference(t)
		page := f.mustList(t, f.owner, workoutsvc.ListFilter{Limit: 30})
		if len(page.Items) != ref.Fixture.Counts.Workouts || page.Next != nil {
			t.Fatalf("the fixture lists %d workouts (next %v), want all %d on one page", len(page.Items), page.Next, ref.Fixture.Counts.Workouts)
		}
		names := map[string]string{}
		for key, id := range keys {
			names[id] = key
		}
		got := map[string][]string{}
		for i := len(page.Items) - 1; i >= 0; i-- {
			for _, e := range page.Items[i].Exercises {
				key := names[e.ExerciseID]
				got[key] = append(got[key], fmt.Sprintf("%s %d in %d", page.Items[i].LocalDate, deref(e.SessionValue), e.WorkSets))
			}
		}
		for key, ex := range ref.Analytics.Exercises {
			var want []string
			for i, d := range ex.Dates {
				want = append(want, fmt.Sprintf("%s %d in %d", d, ex.Values[i], ex.WorkSets[i]))
			}
			if !slices.Equal(got[key], want) {
				t.Errorf("%s's rows read %v, want the reference's dates, totals and work sets %v", key, got[key], want)
			}
		}
	})

	t.Run("a_local_date_is_the_workouts_own_zone", func(t *testing.T) {
		f := setup(t)
		// 23:30 on Oct 30 in Lisbon is already Oct 31 in Istanbul.
		lisbon := time.Date(2026, 10, 30, 22, 30, 0, 0, time.UTC).UnixMilli()
		f.mustPutWorkout(t, f.owner, listID(1), workoutsvc.Put{StartedAtMs: lisbon, TimeZone: "Europe/Lisbon"})
		f.mustPutWorkout(t, f.owner, listID(2), workoutsvc.Put{StartedAtMs: lisbon, TimeZone: istanbul})
		page := f.mustList(t, f.owner, workoutsvc.ListFilter{Limit: 30, From: "2026-10-01", To: "2026-10-30"})
		if got := ids(page.Items); !slices.Equal(got, []string{listID(1)}) {
			t.Errorf("October up to the 30th lists %v, want only the Lisbon workout (%s): the Istanbul one is on Oct 31 there", got, listID(1))
		}
		page = f.mustList(t, f.owner, workoutsvc.ListFilter{Limit: 30, From: "2026-10-31"})
		if got := ids(page.Items); !slices.Equal(got, []string{listID(2)}) {
			t.Errorf("from Oct 31 lists %v, want only the Istanbul workout (%s)", got, listID(2))
		}
	})

	t.Run("a_filtered_page_still_fills_to_the_limit", func(t *testing.T) {
		f := setup(t)
		for n := range 5 {
			f.mustPutWorkout(t, f.owner, listID(n), started(startMs-int64(5-n)*24*hourMs))
			if n%2 == 0 {
				f.mustPutExercise(t, f.owner, listID(100+n), workoutsvc.ExercisePut{WorkoutID: listID(n), ExerciseID: f.pullUp})
			}
		}
		first := f.mustList(t, f.owner, workoutsvc.ListFilter{Limit: 2, ExerciseID: f.pullUp})
		second := f.mustList(t, f.owner, workoutsvc.ListFilter{Limit: 2, ExerciseID: f.pullUp, After: first.Next})
		if got := ids(first.Items); !slices.Equal(got, []string{listID(4), listID(2)}) || first.Next == nil {
			t.Errorf("the first Pull-up page is %v (next %v), want %s and %s and a cursor: workouts without it are skipped, not counted",
				got, first.Next, listID(4), listID(2))
		}
		if got := ids(second.Items); !slices.Equal(got, []string{listID(0)}) || second.Next != nil {
			t.Errorf("the second Pull-up page is %v (next %v), want only %s and no cursor", got, second.Next, listID(0))
		}
	})

	t.Run("another_users_workouts_are_not_listed", func(t *testing.T) {
		f := setup(t)
		f.mustPutWorkout(t, f.other, listID(1), started(startMs))
		f.mustPutExercise(t, f.other, listID(101), workoutsvc.ExercisePut{WorkoutID: listID(1), ExerciseID: f.othersPullUp})
		for _, filter := range []workoutsvc.ListFilter{{Limit: 30}, {Limit: 30, ExerciseID: f.othersPullUp}} {
			if page := f.mustList(t, f.owner, filter); len(page.Items) != 0 {
				t.Errorf("the owner's list %+v shows %v, want none of another user's workouts (I-01)", filter, ids(page.Items))
			}
		}
	})

	t.Run("an_empty_history_is_an_empty_page", func(t *testing.T) {
		f := setup(t)
		page := f.mustList(t, f.owner, workoutsvc.ListFilter{Limit: 30})
		if page.Items == nil || len(page.Items) != 0 || page.Next != nil {
			t.Errorf("no workouts lists %#v with next %v, want an empty, non-nil list and no cursor", page.Items, page.Next)
		}
	})

	t.Run("summary_carries_the_workout_fields", func(t *testing.T) {
		f := setup(t)
		ended := startMs + hourMs
		f.mustPutWorkout(t, f.owner, workoutID, workoutsvc.Put{StartedAtMs: startMs, TimeZone: istanbul, EndedAtMs: &ended})
		f.mustPutExercise(t, f.owner, listID(201), workoutsvc.ExercisePut{WorkoutID: workoutID, ExerciseID: f.dip, Position: 1})
		f.mustPutExercise(t, f.owner, listID(200), workoutsvc.ExercisePut{WorkoutID: workoutID, ExerciseID: f.pullUp, Position: 0})
		page := f.mustList(t, f.owner, workoutsvc.ListFilter{Limit: 30})
		if len(page.Items) != 1 {
			t.Fatalf("listed %d workouts, want 1", len(page.Items))
		}
		w := page.Items[0]
		want := []workoutsvc.SummaryExercise{{ExerciseID: f.pullUp, Name: pullUpName}, {ExerciseID: f.dip, Name: "Bar dip"}}
		if w.ID != workoutID || w.StartedAtMs != startMs || w.TimeZone != istanbul || w.EndedAtMs == nil || *w.EndedAtMs != ended ||
			w.LocalDate != "2026-12-13" || !reflect.DeepEqual(w.Exercises, want) {
			t.Errorf("listed %+v, want the workout of 2026-12-13 in Istanbul with Pull-up then Bar dip, no values and no work sets", w)
		}
	})
}

func ids(items []workoutsvc.Summary) []string {
	out := make([]string, len(items))
	for i, w := range items {
		out[i] = w.ID
	}
	return out
}

func deref(v *int64) int64 {
	if v == nil {
		return -1
	}
	return *v
}
