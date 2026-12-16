package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/service/workoutsvc"
	"github.com/spushjo/wtrain/internal/web/apierr"
	"github.com/spushjo/wtrain/internal/web/apitypes"
	"github.com/spushjo/wtrain/internal/web/middleware"
)

// GetPrefill answers GET /api/v1/exercises/{id}/prefill.
func GetPrefill(workouts *workoutsvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		asOf, err := asOfQuery(c)
		if err != nil {
			apierr.Write(c, err)
			return
		}
		p, err := workouts.Prefill(c.Request.Context(), middleware.PrincipalOf(c).UserID, c.Param("id"), asOf)
		if err != nil {
			apierr.Write(c, err)
			return
		}
		c.JSON(http.StatusOK, prefillBody(p))
	}
}

// asOfQuery is the optional as_of instant (04-api.md, "Conventions"); nil leaves it to the service's clock.
func asOfQuery(c *gin.Context) (*int64, error) {
	raw, ok := c.GetQuery("as_of")
	if !ok {
		return nil, nil
	}
	ms, err := apitypes.ParseInstant(raw)
	if err != nil {
		return nil, apierr.BadRequest("as_of must be an RFC 3339 instant.")
	}
	return &ms, nil
}

func prefillBody(p workoutsvc.Prefill) apitypes.Prefill {
	body := apitypes.Prefill{Source: p.Source, Sets: make([]apitypes.PrefillSet, 0, len(p.Sets)), RestTargetS: p.RestTargetS}
	for _, s := range p.Sets {
		body.Sets = append(body.Sets, apitypes.PrefillSet{Position: s.Position, Reps: s.Reps, DurationMs: s.DurationMs, LoadG: s.LoadG, Side: s.Side})
	}
	if p.Last != nil {
		last := &apitypes.PrefillLast{WorkoutID: p.Last.WorkoutID, StartedAt: apitypes.Instant(p.Last.StartedAtMs), Sets: make([]apitypes.SetEntry, 0, len(p.Last.Sets))}
		for _, s := range p.Last.Sets {
			last.Sets = append(last.Sets, setBody(s))
		}
		body.Last = last
	}
	if t := p.Target; t != nil {
		// A single exercise's target has no ranking, so nothing is left untrained beside it.
		body.Target = &apitypes.NextSession{
			ExerciseID: t.ExerciseID, Name: t.Name, DaysSinceLast: t.DaysSinceLast, LastValue: t.LastValue,
			TargetTotal: t.Total, PerSet: t.PerSet, ReasonKey: string(t.Reason), NotTrainedYet: []apitypes.ExerciseRef{},
		}
	}
	return body
}
