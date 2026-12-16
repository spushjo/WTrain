package analytics

import "testing"

// Edge cases of 03-analytics.md, "M-09 Rotation adherence".
func TestRotationEdges(t *testing.T) {
	a := Exercise{ID: "a", NameKey: "a"}
	b := Exercise{ID: "b", NameKey: "b"}
	trained := func(ids ...string) []WorkoutDay {
		var ws []WorkoutDay
		for i, id := range ids {
			ws = append(ws, WorkoutDay{ID: id, StartedAtMS: int64(i), ExerciseIDs: []string{id}})
		}
		return ws
	}
	t.Run("an_exercise_never_trained_keeps_every_workout_ineligible", func(t *testing.T) {
		if got := Rotation([]Exercise{a, b}, trained("a", "a", "a")); got.Shown || len(got.Checks) != 0 || got.AdherencePct != 0 {
			t.Errorf("M-09 while b was never trained = %+v, want no eligible workout, not shown and 0%%", got)
		}
	})
	t.Run("an_archived_exercise_is_not_waited_for", func(t *testing.T) {
		archived := Exercise{ID: "c", NameKey: "c", Archived: true}
		got := Rotation([]Exercise{a, b, archived}, trained("a", "b", "a"))
		if len(got.Checks) != 1 || got.Checks[0].LeastRecent != "a" || got.Followed != 1 || got.AdherencePct != 100 {
			t.Errorf("M-09 of a, b, a with c archived = %+v; want the third workout eligible, a least recent and followed, 100%%", got)
		}
	})
	t.Run("with_every_exercise_archived_no_workout_is_eligible", func(t *testing.T) {
		a.Archived = true
		if got := Rotation([]Exercise{a}, trained("a", "a")); len(got.Checks) != 0 {
			t.Errorf("M-09 with no active exercise = %+v, want no eligible workout: there is nothing to rotate", got)
		}
	})
}
