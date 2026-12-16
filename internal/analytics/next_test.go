package analytics

import (
	"slices"
	"strconv"
	"testing"
)

// Rules of 03-analytics.md, "NS-1 Which exercise next" and "NS-2 Target for the next session".

// valued is a session with a value on day (counted from the zero date) of a workout started at startedAtMS.
func valued(day int, startedAtMS, value int64) Session {
	return Session{ID: strconv.FormatInt(startedAtMS, 10), StartedAtMS: startedAtMS, LocalDate: Date{}.AddDays(day), Value: value, Defined: true}
}

func rankedIDs(ranking []Ranked) []string {
	var ids []string
	for _, r := range ranking {
		ids = append(ids, r.Exercise.ID)
	}
	return ids
}

func TestPickNextExercise(t *testing.T) {
	asOf := Date{}.AddDays(10)
	t.Run("same_workout_ties_break_by_name_key", func(t *testing.T) {
		plank := Exercise{ID: "e1", NameKey: "plank"}
		pistol := Exercise{ID: "e2", NameKey: "pistol squat"}
		h := History{Exercises: []Exercise{plank, pistol}, Sessions: map[string][]Session{
			"e1": {valued(6, 600, 160)},
			"e2": {valued(6, 600, 22)},
		}}
		if got, _ := PickNextExercise(h, asOf); !slices.Equal(rankedIDs(got), []string{"e2", "e1"}) {
			t.Errorf("NS-1 with plank (e1) and pistol squat (e2) last trained in one workout ranks %v, want pistol squat first by name_key", rankedIDs(got))
		}
	})
	t.Run("same_day_ties_break_by_the_earlier_start", func(t *testing.T) {
		a := Exercise{ID: "a", NameKey: "a"}
		b := Exercise{ID: "b", NameKey: "b"}
		h := History{Exercises: []Exercise{a, b}, Sessions: map[string][]Session{
			"a": {valued(6, 900, 10)},
			"b": {valued(6, 600, 10)},
		}}
		if got, _ := PickNextExercise(h, asOf); !slices.Equal(rankedIDs(got), []string{"b", "a"}) {
			t.Errorf("NS-1 with a and b on the same day, b's workout started first, ranks %v; want b first, its rest is longer", rankedIDs(got))
		}
	})
	t.Run("never_trained_is_listed_after_by_name_key_and_never_ranked", func(t *testing.T) {
		h := History{Exercises: []Exercise{{ID: "z", NameKey: "z"}, {ID: "a", NameKey: "a"}, {ID: "y", NameKey: "y"}}, Sessions: map[string][]Session{
			"a": {valued(9, 900, 10)},
		}}
		ranking, notTrained := PickNextExercise(h, asOf)
		if !slices.Equal(rankedIDs(ranking), []string{"a"}) || !slices.Equal(exerciseIDs(notTrained), []string{"y", "z"}) {
			t.Errorf("NS-1 with only a trained ranks %v and lists %v as not trained yet; want a alone ranked, then y and z by name_key", rankedIDs(ranking), exerciseIDs(notTrained))
		}
	})
	t.Run("archived_is_left_out", func(t *testing.T) {
		h := History{Exercises: []Exercise{{ID: "old", NameKey: "old", Archived: true}, {ID: "gone", NameKey: "gone", Archived: true}, {ID: "a", NameKey: "a"}}, Sessions: map[string][]Session{
			"old": {valued(1, 100, 10)},
			"a":   {valued(9, 900, 10)},
		}}
		if ranking, notTrained := PickNextExercise(h, asOf); !slices.Equal(rankedIDs(ranking), []string{"a"}) || len(notTrained) != 0 {
			t.Errorf("NS-1 with old and gone archived ranks %v, not trained yet %v; want only a: archived exercises are never suggested or listed", rankedIDs(ranking), exerciseIDs(notTrained))
		}
	})
	t.Run("a_session_without_a_value_does_not_count", func(t *testing.T) {
		empty := Session{ID: "empty", StartedAtMS: 1000, LocalDate: Date{}.AddDays(10)}
		h := History{Exercises: []Exercise{{ID: "a", NameKey: "a"}, {ID: "b", NameKey: "b"}, {ID: "c", NameKey: "c"}}, Sessions: map[string][]Session{
			"a": {valued(2, 200, 10), empty},
			"b": {valued(5, 500, 10)},
			"c": {empty},
		}}
		ranking, notTrained := PickNextExercise(h, asOf)
		if !slices.Equal(rankedIDs(ranking), []string{"a", "b"}) || ranking[0].DaysSince != 8 || !slices.Equal(exerciseIDs(notTrained), []string{"c"}) {
			t.Errorf("NS-1 where a's and c's latest sessions have no value ranks %v (first %+v), not trained yet %v; want a at 8 days, b, then c not trained yet, as M-04 counts",
				rankedIDs(ranking), ranking[0], exerciseIDs(notTrained))
		}
	})
}

