package workoutsvc_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/spushjo/wtrain/internal/database/dbtest"
	"github.com/spushjo/wtrain/internal/database/model"
	"github.com/spushjo/wtrain/internal/service/exercisesvc"
	"github.com/spushjo/wtrain/internal/service/servicetest"
	"github.com/spushjo/wtrain/internal/service/workoutsvc"
	"github.com/spushjo/wtrain/internal/uuidv7"
)

// prefillReference is the part of tools/reference/expected/reference.json prefill is checked against.
type prefillReference struct {
	Analytics struct {
		AsOfLocal   string `json:"as_of_local"`
		TimeZone    string `json:"time_zone"`
		NextSession struct {
			Exercise string `json:"exercise"`
			PerSet   []int  `json:"per_set"`
		} `json:"next_session"`
		Exercises map[string]struct {
			Last struct {
				Date  string `json:"date"`
				Value int    `json:"value"`
			} `json:"last"`
			WorkSets   []int `json:"work_sets"`
			NextTarget struct {
				Total  int64 `json:"total"`
				PerSet []int `json:"per_set"`
			} `json:"next_target"`
		} `json:"exercises"`
	} `json:"analytics"`
}

// seeded is the history fixture written for the owner, whose profile is in the fixture's zone.
type seeded struct {
	fixture
	ids  map[string]string // exercise ids by fixture key
	ref  prefillReference
	asOf int64 // the reference's as-of instant
}

func seedFixture(t *testing.T) seeded {
	t.Helper()
	f := setup(t)
	var ref prefillReference
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "tools", "reference", "expected", "reference.json"))
	if err == nil {
		err = json.Unmarshal(raw, &ref)
	}
	if err != nil {
		t.Fatalf("read reference.json: %v", err)
	}
	zone, err := time.LoadLocation(ref.Analytics.TimeZone)
	if err != nil {
		t.Fatalf("reference time zone %q: %v", ref.Analytics.TimeZone, err)
	}
	asOf, err := time.ParseInLocation("2006-01-02 15:04", ref.Analytics.AsOfLocal, zone)
	if err != nil {
		t.Fatalf("reference as_of_local %q: %v", ref.Analytics.AsOfLocal, err)
	}
	// setup's owner already has exercises named like the fixture's, so the fixture gets its own user.
	f.owner = dbtest.CreateUser(t, f.db, "athlete")
	if err := f.db.Model(&model.User{}).Where("id = ?", f.owner).Update("time_zone", ref.Analytics.TimeZone).Error; err != nil {
		t.Fatalf("set the athlete's time zone: %v", err)
	}
	ids := servicetest.SeedHistory(t, servicetest.Services{Exercises: exercisesvc.New(f.db, f.clock.Now), Workouts: f.svc}, f.owner)
	return seeded{fixture: f, ids: ids, ref: ref, asOf: asOf.UnixMilli()}
}

func (s seeded) prefill(t *testing.T, exercise string, asOf int64) workoutsvc.Prefill {
	t.Helper()
	p, err := s.svc.Prefill(t.Context(), s.owner, s.ids[exercise], &asOf)
	if err != nil {
		t.Fatalf("prefill %s: %v", exercise, err)
	}
	return p
}

