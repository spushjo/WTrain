package analytics

import "testing"

// Edge cases of 03-analytics.md, "M-08 Gaps and their effect".
func TestGapsEdges(t *testing.T) {
	t.Run("one_session_has_no_gap", func(t *testing.T) {
		if g := Gaps("pull-up", []Point{{Value: 30}}); len(g.Days) != 0 || len(g.Long) != 0 {
			t.Errorf("M-08 of one session = %+v, want no gap at all", g)
		}
	})
	t.Run("two_long_gaps_are_too_few_for_the_aggregate", func(t *testing.T) {
		got := GapEffect([]ExerciseGaps{
			Gaps("a", []Point{{Value: 10}, {LocalDate: Date{}.AddDays(14), Value: 12}}),
			Gaps("b", []Point{{Value: 20}, {LocalDate: Date{}.AddDays(20), Value: 15}}),
		})
		if len(got.Events) != 2 || got.AggregateShown || !near(got.MedianPctAfterLongGap, -2.5) || got.MedianPctAfterNormalGap != nil {
			t.Errorf("M-08 of +20%% and -25%% across 14- and 20-day gaps = %d events, shown %v, long %s, normal %s; "+
				"want 2 events (14 days counts as long), not shown (3 needed), long -2.5 and no normal gap",
				len(got.Events), got.AggregateShown, show(got.MedianPctAfterLongGap), show(got.MedianPctAfterNormalGap))
		}
	})
}

func TestGapsFromZero(t *testing.T) {
	t.Run("a_change_from_zero_has_no_percentage", func(t *testing.T) {
		g := Gaps("a", []Point{{Value: 0}, {LocalDate: Date{}.AddDays(14), Value: 5}, {LocalDate: Date{}.AddDays(15), Value: 6}})
		got := GapEffect([]ExerciseGaps{g})
		if len(g.Long) != 1 || g.Long[0].DeltaPct != nil || got.MedianPctAfterLongGap != nil || !near(got.MedianPctAfterNormalGap, 20) {
			t.Errorf("M-08 of 0 → 5 after 14 days, then 5 → 6 = %+v, long median %s, normal median %s; "+
				"want one long gap without a percentage, no long median and 20 for the normal pair",
				g.Long, show(got.MedianPctAfterLongGap), show(got.MedianPctAfterNormalGap))
		}
	})
}
