package model

// Workout is one training session, dated in the zone it was done in (ADR-0005).
type Workout struct {
	ID          string `gorm:"primaryKey"`
	UserID      string
	StartedAtMs int64
	TimeZone    string
	EndedAtMs   *int64
	BodyweightG *int64 `gorm:"column:bodyweight_g"`
	Notes       string
	CreatedAtMs int64
	UpdatedAtMs int64
}

// WorkoutExercise is one exercise done inside a workout, in position order.
type WorkoutExercise struct {
	ID          string `gorm:"primaryKey"`
	UserID      string
	WorkoutID   string
	ExerciseID  string
	Position    int
	RestTargetS *int `gorm:"column:rest_target_s"`
	Notes       string
	CreatedAtMs int64
	UpdatedAtMs int64
}

// SetEntry is one performed set; which of reps and duration_ms is set follows the exercise (I-06, I-07).
type SetEntry struct {
	ID                string `gorm:"primaryKey"`
	UserID            string
	WorkoutExerciseID string
	Position          int
	Kind              string
	Reps              *int
	DurationMs        *int64
	LoadG             *int64 `gorm:"column:load_g"`
	Side              string
	Rir               *int
	CompletedAtMs     *int64
	CreatedAtMs       int64
	UpdatedAtMs       int64
}
