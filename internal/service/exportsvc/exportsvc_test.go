package exportsvc_test

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/spushjo/wtrain/internal/database/dbtest"
	"github.com/spushjo/wtrain/internal/service/exercisesvc"
	"github.com/spushjo/wtrain/internal/service/exportsvc"
	"github.com/spushjo/wtrain/internal/service/servicetest"
	"github.com/spushjo/wtrain/internal/service/workoutsvc"
)

// header is the column list of 02-export.md, "Export".
var header = []string{
	"workout_id", "started_at_utc", "time_zone", "local_date", "local_time", "exercise", "exercise_id", "position",
	"kind", "reps", "duration_s", "load_kg", "side", "rir", "completed_at_utc", "workout_notes",
}

// reference is the part of tools/reference/expected/reference.json the export is checked against.
type reference struct {
	Fixture struct {
		Counts struct {
			Exercises        int `json:"exercises"`
			Workouts         int `json:"workouts"`
			WorkoutExercises int `json:"workout_exercises"`
			SetEntries       int `json:"set_entries"`
		} `json:"counts"`
	} `json:"fixture"`
	Analytics struct {
		Exercises map[string]struct {
			Values []int    `json:"values"`
			Dates  []string `json:"dates"`
		} `json:"exercises"`
	} `json:"analytics"`
}

type fixture struct {
	owner     string
	svc       *exportsvc.Service
	exercises *exercisesvc.Service
	workouts  *workoutsvc.Service
	ref       reference
}

var now = time.UnixMilli(1797150000000).UTC()

func newFixture(t *testing.T, seed bool) fixture {
	t.Helper()
	var f fixture
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "tools", "reference", "expected", "reference.json"))
	if err == nil {
		err = json.Unmarshal(raw, &f.ref)
	}
	if err != nil {
		t.Fatalf("read reference.json: %v", err)
	}
	db := dbtest.InitDB(t)
	clock := func() time.Time { return now }
	f.owner = dbtest.CreateUser(t, db, "owner")
	f.svc, f.exercises, f.workouts = exportsvc.New(db, clock), exercisesvc.New(db, clock), workoutsvc.New(db, clock)
	if seed {
		servicetest.SeedHistory(t, servicetest.Services{Exercises: f.exercises, Workouts: f.workouts}, f.owner)
	}
	return f
}

// rows writes the owner's CSV and parses it, checking the header; each row maps column to cell.
func (f fixture) rows(t *testing.T) []map[string]string {
	t.Helper()
	var buf bytes.Buffer
	_, write, err := f.svc.SetsCSV(t.Context(), f.owner)
	if err == nil {
		err = write(&buf)
	}
	if err != nil {
		t.Fatalf("write the CSV: %v", err)
	}
	if bytes.HasPrefix(buf.Bytes(), []byte("\xef\xbb\xbf")) {
		t.Errorf("the CSV starts with a byte order mark; 02-export.md says UTF-8 without BOM")
	}
	records, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatalf("the CSV does not parse as RFC 4180: %v\n%s", err, buf.String())
	}
	if len(records) == 0 || !slices.Equal(records[0], header) {
		t.Fatalf("the CSV header is %v, want the columns of 02-export.md: %v", records[:min(1, len(records))], header)
	}
	rows := make([]map[string]string, 0, len(records)-1)
	for _, rec := range records[1:] {
		row := map[string]string{}
		for i, col := range header {
			row[col] = rec[i]
		}
		rows = append(rows, row)
	}
	return rows
}

