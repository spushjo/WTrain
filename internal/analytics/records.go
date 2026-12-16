package analytics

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
