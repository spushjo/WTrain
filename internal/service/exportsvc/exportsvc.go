// Package exportsvc writes the owner's data as CSV and JSON (02-export.md, "Export").
package exportsvc

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/spushjo/wtrain/internal/database/model"
	"github.com/spushjo/wtrain/internal/web/apitypes"
)

// Service is the export service; now is its clock.
type Service struct {
	db  *gorm.DB
	now func() time.Time
}

// New returns the service over db.
func New(db *gorm.DB, now func() time.Time) *Service { return &Service{db: db, now: now} }

var columns = []string{
	"workout_id", "started_at_utc", "time_zone", "local_date", "local_time", "exercise", "exercise_id", "position",
	"kind", "reps", "duration_s", "load_kg", "side", "rir", "completed_at_utc", "workout_notes",
}

// csvRow is one set with its workout and exercise, as the CSV query selects it.
type csvRow struct {
	WorkoutID     string
	StartedAtMs   int64
	TimeZone      string
	Notes         string
	ExerciseName  string
	ExerciseID    string
	Position      int
	Kind          string
	Reps          *int
	DurationMs    *int64
	LoadG         *int64
	Side          string
	Rir           *int
	CompletedAtMs *int64
}

// SetsCSV is the CSV export's file name and the function that streams it (02-export.md, "Export").
func (s *Service) SetsCSV(ctx context.Context, userID string) (name string, write func(io.Writer) error, err error) {
	date, err := s.localDate(s.db.WithContext(ctx), userID)
	if err != nil {
		return "", nil, err
	}
	return "wtrain-sets-" + date + ".csv", func(w io.Writer) error { return s.writeSetsCSV(ctx, userID, w) }, nil
}

// localDate is today in the user's time zone as yyyymmdd, the date in an export's file name.
func (s *Service) localDate(db *gorm.DB, userID string) (string, error) {
	var user model.User
	if err := db.Where("id = ?", userID).Take(&user).Error; err != nil {
		return "", fmt.Errorf("read the owner: %w", err)
	}
	zone, err := time.LoadLocation(user.TimeZone)
	if err != nil {
		return "", fmt.Errorf("the owner's time zone: %w", err)
	}
	return s.now().In(zone).Format("20060102"), nil
}

// writeSetsCSV writes one line per set of the user in workout, workout-exercise and set order. It reads
// with one statement rather than a transaction, which would hold the write lock while the client downloads.
func (s *Service) writeSetsCSV(ctx context.Context, userID string, w io.Writer) error {
	rows, err := s.db.WithContext(ctx).Table("set_entry").
		Select("workout.id AS workout_id, workout.started_at_ms, workout.time_zone, workout.notes, "+
			"exercise.name AS exercise_name, exercise.id AS exercise_id, set_entry.position, set_entry.kind, set_entry.reps, "+
			"set_entry.duration_ms, set_entry.load_g, set_entry.side, set_entry.rir, set_entry.completed_at_ms").
		Joins("JOIN workout_exercise ON workout_exercise.id = set_entry.workout_exercise_id").
		Joins("JOIN workout ON workout.id = workout_exercise.workout_id").
		Joins("JOIN exercise ON exercise.id = workout_exercise.exercise_id").
		Where("set_entry.user_id = ?", userID).
		Order("workout.started_at_ms, workout.id, workout_exercise.position, workout_exercise.id, set_entry.position, set_entry.id").
		Rows()
	if err != nil {
		return fmt.Errorf("read sets: %w", err)
	}
	defer rows.Close()
	out := csv.NewWriter(w)
	if err := out.Write(columns); err != nil {
		return err
	}
	zones := map[string]*time.Location{}
	for rows.Next() {
		var r csvRow
		if err := s.db.ScanRows(rows, &r); err != nil {
			return fmt.Errorf("read a set: %w", err)
		}
		zone, ok := zones[r.TimeZone]
		if !ok {
			if zone, err = time.LoadLocation(r.TimeZone); err != nil {
				return fmt.Errorf("workout %s: %w", r.WorkoutID, err)
			}
			zones[r.TimeZone] = zone
		}
		local := time.UnixMilli(r.StartedAtMs).In(zone)
		record := []string{
			r.WorkoutID, apitypes.Instant(r.StartedAtMs), r.TimeZone, local.Format(time.DateOnly), local.Format(time.TimeOnly),
			r.ExerciseName, r.ExerciseID, strconv.Itoa(r.Position), r.Kind, optional(r.Reps, strconv.Itoa),
			optional(r.DurationMs, thousandths), optional(r.LoadG, thousandths), r.Side, optional(r.Rir, strconv.Itoa),
			optional(r.CompletedAtMs, apitypes.Instant), r.Notes,
		}
		for i, cell := range record {
			record[i] = inert(cell)
		}
		if err := out.Write(record); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read sets: %w", err)
	}
	out.Flush()
	return out.Error()
}

