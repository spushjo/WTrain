package apitypes

// Dashboard is the Today screen's analytics as of an instant (04-api.md, "Shapes").
type Dashboard struct {
	AsOf        string             `json:"as_of" example:"2026-12-13T09:00:00.000Z"`
	LocalDate   string             `json:"local_date" example:"2026-12-13"`
	NextSession *NextSession       `json:"next_session"`
	Insights    []Insight          `json:"insights"`
	DaysSince   []DaysSince        `json:"days_since"`
	Consistency ConsistencySummary `json:"consistency"`
	Weekly      []WeekWorkouts     `json:"weekly"`
	FirstRun    FirstRun           `json:"first_run"`
}

// Insight is one dashboard card after the next session (03-analytics.md, "Insight cards").
type Insight struct {
	Kind        string        `json:"kind" example:"plateau"`
	Priority    int           `json:"priority" example:"4"`
	HeadlineKey string        `json:"headline_key" example:"insight.plateau.headline"`
	DetailKey   *string       `json:"detail_key" example:"insight.long_break.detail"`
	Params      InsightParams `json:"params"`
	Link        InsightLink   `json:"link"`
}

// InsightParams are a card's copy parameters; the ones its kind does not use are null.
type InsightParams struct {
	ExerciseID     *string       `json:"exercise_id" example:"019a0f3f-0000-7000-8000-000000000002"`
	Exercise       *string       `json:"exercise" example:"Bar dip"`
	Days           *int          `json:"days" example:"15"`
	LastValue      *int64        `json:"last_value" example:"49"`
	Count          *int          `json:"count" example:"3"`
	Items          *[]RecentBest `json:"items"`
	Last4PerWeek   *float64      `json:"last4_per_week" example:"1.5"`
	Prev4PerWeek   *float64      `json:"prev4_per_week" example:"3"`
	LongestGapDays *int          `json:"longest_gap_days" example:"17"`
	LongestGapFrom *string       `json:"longest_gap_from" example:"2026-11-13"`
	LongestGapTo   *string       `json:"longest_gap_to" example:"2026-11-30"`
}

// RecentBest is an exercise's new best of the last 14 days.
type RecentBest struct {
	ExerciseID string `json:"exercise_id" example:"019a0f3f-0000-7000-8000-000000000003"`
	Exercise   string `json:"exercise" example:"Pistol squat"`
	Value      int64  `json:"value" example:"22"`
	LocalDate  string `json:"local_date" example:"2026-12-09"`
}

// InsightLink is the screen that shows a card's evidence: a route name of 05-ux-and-design.md and its parameters.
type InsightLink struct {
	Route  string            `json:"route" example:"exercise"`
	Params map[string]string `json:"params"`
}

// DaysSince is M-04 for one trained, active exercise.
type DaysSince struct {
	ExerciseID    string `json:"exercise_id" example:"019a0f3f-0000-7000-8000-000000000001"`
	Name          string `json:"name" example:"Pull-up"`
	Days          int    `json:"days" example:"9"`
	LastLocalDate string `json:"last_local_date" example:"2026-12-04"`
	LastValue     int64  `json:"last_value" example:"39"`
}

// ConsistencySummary is M-06; a field is null until its minimum data is met.
type ConsistencySummary struct {
	Last4PerWeek   *float64 `json:"last4_per_week" example:"1.5"`
	Prev4PerWeek   *float64 `json:"prev4_per_week" example:"3"`
	LongestGapDays *int     `json:"longest_gap_days" example:"17"`
	LongestGapFrom *string  `json:"longest_gap_from" example:"2026-11-13"`
	LongestGapTo   *string  `json:"longest_gap_to" example:"2026-11-30"`
}

// WeekWorkouts is the number of workouts in one ISO week.
type WeekWorkouts struct {
	Week     string `json:"week" example:"2026-W50"`
	Monday   string `json:"monday" example:"2026-12-07"`
	Workouts int    `json:"workouts" example:"3"`
	Complete bool   `json:"complete" example:"false"`
}

// FirstRun is what the first-run checklist ticks.
type FirstRun struct {
	HasExercises bool `json:"has_exercises" example:"true"`
	HasWorkouts  bool `json:"has_workouts" example:"true"`
}

// NextSuggestion is the answer of GET /api/v1/suggestions/next; null while nothing is trained.
type NextSuggestion struct {
	Suggestion *NextSession `json:"suggestion"`
}

