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
