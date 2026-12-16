package servicetest_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/spushjo/wtrain/internal/database/dbtest"
	"github.com/spushjo/wtrain/internal/service/exercisesvc"
	"github.com/spushjo/wtrain/internal/service/servicetest"
	"github.com/spushjo/wtrain/internal/service/workoutsvc"
)

func TestSeedHistory(t *testing.T) {
	t.Run("writes_the_whole_fixture", func(t *testing.T) {
		var ref struct {
			Fixture struct {
				Counts map[string]int64 `json:"counts"`
			} `json:"fixture"`
		}
		raw, err := os.ReadFile(filepath.Join("..", "..", "..", "tools", "reference", "expected", "reference.json"))
		if err != nil || json.Unmarshal(raw, &ref) != nil || len(ref.Fixture.Counts) != 4 {
			t.Fatalf("read fixture.counts of reference.json (err %v): %v", err, ref.Fixture.Counts)
		}
		db := dbtest.InitDB(t)
		now := func() time.Time { return time.UnixMilli(1797150000000).UTC() }
		owner, other := dbtest.CreateUser(t, db, "owner"), dbtest.CreateUser(t, db, "coach")
		services := servicetest.Services{Exercises: exercisesvc.New(db, now), Workouts: workoutsvc.New(db, now)}
		ids := servicetest.SeedHistory(t, services, owner)

		for table, counted := range map[string]string{
			"exercises": "exercise", "workouts": "workout", "workout_exercises": "workout_exercise", "set_entries": "set_entry",
		} {
			var n int64
			if err := db.Table(counted).Where("user_id = ?", owner).Count(&n).Error; err != nil {
				t.Fatalf("count %s: %v", counted, err)
			}
			if want := ref.Fixture.Counts[table]; n != want {
				t.Errorf("the seeded owner has %d rows in %s, want fixture.counts.%s = %d", n, counted, table, want)
			}
		}
		var others int64
		if err := db.Table("set_entry").Where("user_id = ?", other).Count(&others).Error; err != nil || others != 0 {
			t.Errorf("another user has %d sets (err %v), want none: the fixture is the given user's", others, err)
		}
		if pullUp, err := services.Exercises.Get(t.Context(), owner, ids["pull-up"]); err != nil || pullUp.Name != "Pull-up" {
			t.Errorf("ids[pull-up] reads %+v (err %v), want the seeded Pull-up", pullUp.Exercise, err)
		}
	})
}
