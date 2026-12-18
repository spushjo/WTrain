package analytics

import (
	"math"
	"slices"
)

// InsightKind is one of the dashboard cards after card 1 (03-analytics.md, "Insight cards").
type InsightKind string

const (
	InsightLongBreak   InsightKind = "long_break"
	InsightNewPR       InsightKind = "new_pr"
	InsightPlateau     InsightKind = "plateau"
	InsightConsistency InsightKind = "consistency"
)

const (
	// DashboardWeeks is how many ISO weeks the dashboard and the exercise screen chart.
	DashboardWeeks = 12
	maxCards       = 5
	// consistencyChange is the change in workouts a week that the consistency card states (M-06).
	consistencyChange = 0.5
)

// RecentPR is an exercise's current PR from the last RecentPRDays days.
type RecentPR struct {
	Exercise Exercise
	Point
}

// Insight is one card; the fields its kind does not use are zero.
type Insight struct {
	Kind     InsightKind
	Priority int
	Ranked   Ranked     // long_break and plateau: the exercise, its days since and last session
	PRs      []RecentPR // new_pr, newest first
	Down     bool       // consistency: fewer workouts a week than in the 4 weeks before
}

// DashboardResult is the dashboard of 04-api.md without names. Next.Ranking is M-04 for every
// trained active exercise in NS-1's order.
type DashboardResult struct {
	Next        Suggestion
	HasNext     bool
	Insights    []Insight
	Consistency ConsistencyResult
	Weeks       []Week // the DashboardWeeks ISO weeks ending with asOf's, oldest first
}

// Dashboard is card 1 (NS-1, NS-2), the insight cards in priority order, M-06 and the last weeks of M-05.
func Dashboard(h History, asOf Date) DashboardResult {
	var r DashboardResult
	r.Next, r.HasNext = NextSession(h, asOf)
	weeks := Weekly(h, asOf)
	r.Consistency = Consistency(weeks, h.Workouts, asOf)
	r.Weeks = LastWeeks(weeks, asOf, DashboardWeeks)
	r.Insights = insights(h, r.Next.Ranking, r.Consistency, asOf)
	limit := maxCards
	if r.HasNext {
		limit--
	}
	if len(r.Insights) > limit {
		r.Insights = r.Insights[:limit]
	}
	return r
}

func insights(h History, ranking []Ranked, c ConsistencyResult, asOf Date) []Insight {
	var cards, plateaus []Insight
	var prs []RecentPR
	// NS-1's order is days since descending, so the longest break comes first.
	for _, r := range ranking {
		if r.DaysSince >= LongGapDays {
			cards = append(cards, Insight{Kind: InsightLongBreak, Priority: 2, Ranked: r})
		}
		points, _ := Points(h.Sessions[r.Exercise.ID])
		events := PersonalRecords(points)
		if current := events[len(events)-1]; !current.First && asOf.Sub(current.LocalDate) <= RecentPRDays {
			prs = append(prs, RecentPR{Exercise: r.Exercise, Point: current.Point})
		}
		if timeline := Plateau(points); timeline[len(timeline)-1].Status == OnPlateau {
			plateaus = append(plateaus, Insight{Kind: InsightPlateau, Priority: 4, Ranked: r})
		}
	}
	if len(prs) > 0 {
		slices.SortStableFunc(prs, func(a, b RecentPR) int { return b.LocalDate.Sub(a.LocalDate) })
		cards = append(cards, Insight{Kind: InsightNewPR, Priority: 3, PRs: prs})
	}
	cards = append(cards, plateaus...)
	if last, prev := c.Last4PerWeek, c.Prev4PerWeek; last != nil && prev != nil && math.Abs(*last-*prev) >= consistencyChange {
		cards = append(cards, Insight{Kind: InsightConsistency, Priority: 5, Down: *last < *prev})
	}
	return cards
}

// LastWeeks is the n ISO weeks ending with asOf's, oldest first: Weekly's weeks, and empty weeks
// before the first workout.
func LastWeeks(weeks []Week, asOf Date, n int) []Week {
	byMonday := make(map[Date]Week, len(weeks))
	for _, w := range weeks {
		byMonday[w.Monday] = w
	}
	out := make([]Week, n)
	for i := range out {
		monday := asOf.Monday().AddDays(-7 * (n - 1 - i))
		w, ok := byMonday[monday]
		if !ok {
			w = Week{Monday: monday}
		}
		out[i] = w
	}
	return out
}

// Complete is whether the week ended before asOf.
func (w Week) Complete(asOf Date) bool { return w.Monday.AddDays(7).Sub(asOf) <= 0 }
