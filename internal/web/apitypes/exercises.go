package apitypes

import (
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Exercise is a catalogue entry as the exercise endpoints answer it (04-api.md, "Shapes").
type Exercise struct {
	ID                   string  `json:"id" example:"019a0f3f-0000-7000-8000-000000000001"`
	Name                 string  `json:"name" example:"Pistol squat"`
	Laterality           string  `json:"laterality" example:"unilateral"`
	Measure              string  `json:"measure" example:"reps"`
	LoadMode             string  `json:"load_mode" example:"bodyweight"`
	DefaultSets          int     `json:"default_sets" example:"5"`
	DefaultRestS         int     `json:"default_rest_s" example:"120"`
	Archived             bool    `json:"archived" example:"false"`
	SessionCount         int     `json:"session_count" example:"12"`
	LastTrainedLocalDate *string `json:"last_trained_local_date" example:"2026-12-10"`
	CreatedAt            string  `json:"created_at" example:"2026-10-07T15:26:47.000Z"`
	UpdatedAt            string  `json:"updated_at" example:"2026-10-07T15:26:47.000Z"`
}

// ExerciseList is the answer of GET /api/v1/exercises.
type ExerciseList struct {
	Items []Exercise `json:"items"`
}

// ExerciseCreate is the body of POST /api/v1/exercises.
type ExerciseCreate struct {
	Name         string `json:"name" example:"Pistol squat" minLength:"1" maxLength:"80"`
	Laterality   string `json:"laterality" example:"unilateral"`
	Measure      string `json:"measure" example:"reps"`
	LoadMode     string `json:"load_mode" example:"bodyweight"`
	DefaultSets  *int   `json:"default_sets,omitempty" example:"5"`
	DefaultRestS *int   `json:"default_rest_s,omitempty" example:"120"`
}

// ExercisePatch is the body of PATCH /api/v1/exercises/{id}; a field left out keeps its value.
type ExercisePatch struct {
	Name         *string `json:"name,omitempty" example:"Pistol squat" minLength:"1" maxLength:"80"`
	Laterality   *string `json:"laterality,omitempty" example:"unilateral"`
	Measure      *string `json:"measure,omitempty" example:"reps"`
	LoadMode     *string `json:"load_mode,omitempty" example:"bodyweight"`
	DefaultSets  *int    `json:"default_sets,omitempty" example:"5"`
	DefaultRestS *int    `json:"default_rest_s,omitempty" example:"120"`
	Archived     *bool   `json:"archived,omitempty" example:"true"`
}

// The dictionary's limits (01-domain-model.md, "exercise").
const (
	exerciseNameMaxLength = 80
	minSets, maxSets      = 1, 20
	minRestS, maxRestS    = 0, 900
)

// Validate checks the new exercise against 01-domain-model.md; the service checks that the name is free.
func (r ExerciseCreate) Validate() []FieldError {
	return exerciseRules{
		name: &r.Name, laterality: &r.Laterality, measure: &r.Measure, loadMode: &r.LoadMode,
		defaultSets: r.DefaultSets, defaultRestS: r.DefaultRestS,
	}.check()
}

// Validate checks each value sent against 01-domain-model.md.
func (p ExercisePatch) Validate() []FieldError {
	return exerciseRules{
		name: p.Name, laterality: p.Laterality, measure: p.Measure, loadMode: p.LoadMode,
		defaultSets: p.DefaultSets, defaultRestS: p.DefaultRestS,
	}.check()
}

// exerciseRules holds the fields to check; nil is a field the request left out.
type exerciseRules struct {
	name, laterality, measure, loadMode *string
	defaultSets, defaultRestS           *int
}

// check gives the field errors in field name order (04-api.md, "Error envelope").
func (r exerciseRules) check() []FieldError {
	var fields []FieldError
	add := func(name, code string, params map[string]string) {
		fields = append(fields, FieldError{Field: name, Code: code, Params: params})
	}
	inRange := func(name string, v *int, lo, hi int) {
		if v != nil && (*v < lo || *v > hi) {
			add(name, "out_of_range", map[string]string{"min": strconv.Itoa(lo), "max": strconv.Itoa(hi)})
		}
	}
	oneOf := func(name string, v *string, values ...string) {
		switch {
		case v == nil:
		case *v == "":
			add(name, "required", map[string]string{})
		case !slices.Contains(values, *v):
			add(name, "invalid_format", map[string]string{})
		}
	}
	inRange("default_rest_s", r.defaultRestS, minRestS, maxRestS)
	inRange("default_sets", r.defaultSets, minSets, maxSets)
	oneOf("laterality", r.laterality, "bilateral", "unilateral")
	oneOf("load_mode", r.loadMode, "bodyweight", "external")
	oneOf("measure", r.measure, "reps", "time")
	if r.name != nil {
		switch n := utf8.RuneCountInString(strings.TrimSpace(*r.name)); {
		case n == 0:
			add("name", "required", map[string]string{})
		case n > exerciseNameMaxLength:
			add("name", "too_long", map[string]string{"max": strconv.Itoa(exerciseNameMaxLength)})
		}
	}
	return fields
}
