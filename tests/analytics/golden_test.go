package analytics_test

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/spushjo/wtrain/internal/analytics"
)

// Golden tests: every expected value comes from tools/reference/expected/reference.json (ADR-0012).

func TestSessionValue(t *testing.T) {
	f, ref := loadFixture(t), loadReference(t)
	h := f.history(t)
	for _, key := range f.keys {
		t.Run(key, func(t *testing.T) {
			want := ref.Analytics.Exercises[key]
			var got []analytics.Session
			for _, s := range h.Sessions[key] {
				if s.Defined {
					got = append(got, s)
				}
			}
			if len(got) != len(want.Values) {
				t.Fatalf("M-01 for %s: %d sessions with a value, reference %d", key, len(got), len(want.Values))
			}
			for i, s := range got {
				if s.LocalDate.String() != want.Dates[i] || s.Value != want.Values[i] || s.WorkSets != want.WorkSets[i] {
					t.Errorf("M-01 for %s, session %d: %s value %d over %d work sets, reference %s value %d over %d",
						key, i, s.LocalDate, s.Value, s.WorkSets, want.Dates[i], want.Values[i], want.WorkSets[i])
				}
			}
		})
	}
}

func TestBuildHistory(t *testing.T) {
	t.Run("a_workout_keeps_the_local_date_of_its_own_zone", func(t *testing.T) {
		f := loadFixture(t)
		var lisbon []analytics.Workout
		for _, w := range f.workouts {
			if w.TimeZone == "Europe/Lisbon" {
				lisbon = append(lisbon, w)
			}
		}
		if len(lisbon) != 1 {
			t.Fatalf("the fixture has %d workouts in Europe/Lisbon, the criterion is about its one", len(lisbon))
		}
		inProfileZone, err := analytics.LocalDate(lisbon[0].StartedAtMS, f.timeZone)
		if err != nil || inProfileZone.String() != "2026-10-31" {
			t.Fatalf("the Lisbon workout is on %s (%v) in %s, the criterion expects 2026-10-31 there", inProfileZone, err, f.timeZone)
		}
		for _, w := range f.history(t).Workouts {
			if w.ID == lisbon[0].ID && w.LocalDate.String() != "2026-10-30" {
				t.Errorf("the workout started 2026-10-30 22:30 in Europe/Lisbon is dated %s, want 2026-10-30, its date where it happened", w.LocalDate)
			}
		}
	})
}

func TestPersonalRecords(t *testing.T) {
	f, ref := loadFixture(t), loadReference(t)
	for _, key := range f.keys {
		t.Run(key, func(t *testing.T) {
			want := ref.Analytics.Exercises[key]
			got := analytics.PersonalRecords(f.points(t, key))
			if len(got) != len(want.PREvents) {
				t.Fatalf("M-02 for %s: %d PR events %v, reference %d", key, len(got), got, len(want.PREvents))
			}
			for i, e := range got {
				w := want.PREvents[i]
				if e.LocalDate.String() != w.Date || e.Value != w.Value || e.First != w.FirstSession {
					t.Errorf("M-02 for %s, event %d: %s %d (first %v), reference %s %d (first %v)", key, i, e.LocalDate, e.Value, e.First, w.Date, w.Value, w.FirstSession)
				}
			}
			if cur := got[len(got)-1]; cur.Value != want.CurrentPR.Value || cur.LocalDate.String() != want.CurrentPR.Date {
				t.Errorf("M-02 current PR for %s: %d on %s, reference %d on %s", key, cur.Value, cur.LocalDate, want.CurrentPR.Value, want.CurrentPR.Date)
			}
		})
	}
}

func TestDaysSince(t *testing.T) {
	f, ref := loadFixture(t), loadReference(t)
	asOf := ref.asOf(t)
	for _, key := range f.keys {
		t.Run(key, func(t *testing.T) {
			got, ok := analytics.DaysSince(f.points(t, key), asOf)
			if want := ref.Analytics.Exercises[key].DaysSinceLast; !ok || got != want {
				t.Errorf("M-04 for %s as of %s: %d days (trained %v), reference %d", key, asOf, got, ok, want)
			}
		})
	}
}

func TestSessionVersusLast(t *testing.T) {
	f, ref := loadFixture(t), loadReference(t)
	for _, key := range f.keys {
		t.Run(key, func(t *testing.T) {
			points := f.points(t, key)
			got := analytics.SessionVersusLast(points, len(points)-1)
			w := ref.Analytics.Exercises[key].LastVsPrevious
			if got.Value != w.Last || !got.HasPrevious || got.Previous != w.Previous || got.Delta != w.Delta || got.PreviousBest != w.PreviousPR || got.IsPR != w.LastIsPR {
				t.Errorf("M-10 for %s's last session: %+v, reference last %d previous %d change %d previous best %d PR %v",
					key, got, w.Last, w.Previous, w.Delta, w.PreviousPR, w.LastIsPR)
			}
		})
	}
}

