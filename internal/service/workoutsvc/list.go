package workoutsvc

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/spushjo/wtrain/internal/analytics"
	"github.com/spushjo/wtrain/internal/database/model"
)

// Cursor is the sort key of the last workout of a page (04-api.md, "Pagination").
type Cursor struct {
	StartedAtMs int64
	ID          string
}

// ListFilter picks a page of the history: Limit workouts after the cursor, done with ExerciseID when set,
// with a local date from From to To, both inclusive and empty when open.
type ListFilter struct {
	Limit      int
	After      *Cursor
	ExerciseID string
	From, To   string
}

// SummaryExercise is one exercise of a listed workout with its M-01 value and its number of work sets.
type SummaryExercise struct {
	ExerciseID   string
	Name         string
	SessionValue *int64
	WorkSets     int
}

// Summary is a listed workout with its local date and its exercises in position order.
type Summary struct {
	model.Workout
	LocalDate string
	Exercises []SummaryExercise
}

// Page is a page of the history, newest first; Next is nil on the last page.
type Page struct {
	Items []Summary
	Next  *Cursor
}

// Every IANA zone's offset lies within these, so a local date's instants lie within this much of its UTC day.
const (
	maxAheadMs  = 14 * 3_600_000
	maxBehindMs = 12 * 3_600_000
)

// List is a page of the user's workouts, newest first by start then id, so a workout added between two
// requests never shifts a page. A workout's local date is the one of its own zone (ADR-0005).
func (s *Service) List(ctx context.Context, userID string, f ListFilter) (Page, error) {
	db := s.db.WithContext(ctx)
	q := db.Model(&model.Workout{}).Where("user_id = ?", userID)
	if f.After != nil {
		q = q.Where("started_at_ms < ? OR (started_at_ms = ? AND id < ?)", f.After.StartedAtMs, f.After.StartedAtMs, f.After.ID)
	}
	if f.ExerciseID != "" {
		q = q.Where("EXISTS (SELECT 1 FROM workout_exercise WHERE workout_exercise.workout_id = workout.id AND workout_exercise.exercise_id = ?)", f.ExerciseID)
	}
	if f.From != "" {
		q = q.Where("started_at_ms >= ?", utcMidnightMs(f.From)-maxAheadMs)
	}
	if f.To != "" {
		q = q.Where("started_at_ms < ?", utcMidnightMs(f.To)+24*3_600_000+maxBehindMs)
	}
	rows, err := q.Order("started_at_ms DESC, id DESC").Rows()
	if err != nil {
		return Page{}, fmt.Errorf("list workouts: %w", err)
	}
	// One more than the page tells whether a next page exists; the SQL window is only a coarse bound.
	found := []Summary{}
	for len(found) <= f.Limit && rows.Next() {
		var w model.Workout
		if err := db.ScanRows(rows, &w); err != nil {
			_ = rows.Close()
			return Page{}, fmt.Errorf("read workout: %w", err)
		}
		date, err := analytics.LocalDate(w.StartedAtMs, w.TimeZone)
		if err != nil {
			_ = rows.Close()
			return Page{}, err
		}
		if d := date.String(); (f.From == "" || d >= f.From) && (f.To == "" || d <= f.To) {
			found = append(found, Summary{Workout: w, LocalDate: d})
		}
	}
	if err := rows.Close(); err != nil {
		return Page{}, err
	}
	page := Page{Items: found}
	if len(found) > f.Limit {
		last := found[f.Limit-1]
		page.Items, page.Next = found[:f.Limit], &Cursor{StartedAtMs: last.StartedAtMs, ID: last.ID}
	}
	return page, s.summarise(db, page.Items)
}

// utcMidnightMs is the start of a YYYY-MM-DD date in UTC; the caller has checked its format.
func utcMidnightMs(date string) int64 {
	d, _ := time.Parse(time.DateOnly, date)
	return d.UnixMilli()
}

// summarise fills each workout's exercises, in position order, with their values and work sets.
func (s *Service) summarise(db *gorm.DB, items []Summary) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]string, len(items))
	for i, w := range items {
		ids[i] = w.ID
	}
	entries, err := s.entries(db, "workout_exercise.user_id = ? AND workout_exercise.workout_id IN ?", items[0].UserID, ids)
	if err != nil {
		return err
	}
	byWorkout := map[string][]SummaryExercise{}
	for _, e := range entries {
		work := 0
		for _, set := range e.Sets {
			if set.Kind == "work" {
				work++
			}
		}
		byWorkout[e.WorkoutID] = append(byWorkout[e.WorkoutID], SummaryExercise{
			ExerciseID: e.ExerciseID, Name: e.ExerciseName, SessionValue: e.SessionValue, WorkSets: work,
		})
	}
	for i := range items {
		items[i].Exercises = append([]SummaryExercise{}, byWorkout[items[i].ID]...)
	}
	return nil
}
