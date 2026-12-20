package controller

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/service/exportsvc"
	"github.com/spushjo/wtrain/internal/web/apierr"
	"github.com/spushjo/wtrain/internal/web/apitypes"
	"github.com/spushjo/wtrain/internal/web/middleware"
)

// ExportSetsCSV answers GET /api/v1/export/sets.csv, streaming one line per set.
func ExportSetsCSV(svc *exportsvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		name, write, err := svc.SetsCSV(c.Request.Context(), middleware.PrincipalOf(c).UserID)
		if err != nil {
			apierr.Write(c, err)
			return
		}
		attach(c, "text/csv; charset=utf-8", name)
		if err := write(c.Writer); err != nil {
			// Once lines are sent an envelope would land inside the CSV; the cut-off body is the signal.
			if c.Writer.Written() {
				slog.ErrorContext(c.Request.Context(), "export stopped", "err", err, "request_id", c.Writer.Header().Get("X-Request-ID"))
				c.Abort()
				return
			}
			c.Writer.Header().Del("Content-Disposition")
			apierr.Write(c, err)
		}
	}
}

// ExportFullJSON answers GET /api/v1/export/full.json.
func ExportFullJSON(svc *exportsvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		full, err := svc.Full(c.Request.Context(), middleware.PrincipalOf(c).UserID)
		if err != nil {
			apierr.Write(c, err)
			return
		}
		attach(c, "application/json; charset=utf-8", full.FileName)
		c.JSON(http.StatusOK, fullExportBody(full))
	}
}

func attach(c *gin.Context, contentType, filename string) {
	c.Header("Content-Type", contentType)
	c.Header("Content-Disposition", `attachment; filename="`+filename+`"`)
}

func fullExportBody(f exportsvc.Full) apitypes.FullExport {
	u := f.User
	body := apitypes.FullExport{
		Format: "wtrain.export.v1", ExportedAt: apitypes.Instant(f.ExportedAtMs),
		Profile: apitypes.Profile{
			ID: u.ID, Username: u.Username, TimeZone: u.TimeZone, UnitSystem: u.UnitSystem,
			Locale: u.Locale, Theme: u.Theme, Accent: u.Accent, SetupCompletedAt: instantOrNull(u.SetupCompletedAtMs),
		},
		Exercises: make([]apitypes.ExportExercise, 0, len(f.Exercises)),
		Workouts:  make([]apitypes.ExportWorkout, 0, len(f.Workouts)),
	}
	for _, e := range f.Exercises {
		body.Exercises = append(body.Exercises, apitypes.ExportExercise{
			ID: e.ID, Name: e.Name, Laterality: e.Laterality, Measure: e.Measure, LoadMode: e.LoadMode,
			DefaultSets: e.DefaultSets, DefaultRestS: e.DefaultRestS, ArchivedAt: instantOrNull(e.ArchivedAtMs),
			CreatedAt: apitypes.Instant(e.CreatedAtMs), UpdatedAt: apitypes.Instant(e.UpdatedAtMs),
		})
	}
	for _, w := range f.Workouts {
		out := apitypes.ExportWorkout{
			ID: w.ID, StartedAt: apitypes.Instant(w.StartedAtMs), TimeZone: w.TimeZone, EndedAt: instantOrNull(w.EndedAtMs),
			BodyweightG: w.BodyweightG, Notes: w.Notes, Exercises: make([]apitypes.ExportWorkoutExercise, 0, len(w.Exercises)),
			CreatedAt: apitypes.Instant(w.CreatedAtMs), UpdatedAt: apitypes.Instant(w.UpdatedAtMs),
		}
		for _, e := range w.Exercises {
			entry := apitypes.ExportWorkoutExercise{
				ID: e.ID, ExerciseID: e.ExerciseID, Position: e.Position, RestTargetS: e.RestTargetS, Notes: e.Notes,
				Sets: make([]apitypes.SetEntry, 0, len(e.Sets)), CreatedAt: apitypes.Instant(e.CreatedAtMs), UpdatedAt: apitypes.Instant(e.UpdatedAtMs),
			}
			for _, s := range e.Sets {
				entry.Sets = append(entry.Sets, setBody(s))
			}
			out.Exercises = append(out.Exercises, entry)
		}
		body.Workouts = append(body.Workouts, out)
	}
	return body
}
