package analytics

import (
	"math"
	"slices"
)

type Reliability string

const (
	Insufficient Reliability = "insufficient"
	Tentative    Reliability = "tentative"
	Established  Reliability = "established"
)

// TrendResult is M-03; the rates are nil while the trend is insufficient.
type TrendResult struct {
	Sessions           int
	SpanDays           int
	Pairs              int
	Reliability        Reliability
	SlopePerWeek       *float64
	P25PerWeek         *float64
	P75PerWeek         *float64
	RelativePctPerWeek *float64 // also nil when the median value is 0
}

// Trend is M-03: the Theil-Sen slope per week with its type-7 quartiles.
func Trend(points []Point) TrendResult {
	n := len(points)
	r := TrendResult{Sessions: n, Reliability: Insufficient}
	if n == 0 {
		return r
	}
	r.SpanDays = points[n-1].LocalDate.Sub(points[0].LocalDate)
	slopes := make([]float64, 0, n*(n-1)/2)
	for i, a := range points {
		for _, b := range points[i+1:] {
			if days := b.LocalDate.Sub(a.LocalDate); days != 0 {
				slopes = append(slopes, float64(b.Value-a.Value)/float64(days))
			}
		}
	}
	r.Pairs = len(slopes)
	if n < MinSessionsTrend || r.SpanDays < MinSpanDaysTrend {
		return r
	}
	r.Reliability = Tentative
	if n >= EstablishedSessions {
		r.Reliability = Established
	}
	q := quantiles(slopes, 0.25, 0.5, 0.75)
	p25, slope, p75 := 7*q[0], 7*q[1], 7*q[2]
	r.P25PerWeek, r.SlopePerWeek, r.P75PerWeek = &p25, &slope, &p75
	if m := medianValue(points); m != 0 {
		relative := 100 * slope / m
		r.RelativePctPerWeek = &relative
	}
	return r
}

func medianValue(points []Point) float64 {
	values := make([]float64, len(points))
	for i, p := range points {
		values[i] = float64(p.Value)
	}
	return quantiles(values, 0.5)[0]
}

// quantiles are the Hyndman-Fan type-7 percentiles of s for ascending ps (0.5 is the median); s is
// reordered. Selection, not a sort, keeps 5 000 workouts' pairwise slopes inside the latency budget.
func quantiles(s []float64, ps ...float64) []float64 {
	out := make([]float64, len(ps))
	from := 0
	for k, p := range ps {
		h := float64(len(s)-1) * p
		lo := int(math.Floor(h))
		selectNth(s[from:], lo-from)
		out[k] = s[lo]
		if frac := h - float64(lo); frac > 0 {
			out[k] += frac * (slices.Min(s[lo+1:]) - s[lo])
		}
		from = lo
	}
	return out
}

// selectNth reorders s so that s[k] is its k-th smallest value, with no larger value before it and
// no smaller one after it (Hoare's selection).
func selectNth(s []float64, k int) {
	lo, hi := 0, len(s)-1
	for lo < hi {
		pivot := s[lo+(hi-lo)/2]
		i, j := lo, hi
		for i <= j {
			for s[i] < pivot {
				i++
			}
			for s[j] > pivot {
				j--
			}
			if i <= j {
				s[i], s[j] = s[j], s[i]
				i++
				j--
			}
		}
		switch {
		case k <= j:
			hi = j
		case k >= i:
			lo = i
		default:
			return
		}
	}
}
