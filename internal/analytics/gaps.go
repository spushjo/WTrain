package analytics

import (
	"slices"
	"strconv"
)

// LongGap is a pair of consecutive sessions at least LongGapDays apart (M-08).
type LongGap struct {
	ExerciseID string
	From, To   Date
	Days       int
	Before     int64
	After      int64
	Delta      int64
	DeltaPct   *float64 // one decimal, as the aggregate pools rounded values; nil from a value of 0
}

// ExerciseGaps is M-08 for one exercise; MedianDays and MaxDays are 0 without a gap.
type ExerciseGaps struct {
	ExerciseID string
	Days       []int
	MedianDays float64
	MaxDays    int
	Long       []LongGap
	normalPcts []float64
}

// Gaps is M-08 for one exercise's sessions.
func Gaps(exerciseID string, points []Point) ExerciseGaps {
	g := ExerciseGaps{ExerciseID: exerciseID}
	if len(points) < 2 {
		return g
	}
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		days := b.LocalDate.Sub(a.LocalDate)
		g.Days = append(g.Days, days)
		var pct *float64
		if a.Value != 0 {
			v := round1(100 * float64(b.Value-a.Value) / float64(a.Value))
			pct = &v
		}
		if days < LongGapDays {
			if pct != nil {
				g.normalPcts = append(g.normalPcts, *pct)
			}
			continue
		}
		g.Long = append(g.Long, LongGap{
			ExerciseID: exerciseID, From: a.LocalDate, To: b.LocalDate, Days: days,
			Before: a.Value, After: b.Value, Delta: b.Value - a.Value, DeltaPct: pct,
		})
	}
	days := make([]float64, len(g.Days))
	for i, d := range g.Days {
		days[i] = float64(d)
	}
	g.MedianDays = quantiles(days, 0.5)[0]
	g.MaxDays = slices.Max(g.Days)
	return g
}

// GapEffectResult is M-08's aggregate over every exercise; a median is nil without a pair to take it from.
type GapEffectResult struct {
	Events                  []LongGap
	AggregateShown          bool
	MedianPctAfterLongGap   *float64
	MedianPctAfterNormalGap *float64
}

// GapEffect pools the exercises' gaps, in percent because reps and seconds cannot be added.
func GapEffect(exercises []ExerciseGaps) GapEffectResult {
	var r GapEffectResult
	var longPcts, normalPcts []float64
	for _, g := range exercises {
		r.Events = append(r.Events, g.Long...)
		for _, l := range g.Long {
			if l.DeltaPct != nil {
				longPcts = append(longPcts, *l.DeltaPct)
			}
		}
		normalPcts = append(normalPcts, g.normalPcts...)
	}
	r.AggregateShown = len(r.Events) >= GapEffectMinEvents
	r.MedianPctAfterLongGap = roundedMedian(longPcts)
	r.MedianPctAfterNormalGap = roundedMedian(normalPcts)
	return r
}

func roundedMedian(values []float64) *float64 {
	if len(values) == 0 {
		return nil
	}
	m := round1(quantiles(values, 0.5)[0])
	return &m
}

// round1 rounds to one decimal from the exact binary value, ties to even, as Python's round() does
// in the reference, so the pooled medians match it.
func round1(x float64) float64 {
	r, _ := strconv.ParseFloat(strconv.FormatFloat(x, 'f', 1, 64), 64)
	return r
}
