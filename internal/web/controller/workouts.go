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
		put := workoutsvc.Put{
			StartedAtMs: started, TimeZone: body.TimeZone, EndedAtMs: instantOrNil(body.EndedAt),
			BodyweightG: body.BodyweightG, Notes: valueOrEmpty(body.Notes),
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

// PatchWorkout answers PATCH /api/v1/workouts/{id}: Finish sends ended_at, Edit the start, notes and bodyweight.
func PatchWorkout(workouts *workoutsvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		body := Body[apitypes.WorkoutPatch](c)
		w, err := workouts.PatchWorkout(c.Request.Context(), middleware.PrincipalOf(c).UserID, c.Param("id"), workoutsvc.Patch{
			StartedAtMs: instantOrNil(body.StartedAt), EndedAtMs: instantOrNil(body.EndedAt),
			BodyweightG: body.BodyweightG, Notes: body.Notes,
		})
		if err != nil {
			apierr.Write(c, err)
			return
		}
		c.JSON(http.StatusOK, workoutBody(w))
	}
}

// DeleteWorkout answers DELETE /api/v1/workouts/{id}; its exercises and sets go with it.
func DeleteWorkout(workouts *workoutsvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := workouts.DeleteWorkout(c.Request.Context(), middleware.PrincipalOf(c).UserID, c.Param("id")); err != nil {
			apierr.Write(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

// instantOrNil is the epoch milliseconds of an instant Validate has accepted, or nil when it was left out.
func instantOrNil(s *string) *int64 {
	if s == nil {
		return nil
	}
	ms, _ := apitypes.ParseInstant(*s)
	return &ms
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

// PutSet answers PUT /api/v1/sets/{id}: 201 when it creates, 200 when it repeats or corrects.
func PutSet(workouts *workoutsvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := clientID(c)
		if !ok {
			return
		}
		body := Body[apitypes.SetPut](c)
		put := workoutsvc.SetPut{
			WorkoutExerciseID: body.WorkoutExerciseID, Position: body.Position, Kind: body.Kind, Reps: body.Reps,
			DurationMs: body.DurationMs, LoadG: body.LoadG, Side: body.Side, Rir: body.Rir,
		}
		if body.CompletedAt != nil {
			completed, _ := apitypes.ParseInstant(*body.CompletedAt)
			put.CompletedAtMs = &completed
		}
		s, created, err := workouts.PutSet(c.Request.Context(), middleware.PrincipalOf(c).UserID, id, put)
		if err != nil {
			apierr.Write(c, err)
			return
		}
		c.JSON(putStatus(created), setBody(s))
	}
}

// DeleteSet answers DELETE /api/v1/sets/{id}.
func DeleteSet(workouts *workoutsvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := workouts.DeleteSet(c.Request.Context(), middleware.PrincipalOf(c).UserID, c.Param("id")); err != nil {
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
	return apitypes.Workout{
		ID: w.ID, StartedAt: apitypes.Instant(w.StartedAtMs), TimeZone: w.TimeZone, LocalDate: w.LocalDate,
		EndedAt: instantOrNull(w.EndedAtMs), BodyweightG: w.BodyweightG, Notes: w.Notes, Exercises: exercises,
		CreatedAt: apitypes.Instant(w.CreatedAtMs), UpdatedAt: apitypes.Instant(w.UpdatedAtMs),
	}
}

func entryBody(e workoutsvc.Entry) apitypes.WorkoutExercise {
	sets := make([]apitypes.SetEntry, 0, len(e.Sets))
	for _, s := range e.Sets {
		sets = append(sets, setBody(s))
	}
	return apitypes.WorkoutExercise{
		ID: e.ID, WorkoutID: e.WorkoutID, ExerciseID: e.ExerciseID, ExerciseName: e.ExerciseName,
		Position: e.Position, RestTargetS: e.RestTargetS, Notes: e.Notes, Sets: sets, SessionValue: e.SessionValue,
	}
}

func setBody(s workoutsvc.Set) apitypes.SetEntry {
	return apitypes.SetEntry{
		ID: s.ID, WorkoutExerciseID: s.WorkoutExerciseID, Position: s.Position, Kind: s.Kind, Reps: s.Reps,
		DurationMs: s.DurationMs, LoadG: s.LoadG, Side: s.Side, Rir: s.Rir, CompletedAt: instantOrNull(s.CompletedAtMs),
		CreatedAt: apitypes.Instant(s.CreatedAtMs), UpdatedAt: apitypes.Instant(s.UpdatedAtMs),
	}
}
