package analytics

import "slices"

// Week is M-05 for one ISO week of local dates.
type Week struct {
	Monday      Date
	Workouts    int
	Sets        int
	Totals      map[string]int64 // sum of M-01 values by exercise ID, every exercise present
	LoadVolumeG int64
}

// Weekly is M-05 from the first workout's week through asOf's week, empty weeks included.
func Weekly(h History, asOf Date) []Week {
	if len(h.Workouts) == 0 {
		return nil
	}
	first := slices.MinFunc(h.Workouts, func(a, b WorkoutDay) int { return a.LocalDate.Sub(b.LocalDate) }).LocalDate.Monday()
	n := asOf.Monday().Sub(first)/7 + 1
	if n <= 0 {
		return nil
	}
	weeks := make([]Week, n)
	for i := range weeks {
		weeks[i] = Week{Monday: first.AddDays(7 * i), Totals: make(map[string]int64, len(h.Exercises))}
		for _, e := range h.Exercises {
			weeks[i].Totals[e.ID] = 0
		}
	}
	// Workouts after asOf fall outside every week and are not counted.
	weekOf := func(d Date) *Week {
		if i := d.Monday().Sub(first) / 7; i < n {
			return &weeks[i]
		}
		return nil
	}
	for _, w := range h.Workouts {
		if wk := weekOf(w.LocalDate); wk != nil {
			wk.Workouts++
		}
	}
	for id, sessions := range h.Sessions {
		for _, s := range sessions {
			wk := weekOf(s.LocalDate)
			if wk == nil {
				continue
			}
			wk.Sets += s.WorkSets
			wk.LoadVolumeG += s.LoadVolumeG
			if s.Defined {
				wk.Totals[id] += s.Value
			}
		}
	}
	return weeks
}

// WorkoutGap is the time between two consecutive workouts.
type WorkoutGap struct {
	Days     int
	From, To Date
}

// ConsistencyResult is M-06; a rate is nil until enough complete weeks exist.
type ConsistencyResult struct {
	CompleteWeeks           int
	Last4Weeks              []Date // Mondays
	Last4Workouts           int
	Last4PerWeek            *float64
	Prev4Weeks              []Date
	Prev4PerWeek            *float64
	AllCompleteWeeksPerWeek *float64
	MedianGapDays           *float64
	LongestGap              *WorkoutGap
	WeeksWithZeroWorkouts   []Date
}

// Consistency is M-06 over Weekly's weeks and the workouts in series order.
func Consistency(weeks []Week, workouts []WorkoutDay, asOf Date) ConsistencyResult {
	var r ConsistencyResult
	var complete []Week
	for _, w := range weeks {
		if w.Monday.AddDays(7).Sub(asOf) <= 0 {
			complete = append(complete, w)
			if w.Workouts == 0 {
				r.WeeksWithZeroWorkouts = append(r.WeeksWithZeroWorkouts, w.Monday)
			}
		}
	}
	n := len(complete)
	r.CompleteWeeks = n
	if n > 0 {
		r.AllCompleteWeeksPerWeek = perWeek(complete)
	}
	if n >= ConsistencyWeeks {
		last := complete[n-ConsistencyWeeks:]
		r.Last4Weeks, r.Last4PerWeek = mondays(last), perWeek(last)
		for _, w := range last {
			r.Last4Workouts += w.Workouts
		}
	}
	if n >= 2*ConsistencyWeeks {
		prev := complete[n-2*ConsistencyWeeks : n-ConsistencyWeeks]
		r.Prev4Weeks, r.Prev4PerWeek = mondays(prev), perWeek(prev)
	}
	var gaps []float64
	for i := 1; i < len(workouts); i++ {
		g := WorkoutGap{Days: workouts[i].LocalDate.Sub(workouts[i-1].LocalDate), From: workouts[i-1].LocalDate, To: workouts[i].LocalDate}
		gaps = append(gaps, float64(g.Days))
		if r.LongestGap == nil || g.Days > r.LongestGap.Days {
			r.LongestGap = &g
		}
	}
	if len(gaps) > 0 {
		m := quantiles(gaps, 0.5)[0]
		r.MedianGapDays = &m
	}
	return r
}

func perWeek(weeks []Week) *float64 {
	total := 0
	for _, w := range weeks {
		total += w.Workouts
	}
	rate := float64(total) / float64(len(weeks))
	return &rate
}

func mondays(weeks []Week) []Date {
	out := make([]Date, len(weeks))
	for i, w := range weeks {
		out[i] = w.Monday
	}
	return out
}
