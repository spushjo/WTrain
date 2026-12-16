package analytics

import "testing"

// Edge cases of 03-analytics.md, "M-03 Trend and rate of progression".
func TestTrendEdges(t *testing.T) {
	// One rep more every 7 days: every pairwise slope is exactly 1 a week.
	weekly := func(n int) []Point {
		var ps []Point
		for i := range n {
			ps = append(ps, Point{LocalDate: Date{}.AddDays(7 * i), Value: int64(10 + i)})
		}
		return ps
	}
	t.Run("six_sessions_over_five_weeks_are_tentative", func(t *testing.T) {
		got := Trend(weekly(6))
		if got.Reliability != Tentative || got.Pairs != 15 || !near(got.SlopePerWeek, 1) || !near(got.P25PerWeek, 1) ||
			!near(got.P75PerWeek, 1) || !near(got.RelativePctPerWeek, 8) {
			t.Errorf("M-03 of +1 a week over 6 sessions = %+v (slope %s, P25 %s, P75 %s, relative %s), want tentative, 15 pairs, 1, 1, 1 and 8%% (1 / median 12.5)",
				got, show(got.SlopePerWeek), show(got.P25PerWeek), show(got.P75PerWeek), show(got.RelativePctPerWeek))
		}
	})
	t.Run("two_sessions_on_one_date_contribute_no_slope", func(t *testing.T) {
		ps := append(weekly(6), Point{LocalDate: Date{}.AddDays(35), Value: 15})
		if got := Trend(ps); got.Pairs != 20 || !near(got.SlopePerWeek, 1) {
			t.Errorf("M-03 with a second session on day 35 = %d pairs, slope %s; want 20 pairs (21 less the same-day pair) and slope 1", got.Pairs, show(got.SlopePerWeek))
		}
	})
	for _, tc := range []struct {
		name   string
		points []Point
	}{
		{"five_sessions_are_too_few", weekly(5)},
		{"six_sessions_within_twenty_days_are_too_short", []Point{
			{Value: 10},
			{LocalDate: Date{}.AddDays(4), Value: 11},
			{LocalDate: Date{}.AddDays(8), Value: 12},
			{LocalDate: Date{}.AddDays(12), Value: 13},
			{LocalDate: Date{}.AddDays(16), Value: 14},
			{LocalDate: Date{}.AddDays(20), Value: 15},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := Trend(tc.points); got.Reliability != Insufficient || got.SlopePerWeek != nil {
				t.Errorf("M-03 = %s with slope %s, want insufficient and no slope: the trend needs 6 sessions over 21 days", got.Reliability, show(got.SlopePerWeek))
			}
		})
	}
	t.Run("a_constant_series_of_zero_has_trend_zero_and_no_relative_rate", func(t *testing.T) {
		ps := weekly(6)
		for i := range ps {
			ps[i].Value = 0
		}
		if got := Trend(ps); !near(got.SlopePerWeek, 0) || got.RelativePctPerWeek != nil {
			t.Errorf("M-03 of six zeros = slope %s, relative %s; want 0 and none, as a rate of a zero median is undefined", show(got.SlopePerWeek), show(got.RelativePctPerWeek))
		}
	})
}

// near is equality up to float rounding, for expectations exact on paper.
func near(got *float64, want float64) bool { return got != nil && within(*got, want, 1e-9) }
