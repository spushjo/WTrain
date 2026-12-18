package analytics

import (
	"cmp"
	"slices"
)

// PREvent is a session whose value beat every earlier one; the first session is the baseline (M-02).
type PREvent struct {
	Point
	First bool
}

// PersonalRecords is M-02; its last event is the current PR.
func PersonalRecords(points []Point) []PREvent {
	var events []PREvent
	for i, p := range points {
		if i == 0 || p.Value > events[len(events)-1].Value {
			events = append(events, PREvent{Point: p, First: i == 0})
		}
	}
	return events
}

// DaysSince is M-04: calendar days from the latest session's local date to asOf; false without sessions.
func DaysSince(points []Point, asOf Date) (int, bool) {
	if len(points) == 0 {
		return 0, false
	}
	return asOf.Sub(points[len(points)-1].LocalDate), true
}

// Comparison is M-10 for one session; the Previous fields are zero without an earlier session.
type Comparison struct {
	Value        int64
	HasPrevious  bool
	Previous     int64
	Delta        int64
	PreviousBest int64
	IsPR         bool
}

// SessionVersusLast is M-10 for points[i].
func SessionVersusLast(points []Point, i int) Comparison {
	c := Comparison{Value: points[i].Value}
	if i == 0 {
		return c
	}
	c.HasPrevious = true
	c.Previous = points[i-1].Value
	c.Delta = c.Value - c.Previous
	for _, p := range points[:i] {
		c.PreviousBest = max(c.PreviousBest, p.Value)
	}
	c.IsPR = c.Value > c.PreviousBest
	return c
}

// WorkoutComparison is M-10 for one session of a workout; Comparison is zero when the session has no value.
type WorkoutComparison struct {
	ExerciseID string
	Defined    bool
	Comparison
}

// WorkoutVersusLast is M-10 for every session of the workout, in its position order.
func WorkoutVersusLast(h History, workoutID string) []WorkoutComparison {
	type placed struct {
		session Session
		WorkoutComparison
	}
	var found []placed
	for id, sessions := range h.Sessions {
		var points []Point
		for _, s := range sessions {
			if s.Defined {
				points = append(points, Point{WorkoutID: s.WorkoutID, LocalDate: s.LocalDate, Value: s.Value, WorkSets: s.WorkSets})
			}
			if s.WorkoutID != workoutID {
				continue
			}
			p := placed{session: s, WorkoutComparison: WorkoutComparison{ExerciseID: id, Defined: s.Defined}}
			if s.Defined {
				p.Comparison = SessionVersusLast(points, len(points)-1)
			}
			found = append(found, p)
		}
	}
	slices.SortFunc(found, func(a, b placed) int {
		return cmp.Or(cmp.Compare(a.session.Position, b.session.Position), cmp.Compare(a.session.ID, b.session.ID))
	})
	out := make([]WorkoutComparison, len(found))
	for i, p := range found {
		out[i] = p.WorkoutComparison
	}
	return out
}
