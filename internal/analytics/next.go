package analytics

import (
	"cmp"
	"slices"
)

// timeStepS is NS-2's progression for a timed exercise, in place of one rep.
const timeStepS = 5

// Reason is why NS-2 chose its target, as the translation key the client renders.
type Reason string

const (
	ReasonLastPlusOne Reason = "ns.reason.last_plus_one"
	ReasonBestOfLast3 Reason = "ns.reason.best_of_last3"
	ReasonReentry     Reason = "ns.reason.reentry"
)

// Target is NS-2 for one exercise: the session total to aim for and its split over the default sets.
type Target struct {
	Total  int64
	PerSet []int64
	Reason Reason
}

// Ranked is one trained, active exercise in NS-1's order, with its latest session that has a value.
type Ranked struct {
	Exercise    Exercise
	DaysSince   int
	Last        Point
	startedAtMS int64 // of Last, NS-1's first tie-break
}

// Suggestion is NS-1 and NS-2 together: the exercise to train next and its target.
type Suggestion struct {
	Exercise      Exercise
	DaysSinceLast int
	LastValue     int64
	Target
	Ranking       []Ranked
	NotTrainedYet []Exercise
}

// NextSession suggests the first exercise of NS-1's ranking with its NS-2 target; false when none is trained.
func NextSession(h History, asOf Date) (Suggestion, bool) {
	ranking, notTrained := PickNextExercise(h, asOf)
	s := Suggestion{Ranking: ranking, NotTrainedYet: notTrained}
	if len(ranking) == 0 {
		return s, false
	}
	first := ranking[0]
	points, _ := Points(h.Sessions[first.Exercise.ID])
	s.Exercise, s.DaysSinceLast, s.LastValue = first.Exercise, first.DaysSince, first.Last.Value
	s.Target, _ = NextTarget(first.Exercise, points, first.DaysSince)
	return s, true
}

// PickNextExercise is NS-1 over the active exercises. An exercise without a session that has a
// value is not trained yet, as for M-04; those are listed by name_key.
func PickNextExercise(h History, asOf Date) (ranking []Ranked, notTrainedYet []Exercise) {
	for _, e := range h.Exercises {
		if e.Archived {
			continue
		}
		latest, ok := latestValued(h.Sessions[e.ID])
		if !ok {
			notTrainedYet = append(notTrainedYet, e)
			continue
		}
		ranking = append(ranking, Ranked{
			Exercise: e, DaysSince: asOf.Sub(latest.LocalDate), startedAtMS: latest.StartedAtMS,
			Last: Point{WorkoutID: latest.WorkoutID, LocalDate: latest.LocalDate, Value: latest.Value, WorkSets: latest.WorkSets},
		})
	}
	slices.SortFunc(ranking, func(a, b Ranked) int {
		return cmp.Or(cmp.Compare(b.DaysSince, a.DaysSince), cmp.Compare(a.startedAtMS, b.startedAtMS), cmp.Compare(a.Exercise.NameKey, b.Exercise.NameKey))
	})
	slices.SortFunc(notTrainedYet, func(a, b Exercise) int { return cmp.Compare(a.NameKey, b.NameKey) })
	return ranking, notTrainedYet
}

func latestValued(sessions []Session) (Session, bool) {
	for i := len(sessions) - 1; i >= 0; i-- {
		if sessions[i].Defined {
			return sessions[i], true
		}
	}
	return Session{}, false
}

// NextTarget is NS-2 for ex given its sessions with a value; false without one.
func NextTarget(ex Exercise, points []Point, daysSince int) (Target, bool) {
	if len(points) == 0 {
		return Target{}, false
	}
	last := points[len(points)-1].Value
	t := Target{Total: last, Reason: ReasonReentry}
	if daysSince < LongGapDays {
		step := int64(1)
		if ex.Measure == MeasureTime {
			step = timeStepS
		}
		bestOfLast3 := slices.MaxFunc(points[max(0, len(points)-3):], func(a, b Point) int { return cmp.Compare(a.Value, b.Value) }).Value
		t.Total, t.Reason = last+step, ReasonLastPlusOne
		if bestOfLast3 > t.Total {
			t.Total, t.Reason = bestOfLast3, ReasonBestOfLast3
		}
	}
	t.PerSet = SplitTarget(t.Total, ex.DefaultSets)
	return t, true
}

// SplitTarget spreads total over sets as evenly as possible, the remainder going to the first sets.
func SplitTarget(total int64, sets int) []int64 {
	base, extra := total/int64(sets), total%int64(sets)
	perSet := make([]int64, sets)
	for i := range perSet {
		perSet[i] = base
		if int64(i) < extra {
			perSet[i]++
		}
	}
	return perSet
}
