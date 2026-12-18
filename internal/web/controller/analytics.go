package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/analytics"
	"github.com/spushjo/wtrain/internal/service/analyticssvc"
	"github.com/spushjo/wtrain/internal/web/apierr"
	"github.com/spushjo/wtrain/internal/web/apitypes"
	"github.com/spushjo/wtrain/internal/web/middleware"
)

// Dashboard answers GET /api/v1/analytics/dashboard.
func Dashboard(svc *analyticssvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		asOf, err := asOfQuery(c)
		if err != nil {
			apierr.Write(c, err)
			return
		}
		d, err := svc.Dashboard(c.Request.Context(), middleware.PrincipalOf(c).UserID, asOf)
		if err != nil {
			apierr.Write(c, err)
			return
		}
		c.JSON(http.StatusOK, dashboardBody(d))
	}
}

// Suggestion answers GET /api/v1/suggestions/next.
func Suggestion(svc *analyticssvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		asOf, err := asOfQuery(c)
		if err != nil {
			apierr.Write(c, err)
			return
		}
		s, err := svc.Suggestion(c.Request.Context(), middleware.PrincipalOf(c).UserID, asOf)
		if err != nil {
			apierr.Write(c, err)
			return
		}
		body := apitypes.NextSuggestion{}
		if s.HasNext {
			body.Suggestion = nextSessionBody(s.Suggestion, s.Names)
		}
		c.JSON(http.StatusOK, body)
	}
}

// ExerciseAnalytics answers GET /api/v1/analytics/exercises/{id}.
func ExerciseAnalytics(svc *analyticssvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		asOf, err := asOfQuery(c)
		if err != nil {
			apierr.Write(c, err)
			return
		}
		p, err := svc.Exercise(c.Request.Context(), middleware.PrincipalOf(c).UserID, c.Param("id"), asOf)
		if err != nil {
			apierr.Write(c, err)
			return
		}
		c.JSON(http.StatusOK, exerciseAnalyticsBody(p))
	}
}

func nextSessionBody(s analytics.Suggestion, names analyticssvc.Names) *apitypes.NextSession {
	body := &apitypes.NextSession{
		ExerciseID: s.Exercise.ID, Name: names[s.Exercise.ID], DaysSinceLast: s.DaysSinceLast, LastValue: s.LastValue,
		TargetTotal: s.Total, PerSet: s.PerSet, ReasonKey: string(s.Reason), NotTrainedYet: []apitypes.ExerciseRef{},
	}
	for _, e := range s.NotTrainedYet {
		body.NotTrainedYet = append(body.NotTrainedYet, apitypes.ExerciseRef{ExerciseID: e.ID, Name: names[e.ID]})
	}
	return body
}

func dashboardBody(d analyticssvc.Dashboard) apitypes.Dashboard {
	body := apitypes.Dashboard{
		AsOf: apitypes.Instant(d.AsOfMs), LocalDate: d.LocalDate.String(),
		Insights: make([]apitypes.Insight, 0, len(d.Insights)), DaysSince: make([]apitypes.DaysSince, 0, len(d.Next.Ranking)),
		Weekly:   make([]apitypes.WeekWorkouts, 0, len(d.Weeks)),
		FirstRun: apitypes.FirstRun{HasExercises: d.HasExercises, HasWorkouts: d.HasWorkouts},
	}
	if d.HasNext {
		body.NextSession = nextSessionBody(d.Next, d.Names)
	}
	consistency := d.Consistency
	body.Consistency = apitypes.ConsistencySummary{Last4PerWeek: consistency.Last4PerWeek, Prev4PerWeek: consistency.Prev4PerWeek}
	if g := consistency.LongestGap; g != nil {
		body.Consistency.LongestGapDays, body.Consistency.LongestGapFrom, body.Consistency.LongestGapTo = &g.Days, new(g.From.String()), new(g.To.String())
	}
	for _, card := range d.Insights {
		body.Insights = append(body.Insights, insightBody(card, d.Names, body.Consistency))
	}
	for _, r := range d.Next.Ranking {
		body.DaysSince = append(body.DaysSince, apitypes.DaysSince{
			ExerciseID: r.Exercise.ID, Name: d.Names[r.Exercise.ID], Days: r.DaysSince, LastLocalDate: r.Last.LocalDate.String(), LastValue: r.Last.Value,
		})
	}
	for _, w := range d.Weeks {
		body.Weekly = append(body.Weekly, apitypes.WeekWorkouts{Week: w.Monday.ISOWeek(), Monday: w.Monday.String(), Workouts: w.Workouts, Complete: w.Complete(d.LocalDate)})
	}
	return body
}