func TestTrend(t *testing.T) {
	f, ref := loadFixture(t), loadReference(t)
	for _, key := range f.keys {
		t.Run(key, func(t *testing.T) {
			want := ref.Analytics.Exercises[key]
			got := analytics.Trend(f.points(t, key))
			if string(got.Reliability) != want.Trend.Reliability || got.Pairs != want.Trend.Pairs || got.SpanDays != want.SpanDays || got.Sessions != len(want.Values) {
				t.Errorf("M-03 for %s: %s over %d sessions, %d days, %d pairs; reference %s over %d sessions, %d days, %d pairs",
					key, got.Reliability, got.Sessions, got.SpanDays, got.Pairs, want.Trend.Reliability, len(want.Values), want.SpanDays, want.Trend.Pairs)
			}
			for _, c := range []struct {
				name      string
				got, want *float64
				tolerance float64
			}{
				{"slope per week", got.SlopePerWeek, want.Trend.Slope, 0.0005},
				{"P25 per week", got.P25PerWeek, want.Trend.P25, 0.0005},
				{"P75 per week", got.P75PerWeek, want.Trend.P75, 0.0005},
				{"relative %/week", got.RelativePctPerWeek, want.Trend.Relative, 0.005},
			} {
				if c.got == nil || c.want == nil || !within(*c.got, *c.want, c.tolerance) {
					t.Errorf("M-03 %s for %s = %s, reference %s", c.name, key, show(c.got), show(c.want))
				}
			}
		})
	}
}

func TestPlateau(t *testing.T) {
	f, ref := loadFixture(t), loadReference(t)
	for _, key := range f.keys {
		t.Run(key, func(t *testing.T) {
			want := ref.Analytics.Exercises[key]
			got := analytics.Plateau(f.points(t, key))
			if len(got) != len(want.PlateauTimeline) {
				t.Fatalf("M-07 for %s: %d statuses, reference %d", key, len(got), len(want.PlateauTimeline))
			}
			for i, s := range got {
				w := want.PlateauTimeline[i]
				if s.LocalDate.String() != w.Date || s.Value != w.Value || string(s.Status) != w.Status {
					t.Errorf("M-07 for %s at session %d: %s %d %s, reference %s %d %s", key, i, s.LocalDate, s.Value, s.Status, w.Date, w.Value, w.Status)
				}
			}
			if now := got[len(got)-1].Status; string(now) != want.PlateauNow {
				t.Errorf("M-07 status now for %s = %s, reference %s", key, now, want.PlateauNow)
			}
		})
	}
	t.Run("an_exercise_with_three_sessions_is_insufficient", func(t *testing.T) {
		got := analytics.Plateau(f.points(t, "bar-dip")[:3])
		if now := got[len(got)-1].Status; string(now) != ref.Analytics.Exercises["bar-dip"].PlateauTimeline[2].Status {
			t.Errorf("M-07 after bar dip's first 3 sessions = %s, reference %s: a plateau needs 4 sessions",
				now, ref.Analytics.Exercises["bar-dip"].PlateauTimeline[2].Status)
		}
	})
}

func TestGaps(t *testing.T) {
	f, ref := loadFixture(t), loadReference(t)
	var all []analytics.ExerciseGaps
	for _, key := range f.keys {
		g := analytics.Gaps(key, f.points(t, key))
		all = append(all, g)
		t.Run(key, func(t *testing.T) {
			want := ref.Analytics.Exercises[key]
			if !slices.Equal(g.Days, want.GapsDays) || g.MaxDays != want.MaxGapDays || g.MedianDays != want.MedianGapDays {
				t.Errorf("M-08 gaps for %s: %v (median %v, max %d), reference %v (median %v, max %d)",
					key, g.Days, g.MedianDays, g.MaxDays, want.GapsDays, want.MedianGapDays, want.MaxGapDays)
			}
			checkLongGaps(t, key, g.Long, want.LongGaps)
		})
	}
	t.Run("all", func(t *testing.T) {
		want := ref.Analytics.GapEffect
		got := analytics.GapEffect(all)
		checkLongGaps(t, "all exercises", got.Events, want.Events)
		if len(got.Events) != want.EventCount || got.AggregateShown != want.AggregateShown {
			t.Errorf("M-08 aggregate: %d events, shown %v; reference %d, shown %v", len(got.Events), got.AggregateShown, want.EventCount, want.AggregateShown)
		}
		for _, c := range []struct {
			name      string
			got, want *float64
		}{
			{"median change after a long gap", got.MedianPctAfterLongGap, want.MedianPctAfterLongGap},
			{"median change after a normal gap", got.MedianPctAfterNormalGap, want.MedianPctAfterNormalGap},
		} {
			if c.got == nil || c.want == nil || !within(*c.got, *c.want, 0.05) {
				t.Errorf("M-08 %s = %s%%, reference %s%%", c.name, show(c.got), show(c.want))
			}
		}
	})
}

