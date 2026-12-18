package apitypes

import (
	"math"
	"slices"
	"strconv"
	"unicode/utf8"

	"github.com/google/uuid"
)

// WorkoutPut is the body of PUT /api/v1/workouts/{id}; a field left out is stored empty (ADR-0008).
type WorkoutPut struct {
	StartedAt   string  `json:"started_at" example:"2026-12-13T06:20:00.000Z"`
	TimeZone    string  `json:"time_zone" example:"Europe/Istanbul"`
	EndedAt     *string `json:"ended_at,omitempty" example:"2026-12-13T07:05:00.000Z"`
	BodyweightG *int64  `json:"bodyweight_g,omitempty" example:"78500"`
	Notes       *string `json:"notes,omitempty" example:"Felt strong" maxLength:"2000"`
}

// WorkoutPatch is the body of PATCH /api/v1/workouts/{id}; a field left out keeps its value. The time zone
// is not among them: it is fixed when the workout is created (05-ux-and-design.md, "Workout").
type WorkoutPatch struct {
	StartedAt   *string `json:"started_at,omitempty" example:"2026-12-13T06:20:00.000Z"`
	EndedAt     *string `json:"ended_at,omitempty" example:"2026-12-13T07:05:00.000Z"`
	BodyweightG *int64  `json:"bodyweight_g,omitempty" example:"78500"`
	Notes       *string `json:"notes,omitempty" example:"Felt strong" maxLength:"2000"`
}

// Workout is one training session with its exercises in position order (04-api.md, "Shapes").
type Workout struct {
	ID          string            `json:"id" example:"019a0f40-0000-7000-8000-000000000001"`
	StartedAt   string            `json:"started_at" example:"2026-12-13T06:20:00.000Z"`
	TimeZone    string            `json:"time_zone" example:"Europe/Istanbul"`
	LocalDate   string            `json:"local_date" example:"2026-12-13"`
	EndedAt     *string           `json:"ended_at" example:"2026-12-13T07:05:00.000Z"`
	BodyweightG *int64            `json:"bodyweight_g" example:"78500"`
	Notes       string            `json:"notes" example:"Felt strong"`
	Exercises   []WorkoutExercise `json:"exercises"`
	CreatedAt   string            `json:"created_at" example:"2026-12-13T06:20:00.000Z"`
	UpdatedAt   string            `json:"updated_at" example:"2026-12-13T06:20:00.000Z"`
}

// WorkoutList is a page of GET /api/v1/workouts, newest first; next_cursor is null on the last page.
type WorkoutList struct {
	Items      []WorkoutSummary `json:"items"`
	NextCursor *string          `json:"next_cursor" example:"eyJ0IjoxNzk3MTUwMDAwMDAwLCJpZCI6IjAxOWEwZjQwLTAwMDAtNzAwMC04MDAwLTAwMDAwMDAwMDAwMSJ9"`
}

// WorkoutSummary is one row of the history: the workout and each exercise's total (04-api.md, "Shapes").
type WorkoutSummary struct {
	ID        string                   `json:"id" example:"019a0f40-0000-7000-8000-000000000001"`
	StartedAt string                   `json:"started_at" example:"2026-12-13T06:20:00.000Z"`
	TimeZone  string                   `json:"time_zone" example:"Europe/Istanbul"`
	LocalDate string                   `json:"local_date" example:"2026-12-13"`
	EndedAt   *string                  `json:"ended_at" example:"2026-12-13T07:05:00.000Z"`
	Exercises []WorkoutSummaryExercise `json:"exercises"`
}

// WorkoutSummaryExercise is one exercise of a listed workout: its M-01 value and its number of work sets.
type WorkoutSummaryExercise struct {
	ExerciseID   string `json:"exercise_id" example:"019a0f3f-0000-7000-8000-000000000001"`
	Name         string `json:"name" example:"Pull-up"`
	SessionValue *int64 `json:"session_value" example:"40"`
	WorkSets     int    `json:"work_sets" example:"5"`
}

// ActiveWorkout is the answer of GET /api/v1/workouts/active.
type ActiveWorkout struct {
	Workout *Workout `json:"workout"`
}

// WorkoutExercisePut is the body of PUT /api/v1/workout-exercises/{id}.
type WorkoutExercisePut struct {
	WorkoutID   string  `json:"workout_id" example:"019a0f40-0000-7000-8000-000000000001"`
	ExerciseID  string  `json:"exercise_id" example:"019a0f3f-0000-7000-8000-000000000001"`
	Position    int     `json:"position" example:"0"`
	RestTargetS *int    `json:"rest_target_s,omitempty" example:"90"`
	Notes       *string `json:"notes,omitempty" example:"Narrow grip" maxLength:"1000"`
}

