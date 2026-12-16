package analytics

import "testing"

// Edge cases of 03-analytics.md, "M-04 Days since last trained" and "M-10 Session versus last time".
func TestSessionVersusLastEdges(t *testing.T) {
	t.Run("the_first_session_has_nothing_to_compare_and_is_no_PR", func(t *testing.T) {
		got := SessionVersusLast([]Point{{Value: 30}, {Value: 31}}, 0)
		if got != (Comparison{Value: 30}) {
			t.Errorf("M-10 for a first session = %+v, want only its value 30: the baseline is never celebrated", got)
		}
	})
}

func TestDaysSinceEdges(t *testing.T) {
	t.Run("an_exercise_never_trained_has_no_days_since", func(t *testing.T) {
		if got, ok := DaysSince(nil, Date{}); ok {
			t.Errorf("M-04 without sessions = %d, want none: the screen says not trained yet", got)
		}
	})
}