func checkLongGaps(t *testing.T, of string, got []analytics.LongGap, want []refLongGap) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("M-08 long gaps of %s: %d %+v, reference %d", of, len(got), got, len(want))
	}
	for i, g := range got {
		w := want[i]
		if (w.Exercise != "" && g.ExerciseID != w.Exercise) || g.From.String() != w.From || g.To.String() != w.To || g.Days != w.Days ||
			g.Before != w.ValueBefore || g.After != w.ValueAfter || g.Delta != w.Delta || g.DeltaPct == nil || !within(*g.DeltaPct, w.DeltaPct, 0.05) {
			t.Errorf("M-08 long gap %d of %s: %+v, reference %+v", i, of, g, w)
		}
	}
}

func TestWeekly(t *testing.T) {
	f, ref := loadFixture(t), loadReference(t)
	t.Run("fixture", func(t *testing.T) {
		got := analytics.Weekly(f.history(t), ref.asOf(t))
		if len(got) != len(ref.Analytics.Weeks) {
			t.Fatalf("M-05: %d weeks, reference %d", len(got), len(ref.Analytics.Weeks))
		}
		for _, w := range got {
			name := w.Monday.ISOWeek()
			want, ok := ref.Analytics.Weeks[name]
			if !ok || w.Monday.String() != want.Monday || w.Workouts != want.Workouts || w.Sets != want.Sets ||
				w.LoadVolumeG != want.LoadVolumeG || !maps.Equal(w.Totals, want.Totals) {
				t.Errorf("M-05 for %s: Monday %s, %d workouts, %d sets, totals %v, load %d g; reference %+v",
					name, w.Monday, w.Workouts, w.Sets, w.Totals, w.LoadVolumeG, want)
			}
		}
	})
}

func TestConsistency(t *testing.T) {
	f, ref := loadFixture(t), loadReference(t)
	t.Run("fixture", func(t *testing.T) {
		h, asOf := f.history(t), ref.asOf(t)
		got := analytics.Consistency(analytics.Weekly(h, asOf), h.Workouts, asOf)
		want := ref.Analytics.Consistency
		if got.CompleteWeeks != want.CompleteWeeks || !slices.Equal(isoWeeks(got.Last4Weeks), want.Last4Weeks) || got.Last4Workouts != want.Last4Workouts ||
			!slices.Equal(isoWeeks(got.Prev4Weeks), want.Prev4Weeks) || !slices.Equal(isoWeeks(got.WeeksWithZeroWorkouts), want.WeeksWithZeroWorkouts) {
			t.Errorf("M-06 weeks: %d complete, last 4 %v with %d workouts, previous 4 %v, empty %v; reference %d, %v with %d, %v, %v",
				got.CompleteWeeks, isoWeeks(got.Last4Weeks), got.Last4Workouts, isoWeeks(got.Prev4Weeks), isoWeeks(got.WeeksWithZeroWorkouts),
				want.CompleteWeeks, want.Last4Weeks, want.Last4Workouts, want.Prev4Weeks, want.WeeksWithZeroWorkouts)
		}
		for _, c := range []struct {
			name      string
			got       *float64
			want      float64
			tolerance float64
		}{
			{"workouts a week, last 4", got.Last4PerWeek, want.Last4PerWeek, 0.005},
			{"workouts a week, previous 4", got.Prev4PerWeek, want.Prev4PerWeek, 0.005},
			{"workouts a week, all complete weeks", got.AllCompleteWeeksPerWeek, want.AllCompleteWeeksPerWeek, 0.005},
			{"median days between workouts", got.MedianGapDays, want.MedianGapDays, 0.05},
		} {
			if c.got == nil || !within(*c.got, c.want, c.tolerance) {
				t.Errorf("M-06 %s = %s, reference %v", c.name, show(c.got), c.want)
			}
		}
		if g := got.LongestGap; g == nil || g.Days != want.LongestGap.Days || g.From.String() != want.LongestGap.From || g.To.String() != want.LongestGap.To {
			t.Errorf("M-06 longest gap = %+v, reference %+v", g, want.LongestGap)
		}
	})
}