// WorkoutExercise is one exercise done in a workout; session_value is M-01 of its sets.
type WorkoutExercise struct {
	ID           string     `json:"id" example:"019a0f41-0000-7000-8000-000000000001"`
	WorkoutID    string     `json:"workout_id" example:"019a0f40-0000-7000-8000-000000000001"`
	ExerciseID   string     `json:"exercise_id" example:"019a0f3f-0000-7000-8000-000000000001"`
	ExerciseName string     `json:"exercise_name" example:"Pull-up"`
	Position     int        `json:"position" example:"0"`
	RestTargetS  *int       `json:"rest_target_s" example:"90"`
	Notes        string     `json:"notes" example:"Narrow grip"`
	Sets         []SetEntry `json:"sets"`
	SessionValue *int64     `json:"session_value" example:"40"`
}

// SetPut is the body of PUT /api/v1/sets/{id}; every key is sent, null where the dictionary allows it.
type SetPut struct {
	WorkoutExerciseID string  `json:"workout_exercise_id" example:"019a0f41-0000-7000-8000-000000000001"`
	Position          int     `json:"position" example:"0"`
	Kind              string  `json:"kind" example:"work"`
	Reps              *int    `json:"reps" example:"8"`
	DurationMs        *int64  `json:"duration_ms" example:"45000"`
	LoadG             *int64  `json:"load_g" example:"10000"`
	Side              string  `json:"side" example:"none"`
	Rir               *int    `json:"rir" example:"2"`
	CompletedAt       *string `json:"completed_at" example:"2026-12-13T06:24:10.000Z"`
}

// SetEntry is one performed set (01-domain-model.md, "set_entry").
type SetEntry struct {
	ID                string  `json:"id" example:"019a0f42-0000-7000-8000-000000000001"`
	WorkoutExerciseID string  `json:"workout_exercise_id" example:"019a0f41-0000-7000-8000-000000000001"`
	Position          int     `json:"position" example:"0"`
	Kind              string  `json:"kind" example:"work"`
	Reps              *int    `json:"reps" example:"8"`
	DurationMs        *int64  `json:"duration_ms" example:"45000"`
	LoadG             *int64  `json:"load_g" example:"10000"`
	Side              string  `json:"side" example:"none"`
	Rir               *int    `json:"rir" example:"2"`
	CompletedAt       *string `json:"completed_at" example:"2026-12-13T06:24:10.000Z"`
	CreatedAt         string  `json:"created_at" example:"2026-12-13T06:24:10.000Z"`
	UpdatedAt         string  `json:"updated_at" example:"2026-12-13T06:24:10.000Z"`
}

// The dictionary's limits (01-domain-model.md, "workout", "workout_exercise" and "set_entry").
const (
	minBodyweightG, maxBodyweightG = 20_000, 400_000
	workoutNotesMaxLength          = 2000
	entryNotesMaxLength            = 1000
	maxReps                        = 1000
	maxDurationMs                  = 86_400_000
	maxLoadG                       = 1_000_000
	maxRir                         = 10
)

// IsClientID reports whether id is a UUID in canonical lower-case form, as clients must send it (ADR-0008).
func IsClientID(id string) bool {
	u, err := uuid.Parse(id)
	return err == nil && u.String() == id
}

// Validate checks the workout against 01-domain-model.md; the end must not precede the start (I-03).
func (r WorkoutPut) Validate() []FieldError {
	var f fieldErrors
	started, startErr := ParseInstant(r.StartedAt)
	if r.BodyweightG != nil && (*r.BodyweightG < minBodyweightG || *r.BodyweightG > maxBodyweightG) {
		f.outOfRange("bodyweight_g", minBodyweightG, maxBodyweightG)
	}
	if r.EndedAt != nil {
		switch ended, err := ParseInstant(*r.EndedAt); {
		case err != nil:
			f.add("ended_at", "invalid_format", map[string]string{})
		case startErr == nil && ended < started:
			f.add("ended_at", "too_early", map[string]string{"min": r.StartedAt})
		}
	}
	f.maxLength("notes", r.Notes, workoutNotesMaxLength)
	switch {
	case r.StartedAt == "":
		f.add("started_at", "required", map[string]string{})
	case startErr != nil:
		f.add("started_at", "invalid_format", map[string]string{})
	}
	switch {
	case r.TimeZone == "":
		f.add("time_zone", "required", map[string]string{})
	case !validZone(r.TimeZone):
		f.add("time_zone", "invalid_format", map[string]string{})
	}
	return f
}

