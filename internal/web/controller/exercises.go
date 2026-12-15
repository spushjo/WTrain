package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/service/exercisesvc"
	"github.com/spushjo/wtrain/internal/web/apierr"
	"github.com/spushjo/wtrain/internal/web/apitypes"
	"github.com/spushjo/wtrain/internal/web/middleware"
)

// ListExercises answers GET /api/v1/exercises.
func ListExercises(exercises *exercisesvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var includeArchived bool
		switch c.Query("include_archived") {
		case "", "false":
		case "true":
			includeArchived = true
		default:
			apierr.Write(c, apierr.Validation(apitypes.FieldError{Field: "include_archived", Code: "invalid_format", Params: map[string]string{}}))
			return
		}
		list, err := exercises.List(c.Request.Context(), middleware.PrincipalOf(c).UserID, includeArchived)
		if err != nil {
			apierr.Write(c, err)
			return
		}
		items := make([]apitypes.Exercise, 0, len(list))
		for _, e := range list {
			items = append(items, exerciseBody(e))
		}
		c.JSON(http.StatusOK, apitypes.ExerciseList{Items: items})
	}
}

// CreateExercise answers POST /api/v1/exercises.
func CreateExercise(exercises *exercisesvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		body := Body[apitypes.ExerciseCreate](c)
		e, err := exercises.Create(c.Request.Context(), middleware.PrincipalOf(c).UserID, exercisesvc.Create{
			Name: body.Name, Laterality: body.Laterality, Measure: body.Measure, LoadMode: body.LoadMode,
			DefaultSets: body.DefaultSets, DefaultRestS: body.DefaultRestS,
		})
		if err != nil {
			apierr.Write(c, err)
			return
		}
		c.JSON(http.StatusCreated, exerciseBody(e))
	}
}

// GetExercise answers GET /api/v1/exercises/{id}.
func GetExercise(exercises *exercisesvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		e, err := exercises.Get(c.Request.Context(), middleware.PrincipalOf(c).UserID, c.Param("id"))
		if err != nil {
			apierr.Write(c, err)
			return
		}
		c.JSON(http.StatusOK, exerciseBody(e))
	}
}

// PatchExercise answers PATCH /api/v1/exercises/{id}.
func PatchExercise(exercises *exercisesvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		body := Body[apitypes.ExercisePatch](c)
		e, err := exercises.Patch(c.Request.Context(), middleware.PrincipalOf(c).UserID, c.Param("id"), exercisesvc.Patch{
			Name: body.Name, Laterality: body.Laterality, Measure: body.Measure, LoadMode: body.LoadMode,
			DefaultSets: body.DefaultSets, DefaultRestS: body.DefaultRestS, Archived: body.Archived,
		})
		if err != nil {
			apierr.Write(c, err)
			return
		}
		c.JSON(http.StatusOK, exerciseBody(e))
	}
}

// exerciseBody answers no sessions and no last date: workouts arrive with F-015 (05, "Exercises").
func exerciseBody(e exercisesvc.Exercise) apitypes.Exercise {
	return apitypes.Exercise{
		ID: e.ID, Name: e.Name, Laterality: e.Laterality, Measure: e.Measure, LoadMode: e.LoadMode,
		DefaultSets: e.DefaultSets, DefaultRestS: e.DefaultRestS, Archived: e.ArchivedAtMs != nil,
		CreatedAt: apitypes.Instant(e.CreatedAtMs), UpdatedAt: apitypes.Instant(e.UpdatedAtMs),
	}
}
