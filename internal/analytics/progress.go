package analytics

// Progress is one exercise's metrics as of a date, as the exercise screen reads them.
type Progress struct {
	Points       []Point
	IsPR         []bool // by point: a PR event after the first session (M-02)
	Skipped      int
	PRs          []PREvent
	Trend        TrendResult
	Plateau      PlateauStatus
	PlateauSince *Date // the current PR's date while on a plateau
	Gaps         ExerciseGaps
	GapEffect    GapEffectResult // pooled over every exercise of h
	Weeks        []Week          // this exercise's M-05 over the DashboardWeeks weeks ending with asOf's
	DaysSince    int
	Trained      bool
	Next         Target
}

// ExerciseProgress is M-01 to M-05, M-07, M-08 and NS-2 for ex; Trained is false without a session that has a value.
func ExerciseProgress(h History, ex Exercise, asOf Date) Progress {
	var p Progress
	p.Points, p.Skipped = Points(h.Sessions[ex.ID])
	p.PRs = PersonalRecords(p.Points)
	p.IsPR = make([]bool, len(p.Points))
	// The events are a subsequence of the points, so one pass pairs them.
	for i, j := 0, 0; i < len(p.Points) && j < len(p.PRs); i++ {
		if p.Points[i] == p.PRs[j].Point {
			p.IsPR[i] = !p.PRs[j].First
			j++
		}
	}
	p.Trend = Trend(p.Points)
	p.Plateau = PlateauInsufficient
	if timeline := Plateau(p.Points); len(timeline) > 0 {
		p.Plateau = timeline[len(timeline)-1].Status
	}
	if p.Plateau == OnPlateau {
		p.PlateauSince = &p.PRs[len(p.PRs)-1].LocalDate
	}
	all := make([]ExerciseGaps, 0, len(h.Exercises))
	for _, e := range h.Exercises {
		points, _ := Points(h.Sessions[e.ID])
		g := Gaps(e.ID, points)
		if e.ID == ex.ID {
			p.Gaps = g
		}
		all = append(all, g)
	}
	p.GapEffect = GapEffect(all)
	own := History{Exercises: []Exercise{ex}, Sessions: map[string][]Session{ex.ID: h.Sessions[ex.ID]}, Workouts: h.Workouts}
	p.Weeks = LastWeeks(Weekly(own, asOf), asOf, DashboardWeeks)
	p.DaysSince, p.Trained = DaysSince(p.Points, asOf)
	p.Next, _ = NextTarget(ex, p.Points, p.DaysSince)
	return p
}
