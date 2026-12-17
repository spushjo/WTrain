package apitypes

// Prefill is what the Log screen fills an exercise's next sets with (04-api.md, "Shapes").
type Prefill struct {
	Source      string       `json:"source" example:"target"`
	Last        *PrefillLast `json:"last"`
	Sets        []PrefillSet `json:"sets"`
	RestTargetS int          `json:"rest_target_s" example:"120"`
	Target      *NextSession `json:"target"`
}

// PrefillLast is the session the prefill was planned from.
type PrefillLast struct {
	WorkoutID string     `json:"workout_id" example:"019a0f40-0000-7000-8000-000000000001"`
	StartedAt string     `json:"started_at" example:"2026-12-04T04:15:00.000Z"`
	Sets      []SetEntry `json:"sets"`
}

// PrefillSet is one planned set; a value the plan leaves to the owner is null.
type PrefillSet struct {
	Position   int    `json:"position" example:"0"`
	Reps       *int   `json:"reps" example:"8"`
	DurationMs *int64 `json:"duration_ms" example:"45000"`
	LoadG      *int64 `json:"load_g" example:"10000"`
	Side       string `json:"side" example:"none"`
}

// NextSession is NS-1 and NS-2 for one exercise (03-analytics.md).
type NextSession struct {
	ExerciseID    string        `json:"exercise_id" example:"019a0f3f-0000-7000-8000-000000000001"`
	Name          string        `json:"name" example:"Pull-up"`
	DaysSinceLast int           `json:"days_since_last" example:"9"`
	LastValue     int64         `json:"last_value" example:"39"`
	TargetTotal   int64         `json:"target_total" example:"40"`
	PerSet        []int64       `json:"per_set"`
	ReasonKey     string        `json:"reason_key" example:"ns.reason.last_plus_one"`
	NotTrainedYet []ExerciseRef `json:"not_trained_yet"`
}

// ExerciseRef names an exercise.
type ExerciseRef struct {
	ExerciseID string `json:"exercise_id" example:"019a0f3f-0000-7000-8000-000000000002"`
	Name       string `json:"name" example:"Plank"`
}
