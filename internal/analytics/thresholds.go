package analytics

// Thresholds of 03-analytics.md, "Thresholds", mirrored in tools/reference/reference.py.
const (
	MinSessionsTrend    = 6
	MinSpanDaysTrend    = 21
	EstablishedSessions = 10
	PlateauWindow       = 3
	PlateauMinSessions  = 4
	LongGapDays         = 14
	GapEffectMinEvents  = 3
	ConsistencyWeeks    = 4
	RotationMinEligible = 6
	RecentPRDays        = 14
)
