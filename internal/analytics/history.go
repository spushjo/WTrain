// Package analytics computes every metric of 03-analytics.md from stored facts. It is pure: no
// database, no HTTP and no clock; the as-of date is a parameter (ADR-0012).
package analytics

import (
	"cmp"
	"fmt"
	"slices"
	"time"
)

type (
	Laterality string
	Measure    string
	Side       string
	SetKind    string
)

const (
	Bilateral  Laterality = "bilateral"
	Unilateral Laterality = "unilateral"

	MeasureReps Measure = "reps"
	MeasureTime Measure = "time"

	SideNone  Side = "none"
	SideEach  Side = "each"
	SideLeft  Side = "left"
	SideRight Side = "right"

	KindWork   SetKind = "work"
	KindWarmup SetKind = "warmup"
)

// Exercise is the part of an exercise row the metrics read.
type Exercise struct {
	ID          string
	NameKey     string
	Laterality  Laterality
	Measure     Measure
	DefaultSets int // 1 to 20, the number of sets NS-2 splits its target over
	Archived    bool
}

// Set is one set_entry; Reps, DurationMS and LoadG are nil where the row holds NULL.
type Set struct {
	Kind       SetKind
	Side       Side
	Reps       *int64
	DurationMS *int64
	LoadG      *int64
}

type WorkoutExercise struct {
	ID         string
	ExerciseID string
	Position   int
	Sets       []Set
}

type Workout struct {
	ID          string
	StartedAtMS int64
	TimeZone    string
	Exercises   []WorkoutExercise
}

// Session is one workout_exercise as every metric reads it; Value holds M-01 only when Defined.
type Session struct {
	ID          string
	WorkoutID   string
	StartedAtMS int64
	Position    int
	LocalDate   Date
	Value       int64
	Defined     bool
	WorkSets    int
	LoadVolumeG int64
}

// WorkoutDay is a workout reduced to when it happened and what it trained, in position order.
type WorkoutDay struct {
	ID          string
	StartedAtMS int64
	LocalDate   Date
	ExerciseIDs []string
}

// History is the series of 03-analytics.md, "The series every metric reads".
type History struct {
	Exercises []Exercise
	Sessions  map[string][]Session // by exercise ID, in series order
	Workouts  []WorkoutDay         // by started_at_ms, then id
}

// Point is a session with a defined M-01 value, the input of M-02, M-03, M-04, M-07, M-08 and M-10.
type Point struct {
	WorkoutID string
	LocalDate Date
	Value     int64
	WorkSets  int
}

// BuildHistory orders the sessions and dates each workout in its own time zone.
func BuildHistory(exercises []Exercise, workouts []Workout) (History, error) {
	h := History{Exercises: exercises, Sessions: make(map[string][]Session, len(exercises))}
	byID := make(map[string]Exercise, len(exercises))
	for _, e := range exercises {
		byID[e.ID] = e
	}
	zones := map[string]*time.Location{}
	for _, w := range workouts {
		loc, ok := zones[w.TimeZone]
		if !ok {
			var err error
			if loc, err = time.LoadLocation(w.TimeZone); err != nil {
				return History{}, fmt.Errorf("analytics: workout %s: time zone %q: %w", w.ID, w.TimeZone, err)
			}
			zones[w.TimeZone] = loc
		}
		date := dateIn(w.StartedAtMS, loc)
		wes := slices.SortedFunc(slices.Values(w.Exercises), func(a, b WorkoutExercise) int {
			return cmp.Or(cmp.Compare(a.Position, b.Position), cmp.Compare(a.ID, b.ID))
		})
		day := WorkoutDay{ID: w.ID, StartedAtMS: w.StartedAtMS, LocalDate: date}
		for _, we := range wes {
			ex, ok := byID[we.ExerciseID]
			if !ok {
				return History{}, fmt.Errorf("analytics: workout exercise %s: unknown exercise %s", we.ID, we.ExerciseID)
			}
			s := Session{ID: we.ID, WorkoutID: w.ID, StartedAtMS: w.StartedAtMS, Position: we.Position, LocalDate: date}
			s.Value, s.Defined = SessionValue(ex, we.Sets)
			for _, set := range we.Sets {
				if set.Kind != KindWork {
					continue
				}
				s.WorkSets++
				if set.LoadG != nil && set.Reps != nil {
					s.LoadVolumeG += *set.Reps * *set.LoadG
				}
			}
			h.Sessions[ex.ID] = append(h.Sessions[ex.ID], s)
			day.ExerciseIDs = append(day.ExerciseIDs, ex.ID)
		}
		h.Workouts = append(h.Workouts, day)
	}
	slices.SortFunc(h.Workouts, func(a, b WorkoutDay) int {
		return cmp.Or(cmp.Compare(a.StartedAtMS, b.StartedAtMS), cmp.Compare(a.ID, b.ID))
	})
	for id, ss := range h.Sessions {
		slices.SortFunc(ss, func(a, b Session) int {
			return cmp.Or(cmp.Compare(a.StartedAtMS, b.StartedAtMS), cmp.Compare(a.Position, b.Position), cmp.Compare(a.ID, b.ID))
		})
		h.Sessions[id] = ss
	}
	return h, nil
}

// Points keeps the sessions with a defined value and counts the ones skipped.
func Points(sessions []Session) (points []Point, skipped int) {
	for _, s := range sessions {
		if !s.Defined {
			skipped++
			continue
		}
		points = append(points, Point{WorkoutID: s.WorkoutID, LocalDate: s.LocalDate, Value: s.Value, WorkSets: s.WorkSets})
	}
	return points, skipped
}