// insightBody gives a card the translation keys, parameters and link of 03-analytics.md, "Insight cards".
func insightBody(card analytics.Insight, names analyticssvc.Names, c apitypes.ConsistencySummary) apitypes.Insight {
	body := apitypes.Insight{Kind: string(card.Kind), Priority: card.Priority, Link: apitypes.InsightLink{Params: map[string]string{}}}
	key := "insight." + string(card.Kind) + "."
	id := card.Ranked.Exercise.ID
	switch card.Kind {
	case analytics.InsightLongBreak:
		body.HeadlineKey, body.DetailKey = key+"headline", new(key+"detail")
		body.Params = apitypes.InsightParams{ExerciseID: &id, Exercise: new(names[id]), Days: &card.Ranked.DaysSince, LastValue: &card.Ranked.Last.Value}
		body.Link = apitypes.InsightLink{Route: "exercise", Params: map[string]string{"id": id}}
	case analytics.InsightNewPR:
		body.HeadlineKey, body.DetailKey = key+"headline", new(key+"detail")
		items := make([]apitypes.RecentBest, len(card.PRs))
		for i, pr := range card.PRs {
			items[i] = apitypes.RecentBest{ExerciseID: pr.Exercise.ID, Exercise: names[pr.Exercise.ID], Value: pr.Value, LocalDate: pr.LocalDate.String()}
		}
		body.Params = apitypes.InsightParams{Count: new(len(items)), Items: &items}
		body.Link.Route = "exercises"
	case analytics.InsightPlateau:
		body.HeadlineKey = key + "headline"
		body.Params = apitypes.InsightParams{ExerciseID: &id, Exercise: new(names[id])}
		body.Link = apitypes.InsightLink{Route: "exercise", Params: map[string]string{"id": id}}
	case analytics.InsightConsistency:
		body.HeadlineKey, body.DetailKey = key+"headline_up", new(key+"detail")
		if card.Down {
			body.HeadlineKey = key + "headline_down"
		}
		body.Params = apitypes.InsightParams{
			Last4PerWeek: c.Last4PerWeek, Prev4PerWeek: c.Prev4PerWeek,
			LongestGapDays: c.LongestGapDays, LongestGapFrom: c.LongestGapFrom, LongestGapTo: c.LongestGapTo,
		}
		body.Link.Route = "history"
	}
	return body
}

func exerciseAnalyticsBody(p analyticssvc.ExerciseProgress) apitypes.ExerciseAnalytics {
	body := apitypes.ExerciseAnalytics{
		Exercise: exerciseBody(p.Exercise), Series: make([]apitypes.SeriesPoint, 0, len(p.Points)), SkippedSessions: p.Skipped,
		PRs: apitypes.PersonalRecords{Events: make([]apitypes.PREvent, 0, len(p.PRs))},
		Trend: apitypes.Trend{
			Shown: p.Trend.Reliability != analytics.Insufficient, Reliability: string(p.Trend.Reliability), Sessions: p.Trend.Sessions,
			SpanDays: p.Trend.SpanDays, SlopePerWeek: p.Trend.SlopePerWeek, P25PerWeek: p.Trend.P25PerWeek, P75PerWeek: p.Trend.P75PerWeek,
			RelativePctPerWeek: p.Trend.RelativePctPerWeek,
		},
		Plateau: apitypes.PlateauNow{Status: string(p.Plateau)},
		Gaps:    apitypes.ExerciseGaps{Events: make([]apitypes.GapEvent, 0, len(p.Gaps.Long)), EventCount: len(p.GapEffect.Events)},
		Weekly:  make([]apitypes.ExerciseWeek, 0, len(p.Weeks)),
	}
	for _, e := range p.PRs {
		body.PRs.Events = append(body.PRs.Events, apitypes.PREvent{LocalDate: e.LocalDate.String(), Value: e.Value, FirstSession: e.First})
	}
	if n := len(body.PRs.Events); n > 0 {
		body.PRs.Current = &body.PRs.Events[n-1]
	}
	for i, pt := range p.Points {
		body.Series = append(body.Series, apitypes.SeriesPoint{WorkoutID: pt.WorkoutID, LocalDate: pt.LocalDate.String(), Value: pt.Value, WorkSets: pt.WorkSets, IsPR: p.IsPR[i]})
	}
	if p.PlateauSince != nil {
		body.Plateau.SinceLocalDate = new(p.PlateauSince.String())
	}
	for _, g := range p.Gaps.Long {
		body.Gaps.Events = append(body.Gaps.Events, apitypes.GapEvent{
			From: g.From.String(), To: g.To.String(), Days: g.Days, ValueBefore: g.Before, ValueAfter: g.After, Delta: g.Delta, DeltaPct: g.DeltaPct,
		})
	}
	if p.GapEffect.AggregateShown {
		body.Gaps.Aggregate = &apitypes.GapAggregate{
			MedianPctAfterLongGap: p.GapEffect.MedianPctAfterLongGap, MedianPctAfterNormalGap: p.GapEffect.MedianPctAfterNormalGap,
		}
	}
	for _, w := range p.Weeks {
		body.Weekly = append(body.Weekly, apitypes.ExerciseWeek{
			Week: w.Monday.ISOWeek(), Monday: w.Monday.String(), Reps: w.Totals[p.Exercise.ID], Sets: w.Sets, LoadVolumeG: w.LoadVolumeG,
		})
	}
	if p.Trained {
		body.DaysSince = &p.DaysSince
		last := p.Points[len(p.Points)-1].Value
		body.NextTarget = nextSessionBody(analytics.Suggestion{
			Exercise: analytics.Exercise{ID: p.Exercise.ID}, DaysSinceLast: p.DaysSince, LastValue: last, Target: p.Next,
		}, analyticssvc.Names{p.Exercise.ID: p.Exercise.Name})
	}
	return body
}

// WorkoutSummary answers GET /api/v1/workouts/{id}/summary.
func WorkoutSummary(svc *analyticssvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		s, err := svc.WorkoutSummary(c.Request.Context(), middleware.PrincipalOf(c).UserID, c.Param("id"))
		if err != nil {
			apierr.Write(c, err)
			return
		}
		body := apitypes.WorkoutSummaryReport{WorkoutID: s.WorkoutID, Items: make([]apitypes.SessionVsLast, len(s.Items))}
		for i, item := range s.Items {
			body.Items[i] = apitypes.SessionVsLast{
				ExerciseID: item.ExerciseID, Name: item.Name, Value: item.Value, PreviousValue: item.PreviousValue,
				Delta: item.Delta, PreviousBest: item.PreviousBest, IsPR: item.IsPR,
			}
		}
		c.JSON(http.StatusOK, body)
	}
}
