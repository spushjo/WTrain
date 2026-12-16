package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/service/workoutsvc"
	"github.com/spushjo/wtrain/internal/web/apierr"
	"github.com/spushjo/wtrain/internal/web/apitypes"
	"github.com/spushjo/wtrain/internal/web/middleware"
)

// PutWorkout answers PUT /api/v1/workouts/{id}: 201 when it creates, 200 when it repeats or replaces.
func PutWorkout(workouts *workoutsvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := clientID(c)
		if !ok {
			return
		}
		body := Body[apitypes.WorkoutPut](c)
		started, _ := apitypes.ParseInstant(body.StartedAt)
		put := workoutsvc.Put{StartedAtMs: started, TimeZone: body.TimeZone, BodyweightG: body.BodyweightG, Notes: valueOrEmpty(body.Notes)}
		if body.EndedAt != nil {
			ended, _ := apitypes.ParseInstant(*body.EndedAt)
			put.EndedAtMs = &ended
		}
		w, created, err := workouts.PutWorkout(c.Request.Context(), middleware.PrincipalOf(c).UserID, id, put)
		if err != nil {
			apierr.Write(c, err)
			return
		}
		c.JSON(putStatus(created), workoutBody(w))
	}
}

// GetWorkout answers GET /api/v1/workouts/{id}.
func GetWorkout(workouts *workoutsvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		w, err := workouts.Get(c.Request.Context(), middleware.PrincipalOf(c).UserID, c.Param("id"))
		if err != nil {
			apierr.Write(c, err)
			return
		}
		c.JSON(http.StatusOK, workoutBody(w))
	}
}

// ActiveWorkout answers GET /api/v1/workouts/active.
func ActiveWorkout(workouts *workoutsvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		w, err := workouts.Active(c.Request.Context(), middleware.PrincipalOf(c).UserID)
		if err != nil {
			apierr.Write(c, err)
			return
		}
		var body apitypes.ActiveWorkout
		if w != nil {
			wb := workoutBody(*w)
			body.Workout = &wb
		}
		c.JSON(http.StatusOK, body)
	}
}

// PutWorkoutExercise answers PUT /api/v1/workout-exercises/{id}.
func PutWorkoutExercise(workouts *workoutsvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := clientID(c)
		if !ok {
			return
		}
		body := Body[apitypes.WorkoutExercisePut](c)
		e, created, err := workouts.PutExercise(c.Request.Context(), middleware.PrincipalOf(c).UserID, id, workoutsvc.ExercisePut{
			WorkoutID: body.WorkoutID, ExerciseID: body.ExerciseID, Position: body.Position,
			RestTargetS: body.RestTargetS, Notes: valueOrEmpty(body.Notes),
		})
		if err != nil {
			apierr.Write(c, err)
			return
		}
		c.JSON(putStatus(created), entryBody(e))
	}
}

// DeleteWorkoutExercise answers DELETE /api/v1/workout-exercises/{id}.
func DeleteWorkoutExercise(workouts *workoutsvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := workouts.DeleteExercise(c.Request.Context(), middleware.PrincipalOf(c).UserID, c.Param("id")); err != nil {
			apierr.Write(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

// clientID is the path's id, which the client chose and must send as a canonical UUID (ADR-0008).
func clientID(c *gin.Context) (string, bool) {
	id := c.Param("id")
	if !apitypes.IsClientID(id) {
		apierr.Write(c, apierr.Validation(apitypes.FieldError{Field: "id", Code: "invalid_format", Params: map[string]string{}}))
		return "", false
	}
	return id, true
}

func putStatus(created bool) int {
	if created {
		return http.StatusCreated
	}
	return http.StatusOK
}

func valueOrEmpty(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func workoutBody(w workoutsvc.Detail) apitypes.Workout {
	exercises := make([]apitypes.WorkoutExercise, 0, len(w.Exercises))
	for _, e := range w.Exercises {
		exercises = append(exercises, entryBody(e))
	}
	var ended *string
	if w.EndedAtMs != nil {
		s := apitypes.Instant(*w.EndedAtMs)
		ended = &s
	}
	return apitypes.Workout{
		ID: w.ID, StartedAt: apitypes.Instant(w.StartedAtMs), TimeZone: w.TimeZone, LocalDate: w.LocalDate,
		EndedAt: ended, BodyweightG: w.BodyweightG, Notes: w.Notes, Exercises: exercises,
		CreatedAt: apitypes.Instant(w.CreatedAtMs), UpdatedAt: apitypes.Instant(w.UpdatedAtMs),
	}
}

// entryBody has no sets and so no session value until F-017 stores sets.
func entryBody(e workoutsvc.Entry) apitypes.WorkoutExercise {
	return apitypes.WorkoutExercise{
		ID: e.ID, WorkoutID: e.WorkoutID, ExerciseID: e.ExerciseID, ExerciseName: e.ExerciseName,
		Position: e.Position, RestTargetS: e.RestTargetS, Notes: e.Notes, Sets: []apitypes.SetEntry{},
	}
}
