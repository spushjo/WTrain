package apitypes

// FullExport is GET /api/v1/export/full.json: every row of the owner as stored, in integer units
// (02-export.md, "Export").
type FullExport struct {
	Format     string           `json:"format" example:"wtrain.export.v1"`
	ExportedAt string           `json:"exported_at" example:"2026-12-13T08:20:00.000Z"`
	Profile    Profile          `json:"profile"`
	Exercises  []ExportExercise `json:"exercises"`
	Workouts   []ExportWorkout  `json:"workouts"`
}

// ExportExercise is a stored exercise of the full export.
type ExportExercise struct {
	ID           string  `json:"id" example:"019a0f3f-0000-7000-8000-000000000001"`
	Name         string  `json:"name" example:"Pull-up"`
	Laterality   string  `json:"laterality" example:"bilateral"`
	Measure      string  `json:"measure" example:"reps"`
	LoadMode     string  `json:"load_mode" example:"bodyweight"`
	DefaultSets  int     `json:"default_sets" example:"5"`
	DefaultRestS int     `json:"default_rest_s" example:"120"`
	ArchivedAt   *string `json:"archived_at" example:"2026-12-13T08:20:00.000Z"`
	CreatedAt    string  `json:"created_at" example:"2026-12-13T08:20:00.000Z"`
	UpdatedAt    string  `json:"updated_at" example:"2026-12-13T08:20:00.000Z"`
}

// ExportWorkout is a stored workout of the full export with its exercises in position order.
type ExportWorkout struct {
	ID          string                  `json:"id" example:"019a0f40-0000-7000-8000-000000000001"`
	StartedAt   string                  `json:"started_at" example:"2026-12-13T06:20:00.000Z"`
	TimeZone    string                  `json:"time_zone" example:"Europe/Istanbul"`
	EndedAt     *string                 `json:"ended_at" example:"2026-12-13T07:05:00.000Z"`
	BodyweightG *int64                  `json:"bodyweight_g" example:"78500"`
	Notes       string                  `json:"notes" example:"Felt strong"`
	Exercises   []ExportWorkoutExercise `json:"exercises"`
	CreatedAt   string                  `json:"created_at" example:"2026-12-13T06:20:00.000Z"`
	UpdatedAt   string                  `json:"updated_at" example:"2026-12-13T06:20:00.000Z"`
}

// ExportWorkoutExercise is a stored workout exercise of the full export with its sets in position order.
type ExportWorkoutExercise struct {
	ID          string     `json:"id" example:"019a0f41-0000-7000-8000-000000000001"`
	ExerciseID  string     `json:"exercise_id" example:"019a0f3f-0000-7000-8000-000000000001"`
	Position    int        `json:"position" example:"0"`
	RestTargetS *int       `json:"rest_target_s" example:"90"`
	Notes       string     `json:"notes" example:"Narrow grip"`
	Sets        []SetEntry `json:"sets"`
	CreatedAt   string     `json:"created_at" example:"2026-12-13T06:20:00.000Z"`
	UpdatedAt   string     `json:"updated_at" example:"2026-12-13T06:20:00.000Z"`
}