func optional[T any](v *T, format func(T) string) string {
	if v == nil {
		return ""
	}
	return format(*v)
}

// thousandths writes milliseconds as seconds and grams as kilograms, without trailing zeros.
func thousandths(n int64) string {
	return strconv.FormatFloat(float64(n)/1000, 'f', -1, 64)
}

// inert keeps a spreadsheet program from running a cell as a formula (02-export.md, "Export").
func inert(cell string) string {
	if cell != "" && strings.ContainsRune("=+-@", rune(cell[0])) {
		return "'" + cell
	}
	return cell
}

// Full is every row of the owner as stored, read at one instant.
type Full struct {
	FileName     string
	ExportedAtMs int64
	User         model.User
	Exercises    []model.Exercise
	Workouts     []Workout
}

// Workout is a stored workout with its exercises in position order.
type Workout struct {
	model.Workout
	Exercises []WorkoutExercise
}

// WorkoutExercise is a stored workout exercise with its sets in position order.
type WorkoutExercise struct {
	model.WorkoutExercise
	Sets []model.SetEntry
}

// Full reads every row of the user in one transaction, so the export is one consistent snapshot.
func (s *Service) Full(ctx context.Context, userID string) (Full, error) {
	full := Full{ExportedAtMs: s.now().UnixMilli(), Exercises: []model.Exercise{}, Workouts: []Workout{}}
	var workouts []model.Workout
	var entries []model.WorkoutExercise
	var sets []model.SetEntry
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", userID).Take(&full.User).Error; err != nil {
			return fmt.Errorf("read the owner: %w", err)
		}
		date, err := s.localDate(tx, userID)
		if err != nil {
			return err
		}
		full.FileName = "wtrain-export-" + date + ".json"
		reads := []struct {
			dest  any
			order string
		}{
			{&full.Exercises, "name_key, id"},
			{&workouts, "started_at_ms, id"},
			{&entries, "position, id"},
			{&sets, "position, id"},
		}
		for _, r := range reads {
			if err := tx.Where("user_id = ?", userID).Order(r.order).Find(r.dest).Error; err != nil {
				return fmt.Errorf("read %T: %w", r.dest, err)
			}
		}
		return nil
	})
	if err != nil {
		return Full{}, err
	}
	setsOf := map[string][]model.SetEntry{}
	for _, set := range sets {
		setsOf[set.WorkoutExerciseID] = append(setsOf[set.WorkoutExerciseID], set)
	}
	entriesOf := map[string][]WorkoutExercise{}
	for _, e := range entries {
		entriesOf[e.WorkoutID] = append(entriesOf[e.WorkoutID], WorkoutExercise{WorkoutExercise: e, Sets: append([]model.SetEntry{}, setsOf[e.ID]...)})
	}
	for _, w := range workouts {
		full.Workouts = append(full.Workouts, Workout{Workout: w, Exercises: append([]WorkoutExercise{}, entriesOf[w.ID]...)})
	}
	return full, nil
}
