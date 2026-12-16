package workoutsvc

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/spushjo/wtrain/internal/analytics"
	"github.com/spushjo/wtrain/internal/database/model"
	"github.com/spushjo/wtrain/internal/web/apierr"
)

// Where a prefill's sets come from (04-api.md, "Shapes", Prefill).
const (
	SourceTarget      = "target"
	SourceLastSession = "last_session"
	SourceDefaults    = "defaults"
)

// PrefillSet is one planned set as the Log screen fills it in.
type PrefillSet struct {
	Position   int
	Reps       *int
	DurationMs *int64
	LoadG      *int64
	Side       string
}

// LastSession is the session NS-2 reads: the exercise's latest one with a value.
type LastSession struct {
	WorkoutID   string
	StartedAtMs int64
	Sets        []Set
}

// Target is NS-2 for the exercise with the facts it was computed from.
type Target struct {
	ExerciseID    string
	Name          string
	DaysSinceLast int
	LastValue     int64
	analytics.Target
}

// Prefill is what the Log screen fills an exercise's next sets with.
type Prefill struct {
	Source      string
	Last        *LastSession
	Sets        []PrefillSet
	RestTargetS int
	Target      *Target
}

// Prefill plans the next session of an exercise of the user as of the instant asOf, or now when nil
// (03-analytics.md, NS-2).
func (s *Service) Prefill(ctx context.Context, userID, exerciseID string, asOf *int64) (Prefill, error) {
	asOfMs := s.now().UnixMilli()
	if asOf != nil {
		asOfMs = *asOf
	}
	db := s.db.WithContext(ctx)
	var ex model.Exercise
	err := db.Where("user_id = ? AND id = ?", userID, exerciseID).Take(&ex).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Prefill{}, apierr.NotFound
	}
	if err != nil {
		return Prefill{}, err
	}
	var owner model.User
	if err := db.Where("id = ?", userID).Take(&owner).Error; err != nil {
		return Prefill{}, fmt.Errorf("read the owner's time zone: %w", err)
	}
	asOfDate, err := analytics.LocalDate(asOfMs, owner.TimeZone)
	if err != nil {
		return Prefill{}, err
	}
	aex := analytics.Exercise{
		ID: ex.ID, NameKey: ex.NameKey, Laterality: analytics.Laterality(ex.Laterality),
		Measure: analytics.Measure(ex.Measure), DefaultSets: ex.DefaultSets,
	}
	sessions, entries, err := s.history(db, userID, aex, asOfMs)
	if err != nil {
		return Prefill{}, err
	}
	p := Prefill{Source: SourceDefaults, RestTargetS: ex.DefaultRestS}
	last, ok := latestValued(sessions)
	if !ok {
		for i := range ex.DefaultSets {
			p.Sets = append(p.Sets, PrefillSet{Position: i, Side: sideOf(aex)})
		}
		return p, nil
	}
	points, _ := analytics.Points(sessions)
	t := Target{ExerciseID: ex.ID, Name: ex.Name, DaysSinceLast: asOfDate.Sub(last.LocalDate), LastValue: last.Value}
	t.Target, _ = analytics.NextTarget(aex, points, t.DaysSinceLast)
	lastSets := entries[last.ID].Sets
	p.Target, p.Last = &t, &LastSession{WorkoutID: last.WorkoutID, StartedAtMs: last.StartedAtMS, Sets: lastSets}
	work := workSets(lastSets)
	if t.Reason == analytics.ReasonReentry {
		p.Source = SourceLastSession
		for i, w := range work {
			p.Sets = append(p.Sets, PrefillSet{Position: i, Reps: w.Reps, DurationMs: w.DurationMs, LoadG: w.LoadG, Side: w.Side})
		}
		return p, nil
	}
	p.Source = SourceTarget
	for i, n := range t.PerSet {
		set := PrefillSet{Position: i, Side: sideOf(aex)}
		if aex.Measure == analytics.MeasureTime {
			set.DurationMs = new(n * 1000)
		} else {
			set.Reps = new(int(n))
		}
		if i < len(work) {
			set.LoadG = work[i].LoadG
		}
		p.Sets = append(p.Sets, set)
	}
	return p, nil
}

// history is the exercise's series up to asOfMs with each session's entry by id. The workout in
// progress is the session being planned, so it is left out: unfinished and started within activeWindow.
func (s *Service) history(db *gorm.DB, userID string, ex analytics.Exercise, asOfMs int64) ([]analytics.Session, map[string]Entry, error) {
	var workouts []model.Workout
	err := db.Where("user_id = ? AND started_at_ms <= ?", userID, asOfMs).
		Where("NOT (ended_at_ms IS NULL AND started_at_ms > ?)", asOfMs-activeWindow.Milliseconds()).
		Where("id IN (SELECT workout_id FROM workout_exercise WHERE exercise_id = ?)", ex.ID).Find(&workouts).Error
	if err != nil {
		return nil, nil, fmt.Errorf("list the exercise's workouts: %w", err)
	}
	ids := make([]string, len(workouts))
	for i, w := range workouts {
		ids[i] = w.ID
	}
	entries, err := s.entries(db, "workout_exercise.user_id = ? AND workout_exercise.exercise_id = ? AND workout_exercise.workout_id IN ?", userID, ex.ID, ids)
	if err != nil {
		return nil, nil, err
	}
	byWorkout := map[string][]analytics.WorkoutExercise{}
	byID := make(map[string]Entry, len(entries))
	for _, e := range entries {
		byID[e.ID] = e
		byWorkout[e.WorkoutID] = append(byWorkout[e.WorkoutID], analytics.WorkoutExercise{ID: e.ID, ExerciseID: e.ExerciseID, Position: e.Position, Sets: analyticsSets(e.Sets)})
	}
	series := make([]analytics.Workout, len(workouts))
	for i, w := range workouts {
		series[i] = analytics.Workout{ID: w.ID, StartedAtMS: w.StartedAtMs, TimeZone: w.TimeZone, Exercises: byWorkout[w.ID]}
	}
	h, err := analytics.BuildHistory([]analytics.Exercise{ex}, series)
	if err != nil {
		return nil, nil, err
	}
	return h.Sessions[ex.ID], byID, nil
}

// latestValued is the session NS-2 reads: the latest with a value.
func latestValued(sessions []analytics.Session) (analytics.Session, bool) {
	for i := len(sessions) - 1; i >= 0; i-- {
		if sessions[i].Defined {
			return sessions[i], true
		}
	}
	return analytics.Session{}, false
}

func workSets(sets []Set) []Set {
	var work []Set
	for _, s := range sets {
		if s.Kind == string(analytics.KindWork) {
			work = append(work, s)
		}
	}
	return work
}

// sideOf is the side a planned set starts on: both sides at once for a unilateral exercise.
func sideOf(ex analytics.Exercise) string {
	if ex.Laterality == analytics.Unilateral {
		return string(analytics.SideEach)
	}
	return string(analytics.SideNone)
}
