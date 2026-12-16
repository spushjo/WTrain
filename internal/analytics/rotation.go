package analytics

import (
	"cmp"
	"slices"
)

// RotationCheck is one eligible workout of M-09.
type RotationCheck struct {
	WorkoutID   string
	LocalDate   Date
	Trained     []string // exercise IDs in position order
	LeastRecent string
	Followed    bool
}

// RotationResult is M-09; AdherencePct is 0 without an eligible workout.
type RotationResult struct {
	Shown        bool
	Followed     int
	AdherencePct float64
	Checks       []RotationCheck
}

// Rotation is M-09 over the workouts in series order.
func Rotation(exercises []Exercise, workouts []WorkoutDay) RotationResult {
	active := map[string]Exercise{}
	for _, e := range exercises {
		if !e.Archived {
			active[e.ID] = e
		}
	}
	lastSeen := map[string]int64{} // started_at_ms of each active exercise's latest workout
	var r RotationResult
	for _, w := range workouts {
		if len(active) > 0 && len(lastSeen) == len(active) {
			least := leastRecent(active, lastSeen)
			c := RotationCheck{WorkoutID: w.ID, LocalDate: w.LocalDate, Trained: w.ExerciseIDs, LeastRecent: least, Followed: slices.Contains(w.ExerciseIDs, least)}
			if c.Followed {
				r.Followed++
			}
			r.Checks = append(r.Checks, c)
		}
		for _, id := range w.ExerciseIDs {
			if _, ok := active[id]; ok {
				lastSeen[id] = w.StartedAtMS
			}
		}
	}
	r.Shown = len(r.Checks) >= RotationMinEligible
	if len(r.Checks) > 0 {
		r.AdherencePct = 100 * float64(r.Followed) / float64(len(r.Checks))
	}
	return r
}

// leastRecent is the exercise whose latest workout started first, ties by name_key.
func leastRecent(active map[string]Exercise, lastSeen map[string]int64) string {
	var best string
	for id := range lastSeen {
		if best == "" || cmp.Or(cmp.Compare(lastSeen[id], lastSeen[best]), cmp.Compare(active[id].NameKey, active[best].NameKey)) < 0 {
			best = id
		}
	}
	return best
}