func repsOf(sets []workoutsvc.PrefillSet) []int {
	reps := make([]int, len(sets))
	for i, s := range sets {
		reps[i] = -1
		if s.Reps != nil {
			reps[i] = *s.Reps
		}
	}
	return reps
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// localDate is the calendar date of ms in zone, as YYYY-MM-DD.
func localDate(t *testing.T, ms int64, zone string) string {
	t.Helper()
	loc, err := time.LoadLocation(zone)
	if err != nil {
		t.Fatalf("time zone %q: %v", zone, err)
	}
	return time.UnixMilli(ms).In(loc).Format(time.DateOnly)
}

const dayMs = 24 * hourMs

// logSession writes a workout of userID started at startedAt with one exercise and its sets, finished
// a quarter of an hour later unless unfinished. It returns the workout id.
func (f fixture) logSession(t *testing.T, userID, exerciseID string, startedAt int64, unfinished bool, sets ...workoutsvc.SetPut) string {
	t.Helper()
	put := started(startedAt)
	if !unfinished {
		put.EndedAtMs = ptr(startedAt + 15*minuteMs)
	}
	id, entry := uuidv7.New(), uuidv7.New()
	f.mustPutWorkout(t, userID, id, put)
	f.mustPutExercise(t, userID, entry, workoutsvc.ExercisePut{WorkoutID: id, ExerciseID: exerciseID})
	for i, set := range sets {
		set.WorkoutExerciseID, set.Position, set.CompletedAtMs = entry, i, ptr(startedAt+int64(i+1)*minuteMs)
		f.mustPutSet(t, userID, uuidv7.New(), set)
	}
	return id
}

// loaded is a set of n reps with loadG grams on a bilateral exercise.
func loaded(kind string, n int, loadG int64) workoutsvc.SetPut {
	return workoutsvc.SetPut{Kind: kind, Reps: ptr(n), LoadG: ptr(loadG), Side: "none"}
}

// lastWorkout names the last session for a failure message.
func lastWorkout(p workoutsvc.Prefill) string {
	if p.Last == nil {
		return "null"
	}
	return fmt.Sprintf("workout %s with %d sets", p.Last.WorkoutID, len(p.Last.Sets))
}

func loadsOf(sets []workoutsvc.PrefillSet) []int {
	loads := make([]int, len(sets))
	for i, s := range sets {
		loads[i] = -1
		if s.LoadG != nil {
			loads[i] = int(*s.LoadG)
		}
	}
	return loads
}

func TestPrefill(t *testing.T) {
	t.Run("fixture_pull_up_uses_target", func(t *testing.T) {
		s := seedFixture(t)
		ns := s.ref.Analytics.NextSession
		pullUp := s.ref.Analytics.Exercises[ns.Exercise]
		p := s.prefill(t, ns.Exercise, s.asOf)

		if p.Source != workoutsvc.SourceTarget {
			t.Errorf("Pull-up's source is %q, want %q: trained 9 days ago, so NS-2 sets the target", p.Source, workoutsvc.SourceTarget)
		}
		if got := repsOf(p.Sets); !equalInts(got, ns.PerSet) {
			t.Errorf("Pull-up's prefilled reps are %v, want next_session.per_set %v", got, ns.PerSet)
		}
		for i, set := range p.Sets {
			if set.Position != i || set.Side != "none" || set.DurationMs != nil || set.LoadG != nil {
				t.Errorf("prefilled set %d is %+v, want position %d, side none, no duration and no load (none last time)", i, set, i)
			}
		}
		if p.RestTargetS != 120 {
			t.Errorf("rest target is %d s, want Pull-up's default 120 s", p.RestTargetS)
		}
		if p.Target == nil || p.Target.Total != pullUp.NextTarget.Total || p.Target.LastValue != int64(pullUp.Last.Value) {
			t.Errorf("target is %+v, want total %d after a last total of %d", p.Target, pullUp.NextTarget.Total, pullUp.Last.Value)
		}
		if p.Last == nil {
			t.Fatalf("no last session, want the %s workout", pullUp.Last.Date)
		}
		if got := localDate(t, p.Last.StartedAtMs, s.ref.Analytics.TimeZone); got != pullUp.Last.Date {
			t.Errorf("the last session started on %s, want Pull-up's last session on %s", got, pullUp.Last.Date)
		}
		if stored := s.storedWorkout(t, p.Last.WorkoutID); stored.StartedAtMs != p.Last.StartedAtMs {
			t.Errorf("last names workout %s started at %d, but it is stored as started at %d", p.Last.WorkoutID, p.Last.StartedAtMs, stored.StartedAtMs)
		}
		total := 0
		for _, set := range p.Last.Sets {
			if set.WorkoutExerciseID == "" || set.Reps == nil {
				t.Fatalf("a last-session set is %+v, want a stored Pull-up set with reps", set)
			}
			total += *set.Reps
		}
		if wantSets := pullUp.WorkSets[len(pullUp.WorkSets)-1]; len(p.Last.Sets) != wantSets || total != pullUp.Last.Value {
			t.Errorf("the last session has %d sets totalling %d, want %d sets totalling %d", len(p.Last.Sets), total, wantSets, pullUp.Last.Value)
		}
	})

	t.Run("fixture_pistol_squat_each_side", func(t *testing.T) {
		s := seedFixture(t)
		p := s.prefill(t, "pistol-squat", s.asOf)
		want := s.ref.Analytics.Exercises["pistol-squat"].NextTarget.PerSet
		if got := repsOf(p.Sets); p.Source != workoutsvc.SourceTarget || !equalInts(got, want) {
			t.Errorf("Pistol squat is prefilled from %q with reps %v, want the target's per_set %v", p.Source, got, want)
		}
		for _, set := range p.Sets {
			if set.Side != "each" {
				t.Errorf("set %d of Pistol squat is on side %q, want each: a unilateral target is per side", set.Position, set.Side)
			}
		}
	})

	t.Run("fixture_plank_prefills_seconds", func(t *testing.T) {
		s := seedFixture(t)
		p := s.prefill(t, "plank", s.asOf)
		perSet := s.ref.Analytics.Exercises["plank"].NextTarget.PerSet
		if len(p.Sets) != len(perSet) {
			t.Fatalf("Plank has %d prefilled sets, want %d", len(p.Sets), len(perSet))
		}
		for i, set := range p.Sets {
			if set.Reps != nil || set.DurationMs == nil || *set.DurationMs != int64(perSet[i])*1000 {
				t.Errorf("Plank set %d is %+v, want no reps and %d s in duration_ms", i, set, perSet[i])
			}
		}
	})

	t.Run("no_history_uses_defaults", func(t *testing.T) {
		f := setup(t)
		for name, tc := range map[string]struct {
			id, side string
		}{"Back squat": {f.squat, "none"}, "Pistol squat": {f.pistol, "each"}} {
			p, err := f.svc.Prefill(t.Context(), f.owner, tc.id, nil)
			if err != nil {
				t.Fatalf("prefill %s: %v", name, err)
			}
			if p.Source != workoutsvc.SourceDefaults || p.Target != nil || p.Last != nil || p.RestTargetS != 120 {
				t.Errorf("%s, never trained, is prefilled from %q with target %+v, last %+v and rest %d s; want defaults, no target, no last session, 120 s",
					name, p.Source, p.Target, p.Last, p.RestTargetS)
			}
			if got := repsOf(p.Sets); !equalInts(got, []int{-1, -1, -1, -1, -1}) {
				t.Errorf("%s's prefilled reps are %v (-1 is null), want default_sets = 5 sets without reps", name, got)
			}
			for i, set := range p.Sets {
				if set.Position != i || set.Side != tc.side || set.LoadG != nil || set.DurationMs != nil {
					t.Errorf("%s's default set %d is %+v, want position %d on side %s and nothing else", name, i, set, i, tc.side)
				}
			}
		}
	})

	t.Run("reentry_repeats_last_session", func(t *testing.T) {
		f := setup(t)
		last := f.logSession(t, f.owner, f.squat, startMs-20*dayMs, false,
			loaded("warmup", 5, 40000), loaded("work", 5, 100000), loaded("work", 3, 105000))
		p, err := f.svc.Prefill(t.Context(), f.owner, f.squat, nil)
		if err != nil {
			t.Fatalf("prefill: %v", err)
		}
		if p.Source != workoutsvc.SourceLastSession || p.Target == nil || p.Target.Reason != "ns.reason.reentry" {
			t.Fatalf("after 20 days off the source is %q with target %+v, want last_session and the re-entry target", p.Source, p.Target)
		}
		if got, want := repsOf(p.Sets), []int{5, 3}; !equalInts(got, want) {
			t.Errorf("the repeated reps are %v, want the last session's work sets %v without its warm-up", got, want)
		}
		if got, want := loadsOf(p.Sets), []int{100000, 105000}; !equalInts(got, want) {
			t.Errorf("the repeated loads are %v g, want the last session's %v g", got, want)
		}
		if p.Last == nil || p.Last.WorkoutID != last || len(p.Last.Sets) != 3 {
			t.Errorf("last is %v, want workout %s with all 3 of its sets", lastWorkout(p), last)
		}
	})

	t.Run("loads_come_from_the_same_position", func(t *testing.T) {
		f := setup(t)
		f.logSession(t, f.owner, f.squat, startMs-3*dayMs, false, loaded("warmup", 5, 40000), loaded("work", 5, 100000), loaded("work", 5, 105000))
		p, err := f.svc.Prefill(t.Context(), f.owner, f.squat, nil)
		if err != nil {
			t.Fatalf("prefill: %v", err)
		}
		if got, want := repsOf(p.Sets), []int{3, 2, 2, 2, 2}; p.Source != workoutsvc.SourceTarget || !equalInts(got, want) {
			t.Errorf("Back squat is prefilled from %q with reps %v, want 11 reps (10 + 1) over 5 sets: %v", p.Source, got, want)
		}
		if got, want := loadsOf(p.Sets), []int{100000, 105000, -1, -1, -1}; !equalInts(got, want) {
			t.Errorf("the prefilled loads are %v g (-1 is null), want each work set's load at its position: %v", got, want)
		}
	})

	t.Run("leaves_out_the_workout_in_progress", func(t *testing.T) {
		s := seedFixture(t)
		s.logSession(t, s.owner, s.ids["pull-up"], s.asOf-30*minuteMs, true, reps("", 0, 9), reps("", 0, 9))
		p := s.prefill(t, "pull-up", s.asOf)
		if got, want := repsOf(p.Sets), s.ref.Analytics.NextSession.PerSet; !equalInts(got, want) {
			t.Errorf("with two sets logged in this workout, the reps are %v, want the targets still at %v", got, want)
		}
		if got, want := localDate(t, p.Last.StartedAtMs, s.ref.Analytics.TimeZone), s.ref.Analytics.Exercises["pull-up"].Last.Date; got != want {
			t.Errorf("the last session is from %s, want %s: the workout in progress is the session being planned", got, want)
		}
	})

	t.Run("counts_an_unfinished_workout_older_than_12_hours", func(t *testing.T) {
		s := seedFixture(t)
		forgotten := s.logSession(t, s.owner, s.ids["pull-up"], s.asOf-13*hourMs, true, reps("", 0, 9))
		p := s.prefill(t, "pull-up", s.asOf)
		if p.Last == nil || p.Last.WorkoutID != forgotten {
			t.Errorf("last is %v, want workout %s of 13 hours ago, never finished: it is no longer in progress", lastWorkout(p), forgotten)
		}
	})

	t.Run("ignores_workouts_after_as_of", func(t *testing.T) {
		s := seedFixture(t)
		s.logSession(t, s.owner, s.ids["pull-up"], s.asOf+hourMs, false, reps("", 0, 20), reps("", 0, 20))
		p := s.prefill(t, "pull-up", s.asOf)
		if got, want := repsOf(p.Sets), s.ref.Analytics.NextSession.PerSet; !equalInts(got, want) {
			t.Errorf("with a workout an hour after as_of, the reps are %v, want %v as of then", got, want)
		}
	})

	t.Run("other_users_exercise_is_not_found", func(t *testing.T) {
		f := setup(t)
		_, err := f.svc.Prefill(t.Context(), f.owner, f.othersPullUp, nil)
		wantNotFound(t, err, "prefill of another user's exercise")
	})
}