func isoWeeks(mondays []analytics.Date) []string {
	names := []string{}
	for _, m := range mondays {
		names = append(names, m.ISOWeek())
	}
	return names
}

func TestRotation(t *testing.T) {
	f, ref := loadFixture(t), loadReference(t)
	t.Run("fixture", func(t *testing.T) {
		want := ref.Analytics.Rotation
		got := analytics.Rotation(f.exercises, f.history(t).Workouts)
		if got.Shown != want.Shown || len(got.Checks) != want.EligibleWorkouts || got.Followed != want.Followed || !within(got.AdherencePct, want.AdherencePct, 0.05) {
			t.Errorf("M-09: shown %v, %d eligible, %d followed, %.2f%%; reference shown %v, %d, %d, %.1f%%",
				got.Shown, len(got.Checks), got.Followed, got.AdherencePct, want.Shown, want.EligibleWorkouts, want.Followed, want.AdherencePct)
		}
		for i, c := range got.Checks {
			if i >= len(want.Checks) {
				break
			}
			w := want.Checks[i]
			if c.LocalDate.String() != w.Date || strings.Join(c.Trained, " + ") != w.Trained || c.LeastRecent != w.LeastRecent || c.Followed != w.Followed {
				t.Errorf("M-09 check %d: %s trained %v, least recent %s, followed %v; reference %+v", i, c.LocalDate, c.Trained, c.LeastRecent, c.Followed, w)
			}
		}
	})
}

func TestNextSession(t *testing.T) {
	f, ref := loadFixture(t), loadReference(t)
	t.Run("fixture", func(t *testing.T) {
		want, wantDash := ref.Analytics.NextSession, ref.Analytics.Dashboard.NextSession
		got, ok := analytics.NextSession(f.history(t), ref.asOf(t))
		if !ok {
			t.Fatalf("NS-1 on the fixture suggests nothing, reference suggests %s", want.Exercise)
		}
		if got.Exercise.ID != want.Exercise || got.DaysSinceLast != want.DaysSinceLast || got.LastValue != want.LastValue ||
			got.Total != want.Total || !slices.Equal(got.PerSet, want.PerSet) || string(got.Reason) != wantDash.ReasonKey ||
			len(got.NotTrainedYet) != len(wantDash.NotTrainedYet) {
			t.Errorf("next session on the fixture: %s, %d days since, last %d, target %d as %v, %s, not trained yet %v; reference %s, %d, %d, %d as %v, %s, %d not trained yet",
				got.Exercise.ID, got.DaysSinceLast, got.LastValue, got.Total, got.PerSet, got.Reason, got.NotTrainedYet,
				want.Exercise, want.DaysSinceLast, want.LastValue, want.Total, want.PerSet, wantDash.ReasonKey, len(wantDash.NotTrainedYet))
		}
		var ranking, wantRanking []string
		for _, r := range got.Ranking {
			ranking = append(ranking, fmt.Sprintf("%s %d d", r.Exercise.ID, r.DaysSince))
		}
		for _, r := range want.Ranking {
			wantRanking = append(wantRanking, fmt.Sprintf("%s %d d", r.Exercise, r.DaysSinceLast))
		}
		if !slices.Equal(ranking, wantRanking) {
			t.Errorf("NS-1 ranking on the fixture: %v, reference %v", ranking, wantRanking)
		}
	})
}

// TestNextTargetFixture is NS-2 for every exercise as if it were chosen ("Targets each exercise would get").
func TestNextTargetFixture(t *testing.T) {
	f, ref := loadFixture(t), loadReference(t)
	asOf := ref.asOf(t)
	reasons := map[string]analytics.Reason{
		"last total + 1":                                   analytics.ReasonLastPlusOne,
		"best of the last 3 sessions":                      analytics.ReasonBestOfLast3,
		"re-entry after a long gap: repeat the last total": analytics.ReasonReentry,
	}
	for i, key := range f.keys {
		t.Run(key, func(t *testing.T) {
			points := f.points(t, key)
			days, _ := analytics.DaysSince(points, asOf)
			got, ok := analytics.NextTarget(f.exercises[i], points, days)
			want := ref.Analytics.Exercises[key].NextTarget
			if !ok || got.Total != want.Total || !slices.Equal(got.PerSet, want.PerSet) || got.Reason != reasons[want.Reason] {
				t.Errorf("NS-2 for %s: target %d as %v, %s (defined %v); reference %d as %v, %q", key, got.Total, got.PerSet, got.Reason, ok, want.Total, want.PerSet, want.Reason)
			}
		})
	}
}
