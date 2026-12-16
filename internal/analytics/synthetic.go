package analytics

import (
	"fmt"
	"math/rand/v2"
	"time"
)

// SyntheticHistory is n deterministic workouts for the latency checks (07-testing-strategy.md,
// "Performance checks"): twelve exercises, two per workout, every one or two days.
func SyntheticHistory(n int) ([]Exercise, []Workout) {
	rng := rand.New(rand.NewPCG(40, 5000))
	exercises := make([]Exercise, 12)
	for i := range exercises {
		exercises[i] = Exercise{ID: fmt.Sprintf("exercise-%02d", i), NameKey: fmt.Sprintf("exercise %02d", i), Laterality: Bilateral, Measure: MeasureReps, DefaultSets: 5}
		switch i % 6 {
		case 4:
			exercises[i].Laterality = Unilateral
		case 5:
			exercises[i].Measure = MeasureTime
		}
	}
	const day = int64(24 * time.Hour / time.Millisecond)
	startedAt := time.Date(2006, time.January, 2, 15, 0, 0, 0, time.UTC).UnixMilli()
	workouts := make([]Workout, n)
	for i := range workouts {
		startedAt += day * int64(1+rng.IntN(2))
		w := Workout{ID: fmt.Sprintf("workout-%05d", i), StartedAtMS: startedAt, TimeZone: "Europe/Istanbul"}
		for pos, ex := range []Exercise{exercises[2*i%12], exercises[(2*i+1)%12]} {
			we := WorkoutExercise{ID: fmt.Sprintf("%s-%d", w.ID, pos), ExerciseID: ex.ID, Position: pos}
			if pos == 0 {
				we.Sets = append(we.Sets, syntheticSet(ex, KindWarmup, SideNone, 5, nil))
			}
			for range 3 + rng.IntN(3) {
				count := int64(5 + i/500 + rng.IntN(4))
				var load *int64
				if rng.IntN(5) == 0 {
					load = ptrTo(int64(5000))
				}
				if ex.Laterality == Unilateral {
					we.Sets = append(we.Sets, syntheticSet(ex, KindWork, SideLeft, count, load), syntheticSet(ex, KindWork, SideRight, count-int64(rng.IntN(2)), load))
					continue
				}
				we.Sets = append(we.Sets, syntheticSet(ex, KindWork, SideNone, count, load))
			}
			w.Exercises = append(w.Exercises, we)
		}
		workouts[i] = w
	}
	return exercises, workouts
}

// syntheticSet records count as reps, or as that many times 6 seconds for a timed exercise.
func syntheticSet(ex Exercise, kind SetKind, side Side, count int64, load *int64) Set {
	s := Set{Kind: kind, Side: side, LoadG: load}
	if ex.Laterality == Unilateral && side == SideNone {
		s.Side = SideEach
	}
	if ex.Measure == MeasureTime {
		s.DurationMS, s.LoadG = ptrTo(count*6000), nil
	} else {
		s.Reps = ptrTo(count)
	}
	return s
}

func ptrTo(v int64) *int64 { return &v }