func exerciseIDs(exercises []Exercise) []string {
	var ids []string
	for _, e := range exercises {
		ids = append(ids, e.ID)
	}
	return ids
}

func TestNextSessionEdges(t *testing.T) {
	t.Run("nothing_trained_suggests_nothing", func(t *testing.T) {
		h := History{Exercises: []Exercise{{ID: "a", NameKey: "a", DefaultSets: 5}}, Sessions: map[string][]Session{}}
		got, ok := NextSession(h, Date{})
		if ok || len(got.NotTrainedYet) != 1 || got.NotTrainedYet[0].ID != "a" {
			t.Errorf("next session with no exercise trained = %+v (suggested %v); want no suggestion and a listed as not trained yet", got, ok)
		}
	})
}

func TestNextTarget(t *testing.T) {
	pullUp := Exercise{ID: "pull-up", Measure: MeasureReps, DefaultSets: 5}
	values := func(vs ...int64) []Point {
		var ps []Point
		for _, v := range vs {
			ps = append(ps, Point{Value: v})
		}
		return ps
	}
	cases := []struct {
		name      string
		ex        Exercise
		points    []Point
		daysSince int
		want      Target
		failure   string
	}{
		{
			name: "time_step_is_five_seconds", ex: Exercise{ID: "plank", Measure: MeasureTime, DefaultSets: 3},
			points: values(150, 160), daysSince: 4,
			want:    Target{Total: 165, PerSet: []int64{55, 55, 55}, Reason: ReasonLastPlusOne},
			failure: "a timed exercise progresses by 5 s, not by 1",
		},
		{
			name: "reentry_after_long_gap", ex: pullUp,
			points: values(45, 40), daysSince: LongGapDays,
			want:    Target{Total: 40, PerSet: []int64{8, 8, 8, 8, 8}, Reason: ReasonReentry},
			failure: "after 14 days the target repeats the last total, even below the best of the last 3",
		},
		{
			name: "best_of_last3_above_last_plus_one", ex: pullUp,
			points: values(60, 40, 45, 39), daysSince: 3,
			want:    Target{Total: 45, PerSet: []int64{9, 9, 9, 9, 9}, Reason: ReasonBestOfLast3},
			failure: "the target is never below the best of the last 3 sessions, and a best 4 sessions ago does not count",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := NextTarget(c.ex, c.points, c.daysSince)
			if !ok || got.Total != c.want.Total || !slices.Equal(got.PerSet, c.want.PerSet) || got.Reason != c.want.Reason {
				t.Errorf("NS-2 for %s after %v, %d days since: %d as %v, %s (defined %v); want %d as %v, %s: %s",
					c.ex.ID, c.points, c.daysSince, got.Total, got.PerSet, got.Reason, ok, c.want.Total, c.want.PerSet, c.want.Reason, c.failure)
			}
		})
	}
}

func TestSplitTarget(t *testing.T) {
	t.Run("extra_reps_go_first", func(t *testing.T) {
		if got := SplitTarget(23, 3); !slices.Equal(got, []int64{8, 8, 7}) {
			t.Errorf("23 reps over 3 sets split as %v, want [8 8 7]: the sets add up to the target and the extra reps go to the first sets", got)
		}
	})
}
