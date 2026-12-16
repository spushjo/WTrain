package analytics

import "testing"

// Edge cases of 03-analytics.md, "M-01 Session value", that the fixture does not contain.
func TestSessionValueEdges(t *testing.T) {
	pistol := Exercise{ID: "pistol", Laterality: Unilateral, Measure: MeasureReps}
	pullUp := Exercise{ID: "pull-up", Laterality: Bilateral, Measure: MeasureReps}
	plank := Exercise{ID: "plank", Laterality: Bilateral, Measure: MeasureTime}
	for _, tc := range []struct {
		name        string
		ex          Exercise
		sets        []Set
		want        int64
		wantDefined bool
	}{
		{"each_counts_for_both_sides", pistol, []Set{reps(SideEach, 8), reps(SideLeft, 2), reps(SideRight, 1)}, 9, true},
		{"a_null_rep_count_makes_the_session_undefined", pullUp, []Set{reps(SideNone, 8), {Kind: KindWork, Side: SideNone}}, 0, false},
		{"warm_ups_alone_are_undefined_not_zero", pullUp, []Set{{Kind: KindWarmup, Side: SideNone, Reps: ptrTo(5)}}, 0, false},
		{"time_is_summed_then_counted_in_whole_seconds", plank, []Set{secondsMS(45_600), secondsMS(44_600)}, 90, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, defined := SessionValue(tc.ex, tc.sets)
			if got != tc.want || defined != tc.wantDefined {
				t.Errorf("M-01 = %d (defined %v), want %d (defined %v)", got, defined, tc.want, tc.wantDefined)
			}
		})
	}
}

func reps(side Side, n int64) Set { return Set{Kind: KindWork, Side: side, Reps: ptrTo(n)} }

func secondsMS(ms int64) Set { return Set{Kind: KindWork, Side: SideNone, DurationMS: ptrTo(ms)} }