// Validate checks each value sent against 01-domain-model.md; the service checks I-03 against the stored
// start and end.
func (r WorkoutPatch) Validate() []FieldError {
	var f fieldErrors
	if r.BodyweightG != nil && (*r.BodyweightG < minBodyweightG || *r.BodyweightG > maxBodyweightG) {
		f.outOfRange("bodyweight_g", minBodyweightG, maxBodyweightG)
	}
	f.instant("ended_at", r.EndedAt)
	f.maxLength("notes", r.Notes, workoutNotesMaxLength)
	f.instant("started_at", r.StartedAt)
	return f
}

// Validate checks the workout exercise against 01-domain-model.md; the service checks that its workout
// and exercise are the owner's (I-02).
func (r WorkoutExercisePut) Validate() []FieldError {
	var f fieldErrors
	f.id("exercise_id", r.ExerciseID)
	f.maxLength("notes", r.Notes, entryNotesMaxLength)
	if r.Position < 0 {
		f.outOfRange("position", 0, math.MaxInt32)
	}
	if r.RestTargetS != nil && (*r.RestTargetS < minRestS || *r.RestTargetS > maxRestS) {
		f.outOfRange("rest_target_s", minRestS, maxRestS)
	}
	f.id("workout_id", r.WorkoutID)
	return f
}

// Validate checks the set against 01-domain-model.md; the service checks it against its exercise (I-05 to
// I-08) and that its workout exercise is the owner's (I-02).
func (r SetPut) Validate() []FieldError {
	var f fieldErrors
	if r.CompletedAt != nil {
		if _, err := ParseInstant(*r.CompletedAt); err != nil {
			f.add("completed_at", "invalid_format", map[string]string{})
		}
	}
	if r.DurationMs != nil && (*r.DurationMs < 0 || *r.DurationMs > maxDurationMs) {
		f.outOfRange("duration_ms", 0, maxDurationMs)
	}
	f.oneOf("kind", r.Kind, "work", "warmup")
	if r.LoadG != nil && (*r.LoadG < 0 || *r.LoadG > maxLoadG) {
		f.outOfRange("load_g", 0, maxLoadG)
	}
	if r.Position < 0 {
		f.outOfRange("position", 0, math.MaxInt32)
	}
	if r.Reps != nil && (*r.Reps < 0 || *r.Reps > maxReps) {
		f.outOfRange("reps", 0, maxReps)
	}
	if r.Rir != nil && (*r.Rir < 0 || *r.Rir > maxRir) {
		f.outOfRange("rir", 0, maxRir)
	}
	f.oneOf("side", r.Side, "none", "each", "left", "right")
	f.id("workout_exercise_id", r.WorkoutExerciseID)
	return f
}

// fieldErrors collects field errors; callers add them in field name order (04-api.md, "Error envelope").
type fieldErrors []FieldError

func (f *fieldErrors) add(field, code string, params map[string]string) {
	*f = append(*f, FieldError{Field: field, Code: code, Params: params})
}

func (f *fieldErrors) outOfRange(field string, lo, hi int) {
	f.add(field, "out_of_range", map[string]string{"min": strconv.Itoa(lo), "max": strconv.Itoa(hi)})
}

func (f *fieldErrors) maxLength(field string, v *string, hi int) {
	if v != nil && utf8.RuneCountInString(*v) > hi {
		f.add(field, "too_long", map[string]string{"max": strconv.Itoa(hi)})
	}
}

func (f *fieldErrors) instant(field string, v *string) {
	if v == nil {
		return
	}
	if _, err := ParseInstant(*v); err != nil {
		f.add(field, "invalid_format", map[string]string{})
	}
}

func (f *fieldErrors) oneOf(field, v string, values ...string) {
	switch {
	case v == "":
		f.add(field, "required", map[string]string{})
	case !slices.Contains(values, v):
		f.add(field, "invalid_format", map[string]string{})
	}
}

func (f *fieldErrors) id(field, v string) {
	switch {
	case v == "":
		f.add(field, "required", map[string]string{})
	case !IsClientID(v):
		f.add(field, "invalid_format", map[string]string{})
	}
}