func TestExportCSV(t *testing.T) {
	t.Run("fixture_has_254_lines", func(t *testing.T) {
		f := newFixture(t, true)
		rows := f.rows(t)
		if want := f.ref.Fixture.Counts.SetEntries; len(rows) != want {
			t.Fatalf("the CSV has %d data lines, want one per set: %d (fixture.counts.set_entries)", len(rows), want)
		}
		for i := 1; i < len(rows); i++ {
			if rows[i]["started_at_utc"] < rows[i-1]["started_at_utc"] {
				t.Fatalf("line %d starts at %s after a line of %s: sets are not in workout order", i+1, rows[i]["started_at_utc"], rows[i-1]["started_at_utc"])
			}
		}
	})

	t.Run("pull_up_totals_match_reference", func(t *testing.T) {
		f := newFixture(t, true)
		totals := map[string]int{}
		var warmup bool
		for _, row := range f.rows(t) {
			if row["exercise"] != "Pull-up" {
				continue
			}
			if row["kind"] == "warmup" && row["local_date"] == "2026-11-30" {
				warmup = true
			}
			if row["kind"] != "work" {
				continue
			}
			reps, err := strconv.Atoi(row["reps"])
			if err != nil {
				t.Fatalf("a Pull-up work set has reps %q, want an integer: %v", row["reps"], err)
			}
			totals[row["local_date"]] += reps
		}
		want := f.ref.Analytics.Exercises["pull-up"]
		if len(totals) != len(want.Dates) {
			t.Errorf("the CSV has Pull-up work sets on %d days, want %d sessions: %v", len(totals), len(want.Dates), totals)
		}
		for i, date := range want.Dates {
			if totals[date] != want.Values[i] {
				t.Errorf("Pull-up on %s sums to %d reps over its work rows, want %d (reference.json)", date, totals[date], want.Values[i])
			}
		}
		if !warmup {
			t.Errorf("the Pull-up warm-up set of 2026-11-30 is missing or not kind=warmup")
		}
	})

	t.Run("formula_cells_are_quoted", func(t *testing.T) {
		f := newFixture(t, false)
		ex, err := f.exercises.Create(t.Context(), f.owner, exercisesvc.Create{Name: "@Front lever", Laterality: "bilateral", Measure: "reps", LoadMode: "bodyweight"})
		if err != nil {
			t.Fatalf("create exercise: %v", err)
		}
		notes := []string{"=HYPERLINK(\"http://x\")", "+1 rep", "-2 kg", "@SUM(A1)", "Hotel gym, \"quiet\""}
		for i, note := range notes {
			f.logOneSet(t, i, ex.ID, note)
		}
		want := []string{"'=HYPERLINK(\"http://x\")", "'+1 rep", "'-2 kg", "'@SUM(A1)", "Hotel gym, \"quiet\""}
		rows := f.rows(t)
		if len(rows) != len(want) {
			t.Fatalf("the CSV has %d lines, want %d", len(rows), len(want))
		}
		for i, row := range rows {
			if row["workout_notes"] != want[i] {
				t.Errorf("the note %q is written as %q, want %q so a spreadsheet does not run it", notes[i], row["workout_notes"], want[i])
			}
			if row["exercise"] != "'@Front lever" {
				t.Errorf("the exercise name @Front lever is written as %q, want it prefixed with a single quote", row["exercise"])
			}
		}
	})

	t.Run("stored_units_become_local_time_and_decimals", func(t *testing.T) {
		f := newFixture(t, true)
		first := f.rows(t)[0]
		// The example column of 02-export.md is the fixture's first set.
		want := map[string]string{
			"started_at_utc": "2026-09-28T15:30:00.000Z", "time_zone": "Europe/Istanbul", "local_date": "2026-09-28",
			"local_time": "18:30:00", "exercise": "Pull-up", "position": "0", "kind": "work", "reps": "6",
			"duration_s": "", "load_kg": "", "side": "none", "rir": "", "completed_at_utc": "2026-09-28T15:32:30.000Z",
		}
		for col, v := range want {
			if first[col] != v {
				t.Errorf("the first line's %s is %q, want %q (02-export.md, \"Export\")", col, first[col], v)
			}
		}

		f = newFixture(t, false)
		plank, err := f.exercises.Create(t.Context(), f.owner, exercisesvc.Create{Name: "Weighted plank", Laterality: "bilateral", Measure: "time", LoadMode: "external"})
		if err != nil {
			t.Fatalf("create exercise: %v", err)
		}
		f.logSet(t, 0, plank.ID, "", workoutsvc.SetPut{Kind: "work", Side: "none", DurationMs: new(int64(45250)), LoadG: new(int64(2500)), Rir: new(2)})
		row := f.rows(t)[0]
		for col, v := range map[string]string{"duration_s": "45.25", "load_kg": "2.5", "reps": "", "rir": "2", "completed_at_utc": ""} {
			if row[col] != v {
				t.Errorf("45 250 ms at 2 500 g with RIR 2 and no completion writes %s as %q, want %q", col, row[col], v)
			}
		}
	})
}

func TestExportFull(t *testing.T) {
	t.Run("holds_every_row", func(t *testing.T) {
		f := newFixture(t, true)
		full, err := f.svc.Full(t.Context(), f.owner)
		if err != nil {
			t.Fatalf("full export: %v", err)
		}
		var workoutExercises, sets int
		for _, w := range full.Workouts {
			workoutExercises += len(w.Exercises)
			for _, we := range w.Exercises {
				sets += len(we.Sets)
			}
		}
		c := f.ref.Fixture.Counts
		got := []int{len(full.Exercises), len(full.Workouts), workoutExercises, sets}
		if want := []int{c.Exercises, c.Workouts, c.WorkoutExercises, c.SetEntries}; !slices.Equal(got, want) {
			t.Errorf("the export holds %v exercises, workouts, workout exercises and sets, want %v (fixture.counts)", got, want)
		}
		if full.User.ID != f.owner || full.ExportedAtMs != now.UnixMilli() {
			t.Errorf("the export is of user %s at %d, want the owner %s at the clock's %d", full.User.ID, full.ExportedAtMs, f.owner, now.UnixMilli())
		}
	})
}

// logSet writes a workout n with one exercise and the set p, started n days after the fixture's last day.
func (f fixture) logSet(t *testing.T, n int, exerciseID, notes string, p workoutsvc.SetPut) {
	t.Helper()
	ctx := t.Context()
	workoutID, entryID, setID := testID(0x50, n), testID(0x51, n), testID(0x52, n)
	start := now.Add(time.Duration(n) * 24 * time.Hour).UnixMilli()
	if _, _, err := f.workouts.PutWorkout(ctx, f.owner, workoutID, workoutsvc.Put{StartedAtMs: start, TimeZone: "Europe/Istanbul", Notes: notes}); err != nil {
		t.Fatalf("put workout: %v", err)
	}
	if _, _, err := f.workouts.PutExercise(ctx, f.owner, entryID, workoutsvc.ExercisePut{WorkoutID: workoutID, ExerciseID: exerciseID}); err != nil {
		t.Fatalf("put workout exercise: %v", err)
	}
	p.WorkoutExerciseID = entryID
	if _, _, err := f.workouts.PutSet(ctx, f.owner, setID, p); err != nil {
		t.Fatalf("put set: %v", err)
	}
}

func (f fixture) logOneSet(t *testing.T, n int, exerciseID, notes string) {
	t.Helper()
	f.logSet(t, n, exerciseID, notes, workoutsvc.SetPut{Kind: "work", Side: "none", Reps: new(5)})
}

func testID(kind, n int) string { return fmt.Sprintf("019b%02x00-0000-7000-8000-%012x", kind, n) }
