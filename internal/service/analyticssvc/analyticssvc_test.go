package analyticssvc_test

import (
	"testing"
	"time"

	"github.com/spushjo/wtrain/internal/database/dbtest"
	"github.com/spushjo/wtrain/internal/service/analyticssvc"
)

func TestDashboard(t *testing.T) {
	t.Run("empty_database_first_run", func(t *testing.T) {
		db := dbtest.InitDB(t)
		owner := dbtest.CreateUser(t, db, "owner")
		now := func() time.Time { return time.UnixMilli(1797150000000).UTC() }
		d, err := analyticssvc.New(db, now).Dashboard(t.Context(), owner, nil)
		if err != nil {
			t.Fatalf("dashboard of an empty database: %v", err)
		}
		if d.HasNext || len(d.Insights) != 0 || len(d.Next.Ranking) != 0 {
			t.Errorf("an empty database suggests %+v with %d insight cards and %d days-since rows, want no next session and none",
				d.Next, len(d.Insights), len(d.Next.Ranking))
		}
		if d.HasExercises || d.HasWorkouts {
			t.Errorf("first_run is has_exercises %v, has_workouts %v, want both false so Today shows the checklist", d.HasExercises, d.HasWorkouts)
		}
		if d.AsOfMs != 1797150000000 || len(d.Weeks) != 12 {
			t.Errorf("without as_of the dashboard is as of %d with %d weeks, want the clock's %d and 12 empty weeks", d.AsOfMs, len(d.Weeks), int64(1797150000000))
		}
	})
}
