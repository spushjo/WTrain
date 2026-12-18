package analyticssvc

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/spushjo/wtrain/internal/analytics"
	"github.com/spushjo/wtrain/internal/database/model"
	"github.com/spushjo/wtrain/internal/web/apierr"
)

// SummaryItem is M-10 for one exercise of a workout; the pointers are nil where there is nothing to compare.
type SummaryItem struct {
	ExerciseID    string
	Name          string
	Value         *int64
	PreviousValue *int64
	Delta         *int64
	PreviousBest  *int64
	IsPR          bool
}

// WorkoutSummary is M-10 for every exercise of one workout, in position order.
type WorkoutSummary struct {
	WorkoutID string
	Items     []SummaryItem
}

// WorkoutSummary compares each exercise of the user's workout with its session before; another
// user's workout is not found (I-01).
func (s *Service) WorkoutSummary(ctx context.Context, userID, workoutID string) (WorkoutSummary, error) {
	var w model.Workout
	err := s.db.WithContext(ctx).Select("started_at_ms").Where("id = ? AND user_id = ?", workoutID, userID).Take(&w).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return WorkoutSummary{}, apierr.NotFound
	}
	if err != nil {
		return WorkoutSummary{}, fmt.Errorf("read workout %s: %w", workoutID, err)
	}
	// Later workouts cannot change what came before, so the history ends where this workout starts.
	h, err := s.load(ctx, userID, &w.StartedAtMs)
	if err != nil {
		return WorkoutSummary{}, err
	}
	out := WorkoutSummary{WorkoutID: workoutID, Items: []SummaryItem{}}
	for _, c := range analytics.WorkoutVersusLast(h.History, workoutID) {
		item := SummaryItem{ExerciseID: c.ExerciseID, Name: h.names[c.ExerciseID]}
		if c.Defined {
			item.Value, item.IsPR = &c.Value, c.IsPR
			if c.HasPrevious {
				item.PreviousValue, item.Delta, item.PreviousBest = &c.Previous, &c.Delta, &c.PreviousBest
			}
		}
		out.Items = append(out.Items, item)
	}
	return out, nil
}
