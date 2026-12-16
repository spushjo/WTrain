package analytics

// SessionValue is M-01 over a session's sets; false when the value is undefined.
func SessionValue(ex Exercise, sets []Set) (int64, bool) {
	totals := map[Side]int64{}
	work := 0
	for _, s := range sets {
		if s.Kind != KindWork {
			continue
		}
		work++
		measured := s.Reps
		if ex.Measure == MeasureTime {
			measured = s.DurationMS
		}
		if measured == nil {
			return 0, false
		}
		if s.Side == SideEach {
			totals[SideLeft] += *measured
			totals[SideRight] += *measured
		} else {
			totals[s.Side] += *measured
		}
	}
	if work == 0 {
		return 0, false
	}
	value := totals[SideNone]
	if ex.Laterality == Unilateral {
		value = min(totals[SideLeft], totals[SideRight])
	}
	if ex.Measure == MeasureTime {
		value /= 1000
	}
	return value, true
}
