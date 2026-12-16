package analytics

import (
	"testing"
	"time"
)

// Edge cases of 03-analytics.md, "M-05 Volume" and "M-06 Consistency".

// day is a calendar date in 2026 as analytics input, with a workout on it at noon UTC.
func day(month time.Month, d int) (Date, Workout) {
	ms := time.Date(2026, month, d, 12, 0, 0, 0, time.UTC).UnixMilli()
	date, _ := LocalDate(ms, "UTC")
	return date, Workout{ID: date.String(), StartedAtMS: ms, TimeZone: "UTC"}
}

func historyOf(t *testing.T, workouts ...Workout) History {
	t.Helper()
	h, err := BuildHistory(nil, workouts)
	if err != nil {
		t.Fatalf("building the history: %v", err)
	}
	return h
}

func TestWeeklyEdges(t *testing.T) {
	t.Run("weeks_end_with_the_as_of_week", func(t *testing.T) {
		_, monday := day(time.January, 5)
		asOf, _ := day(time.January, 14)
		_, later := day(time.January, 20)
		got := Weekly(historyOf(t, monday, later), asOf)
		if len(got) != 2 || got[0].Monday.String() != "2026-01-05" || got[0].Workouts != 1 || got[1].Workouts != 0 {
			t.Errorf("M-05 as of Wednesday 2026-01-14 = %+v; want the weeks of 2026-01-05 (1 workout) and 2026-01-12 (0), "+
				"the workout of 2026-01-20 being after as-of", got)
		}
	})
}

func TestWeeklyStart(t *testing.T) {
	t.Run("as_of_before_the_first_workout_has_no_weeks", func(t *testing.T) {
		asOf, _ := day(time.January, 2)
		_, w := day(time.January, 14)
		if got := Weekly(historyOf(t, w), asOf); len(got) != 0 {
			t.Errorf("M-05 as of 2026-01-02 with the first workout on 2026-01-14 = %+v, want no week", got)
		}
	})
	t.Run("weeks_start_at_the_earliest_local_date", func(t *testing.T) {
		// Started later, but dated a day earlier in its own zone: Monday 2026-01-12 in Istanbul, then Sunday 2026-01-11 in New York.
		istanbul := Workout{ID: "a", StartedAtMS: time.Date(2026, time.January, 11, 22, 30, 0, 0, time.UTC).UnixMilli(), TimeZone: "Europe/Istanbul"}
		newYork := Workout{ID: "b", StartedAtMS: time.Date(2026, time.January, 12, 1, 0, 0, 0, time.UTC).UnixMilli(), TimeZone: "America/New_York"}
		asOf, _ := day(time.January, 14)
		got := Weekly(historyOf(t, istanbul, newYork), asOf)
		if len(got) != 2 || got[0].Monday.String() != "2026-01-05" || got[0].Workouts != 1 || got[1].Workouts != 1 {
			t.Errorf("M-05 of workouts dated 2026-01-12 and, started later, 2026-01-11 = %+v; want the weeks of 2026-01-05 and 2026-01-12 with one workout each", got)
		}
	})
}

func TestConsistencyEdges(t *testing.T) {
	_, first := day(time.January, 5)
	for _, tc := range []struct {
		name                             string
		asOf                             Date
		wantAll, wantLast4, wantPrevious bool
	}{
		{"no_complete_week_gives_no_rate_at_all", must(day(time.January, 7)), false, false, false},
		{"three_complete_weeks_give_no_last_4_rate", must(day(time.January, 26)), true, false, false},
		{"five_complete_weeks_give_a_rate_but_no_comparison", must(day(time.February, 9)), true, true, false},
		{"eight_complete_weeks_give_the_comparison", must(day(time.March, 2)), true, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := historyOf(t, first)
			got := Consistency(Weekly(h, tc.asOf), h.Workouts, tc.asOf)
			if (got.AllCompleteWeeksPerWeek != nil) != tc.wantAll || (got.Last4PerWeek != nil) != tc.wantLast4 || (got.Prev4PerWeek != nil) != tc.wantPrevious {
				t.Errorf("M-06 as of %s after a first workout on 2026-01-05: all weeks %s, last 4 %s, previous 4 %s; "+
					"want an overall rate %v, a last-4 rate %v and a comparison %v (1, 4 and 8 complete weeks needed)",
					tc.asOf, show(got.AllCompleteWeeksPerWeek), show(got.Last4PerWeek), show(got.Prev4PerWeek), tc.wantAll, tc.wantLast4, tc.wantPrevious)
			}
		})
	}
	t.Run("one_workout_has_no_gap_between_workouts", func(t *testing.T) {
		asOf := must(day(time.March, 2))
		h := historyOf(t, first)
		if got := Consistency(Weekly(h, asOf), h.Workouts, asOf); got.MedianGapDays != nil || got.LongestGap != nil {
			t.Errorf("M-06 of one workout: median gap %s, longest %+v; want neither", show(got.MedianGapDays), got.LongestGap)
		}
	})
}

func must(d Date, _ Workout) Date { return d }
