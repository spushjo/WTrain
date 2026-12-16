//go:build !race

package analytics

import (
	"testing"
	"time"
)

// TestComputeLatency holds every metric and the next-session rules over 5 000 workouts under 200 ms (07, "Performance checks").
// Not built with -race: the detector slows code 2 to 20 times, so test-go holds the budget instead.
func TestComputeLatency(t *testing.T) {
	exercises, workouts := SyntheticHistory(5000)
	asOf, err := LocalDate(workouts[len(workouts)-1].StartedAtMS, "Europe/Istanbul")
	if err != nil {
		t.Fatal(err)
	}
	h, err := BuildHistory(exercises, workouts)
	if err != nil {
		t.Fatalf("building the synthetic history: %v", err)
	}
	if len(h.Workouts) != 5000 {
		t.Fatalf("the synthetic history holds %d workouts, want 5000, or the time below means nothing", len(h.Workouts))
	}
	for _, e := range exercises {
		if points, _ := Points(h.Sessions[e.ID]); len(points) < 500 {
			t.Fatalf("synthetic exercise %s has %d sessions with a value, want at least 500 so its trend has real work to do", e.ID, len(points))
		}
	}
	// The fastest of three runs measures the computation rather than a busy runner's scheduling.
	best := time.Duration(1<<63 - 1)
	for range 3 {
		start := time.Now()
		computeAll(t, exercises, workouts, asOf.AddDays(1))
		best = min(best, time.Since(start))
	}
	t.Logf("every metric for 5000 workouts: %v", best)
	if best >= 200*time.Millisecond {
		t.Errorf("computing every metric for 5000 workouts took %v, the budget is 200ms", best)
	}
}

func computeAll(t *testing.T, exercises []Exercise, workouts []Workout, asOf Date) {
	t.Helper()
	h, err := BuildHistory(exercises, workouts)
	if err != nil {
		t.Fatalf("building the synthetic history: %v", err)
	}
	var gaps []ExerciseGaps
	for _, e := range exercises {
		points, _ := Points(h.Sessions[e.ID])
		PersonalRecords(points)
		Trend(points)
		DaysSince(points, asOf)
		Plateau(points)
		SessionVersusLast(points, len(points)-1)
		gaps = append(gaps, Gaps(e.ID, points))
	}
	GapEffect(gaps)
	Consistency(Weekly(h, asOf), h.Workouts, asOf)
	Rotation(exercises, h.Workouts)
	if _, ok := NextSession(h, asOf); !ok {
		t.Fatal("NS-1 suggests nothing for the synthetic history, so its time means nothing")
	}
}