// ExerciseAnalytics is one exercise's progress as of an instant (04-api.md, "Shapes").
type ExerciseAnalytics struct {
	Exercise        Exercise        `json:"exercise"`
	Series          []SeriesPoint   `json:"series"`
	SkippedSessions int             `json:"skipped_sessions" example:"0"`
	PRs             PersonalRecords `json:"prs"`
	Trend           Trend           `json:"trend"`
	Plateau         PlateauNow      `json:"plateau"`
	Gaps            ExerciseGaps    `json:"gaps"`
	Weekly          []ExerciseWeek  `json:"weekly"`
	DaysSince       *int            `json:"days_since" example:"9"`
	NextTarget      *NextSession    `json:"next_target"`
}

// SeriesPoint is a session with a value (M-01) and its work sets; is_pr marks a PR after the first session (M-02).
type SeriesPoint struct {
	WorkoutID string `json:"workout_id" example:"019a0f40-0000-7000-8000-000000000001"`
	LocalDate string `json:"local_date" example:"2026-12-04"`
	Value     int64  `json:"value" example:"39"`
	WorkSets  int    `json:"work_sets" example:"5"`
	IsPR      bool   `json:"is_pr" example:"true"`
}

// PersonalRecords is M-02: every PR event, the first session as the baseline, and the current PR.
type PersonalRecords struct {
	Events  []PREvent `json:"events"`
	Current *PREvent  `json:"current"`
}

// PREvent is a session that beat every earlier one.
type PREvent struct {
	LocalDate    string `json:"local_date" example:"2026-12-04"`
	Value        int64  `json:"value" example:"39"`
	FirstSession bool   `json:"first_session" example:"false"`
}

// Trend is M-03; the rates are null while it is not shown.
type Trend struct {
	Shown              bool     `json:"shown" example:"true"`
	Reliability        string   `json:"reliability" example:"established"`
	Sessions           int      `json:"sessions" example:"13"`
	SpanDays           int      `json:"span_days" example:"67"`
	SlopePerWeek       *float64 `json:"slope_per_week" example:"1.151"`
	P25PerWeek         *float64 `json:"p25_per_week" example:"0.714"`
	P75PerWeek         *float64 `json:"p75_per_week" example:"1.4"`
	RelativePctPerWeek *float64 `json:"relative_pct_per_week" example:"3.29"`
}

// PlateauNow is M-07 at the latest session; since_local_date is the date of the last PR while on a plateau.
type PlateauNow struct {
	Status         string  `json:"status" example:"plateau"`
	SinceLocalDate *string `json:"since_local_date" example:"2026-11-06"`
}

// ExerciseGaps is M-08: this exercise's long gaps, and the aggregate over every exercise once it has
// enough events.
type ExerciseGaps struct {
	Events     []GapEvent    `json:"events"`
	EventCount int           `json:"event_count" example:"4"`
	Aggregate  *GapAggregate `json:"aggregate"`
}

// GapEvent is one long gap and the change in session value across it.
type GapEvent struct {
	From        string   `json:"from" example:"2026-11-13"`
	To          string   `json:"to" example:"2026-11-30"`
	Days        int      `json:"days" example:"17"`
	ValueBefore int64    `json:"value_before" example:"38"`
	ValueAfter  int64    `json:"value_after" example:"37"`
	Delta       int64    `json:"delta" example:"-1"`
	DeltaPct    *float64 `json:"delta_pct" example:"-2.6"`
}

// GapAggregate is the median percent change after long gaps against the one after other gaps.
type GapAggregate struct {
	MedianPctAfterLongGap   *float64 `json:"median_pct_after_long_gap" example:"-8.7"`
	MedianPctAfterNormalGap *float64 `json:"median_pct_after_normal_gap" example:"4.2"`
}

// ExerciseWeek is M-05 of one exercise in one ISO week; reps is the sum of its session values.
type ExerciseWeek struct {
	Week        string `json:"week" example:"2026-W49"`
	Monday      string `json:"monday" example:"2026-11-30"`
	Reps        int64  `json:"reps" example:"76"`
	Sets        int    `json:"sets" example:"10"`
	LoadVolumeG int64  `json:"load_volume_g" example:"50000"`
}

// WorkoutSummaryReport is M-10 for every exercise of one workout, in position order (04-api.md, "Shapes").
type WorkoutSummaryReport struct {
	WorkoutID string          `json:"workout_id" example:"019a0f40-0000-7000-8000-000000000001"`
	Items     []SessionVsLast `json:"items"`
}

// SessionVsLast is one exercise of a workout against its session before; null where there is nothing to compare.
type SessionVsLast struct {
	ExerciseID    string `json:"exercise_id" example:"019a0f3f-0000-7000-8000-000000000001"`
	Name          string `json:"name" example:"Pull-up"`
	Value         *int64 `json:"value" example:"40"`
	PreviousValue *int64 `json:"previous_value" example:"39"`
	Delta         *int64 `json:"delta" example:"1"`
	PreviousBest  *int64 `json:"previous_best" example:"39"`
	IsPR          bool   `json:"is_pr" example:"true"`
}
