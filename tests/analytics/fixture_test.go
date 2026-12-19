package analytics_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/spushjo/wtrain/internal/analytics"
	"github.com/spushjo/wtrain/internal/textkey"
)

// fixture is tests/testdata/history/history.json as analytics input, every exercise ID being its key.
type fixture struct {
	keys      []string // in the order of the file
	timeZone  string
	exercises []analytics.Exercise
	workouts  []analytics.Workout
}

func loadFixture(t *testing.T) fixture {
	t.Helper()
	var raw struct {
		Profile struct {
			TimeZone string `json:"time_zone"`
		} `json:"profile"`
		Exercises []struct {
			Key, Name, Laterality, Measure string
			DefaultSets                    int `json:"default_sets"`
		} `json:"exercises"`
		Workouts []struct {
			ID        string `json:"id"`
			StartedAt string `json:"started_at"`
			TimeZone  string `json:"time_zone"`
			Exercises []struct {
				ID       string `json:"id"`
				Exercise string `json:"exercise"`
				Position int    `json:"position"`
				Sets     []struct {
					Kind       string `json:"kind"`
					Side       string `json:"side"`
					Reps       *int64 `json:"reps"`
					DurationMS *int64 `json:"duration_ms"`
					LoadG      *int64 `json:"load_g"`
				} `json:"sets"`
			} `json:"exercises"`
		} `json:"workouts"`
	}
	readJSON(t, "tests/testdata/history/history.json", &raw)
	f := fixture{timeZone: raw.Profile.TimeZone}
	for _, e := range raw.Exercises {
		f.keys = append(f.keys, e.Key)
		f.exercises = append(f.exercises, analytics.Exercise{
			ID: e.Key, NameKey: textkey.Normalize(e.Name), Laterality: analytics.Laterality(e.Laterality), Measure: analytics.Measure(e.Measure),
			DefaultSets: e.DefaultSets,
		})
	}
	for _, w := range raw.Workouts {
		started, err := time.Parse(time.RFC3339, w.StartedAt)
		if err != nil {
			t.Fatalf("fixture workout %s: started_at %q: %v", w.ID, w.StartedAt, err)
		}
		wo := analytics.Workout{ID: w.ID, StartedAtMS: started.UnixMilli(), TimeZone: w.TimeZone}
		for _, we := range w.Exercises {
			x := analytics.WorkoutExercise{ID: we.ID, ExerciseID: we.Exercise, Position: we.Position}
			for _, s := range we.Sets {
				x.Sets = append(x.Sets, analytics.Set{Kind: analytics.SetKind(s.Kind), Side: analytics.Side(s.Side), Reps: s.Reps, DurationMS: s.DurationMS, LoadG: s.LoadG})
			}
			wo.Exercises = append(wo.Exercises, x)
		}
		f.workouts = append(f.workouts, wo)
	}
	return f
}

func (f fixture) history(t *testing.T) analytics.History {
	t.Helper()
	h, err := analytics.BuildHistory(f.exercises, f.workouts)
	if err != nil {
		t.Fatalf("building the history of the fixture: %v", err)
	}
	return h
}

func (f fixture) points(t *testing.T, key string) []analytics.Point {
	t.Helper()
	points, _ := analytics.Points(f.history(t).Sessions[key])
	return points
}

// reference is the part of tools/reference/expected/reference.json the metrics are checked against.
type reference struct {
	Analytics struct {
		TimeZone  string                 `json:"time_zone"`
		Exercises map[string]refExercise `json:"exercises"`
		GapEffect struct {
			Events                  []refLongGap `json:"events"`
			EventCount              int          `json:"event_count"`
			AggregateShown          bool         `json:"aggregate_shown"`
			MedianPctAfterLongGap   *float64     `json:"median_pct_after_long_gap"`
			MedianPctAfterNormalGap *float64     `json:"median_pct_after_normal_gap"`
		} `json:"gap_effect"`
		Weeks       map[string]refWeek `json:"weeks"`
		Consistency refConsistency     `json:"consistency"`
		Rotation    struct {
			Shown            bool    `json:"shown"`
			EligibleWorkouts int     `json:"eligible_workouts"`
			Followed         int     `json:"followed"`
			AdherencePct     float64 `json:"adherence_pct"`
			Checks           []struct {
				Date        string `json:"date"`
				Trained     string `json:"trained"`
				LeastRecent string `json:"least_recent"`
				Followed    bool   `json:"followed"`
			} `json:"checks"`
		} `json:"rotation"`
		NextSession struct {
			Exercise      string  `json:"exercise"`
			DaysSinceLast int     `json:"days_since_last"`
			LastValue     int64   `json:"last_value"`
			Total         int64   `json:"total"`
			PerSet        []int64 `json:"per_set"`
			Ranking       []struct {
				Exercise      string `json:"exercise"`
				DaysSinceLast int    `json:"days_since_last"`
			} `json:"ranking"`
		} `json:"next_session"`
		Dashboard struct {
			AsOf        string `json:"as_of"`
			NextSession struct {
				ReasonKey     string            `json:"reason_key"`
				NotTrainedYet []json.RawMessage `json:"not_trained_yet"`
			} `json:"next_session"`
		} `json:"dashboard"`
	} `json:"analytics"`
}

type refExercise struct {
	Values         []int64  `json:"values"`
	WorkSets       []int    `json:"work_sets"`
	Dates          []string `json:"dates"`
	LastVsPrevious struct {
		Previous   int64 `json:"previous"`
		Last       int64 `json:"last"`
		Delta      int64 `json:"delta"`
		LastIsPR   bool  `json:"last_is_pr"`
		PreviousPR int64 `json:"previous_pr"`
	} `json:"last_vs_previous"`
	DaysSinceLast int `json:"days_since_last"`
	PREvents      []struct {
		Date         string `json:"date"`
		Value        int64  `json:"value"`
		FirstSession bool   `json:"first_session"`
	} `json:"pr_events"`
	CurrentPR struct {
		Value int64  `json:"value"`
		Date  string `json:"date"`
	} `json:"current_pr"`
	GapsDays      []int        `json:"gaps_days"`
	MedianGapDays float64      `json:"median_gap_days"`
	MaxGapDays    int          `json:"max_gap_days"`
	LongGaps      []refLongGap `json:"long_gaps"`
	SpanDays      int          `json:"span_days"`
	Trend         struct {
		Shown       bool     `json:"shown"`
		Reliability string   `json:"reliability"`
		Pairs       int      `json:"pairs"`
		Slope       *float64 `json:"slope_per_week"`
		P25         *float64 `json:"slope_per_week_p25"`
		P75         *float64 `json:"slope_per_week_p75"`
		Relative    *float64 `json:"relative_pct_per_week"`
	} `json:"trend"`
	PlateauTimeline []struct {
		Date   string `json:"date"`
		Value  int64  `json:"value"`
		Status string `json:"status"`
	} `json:"plateau_timeline"`
	PlateauNow string `json:"plateau_now"`
	NextTarget struct {
		Total  int64   `json:"total"`
		PerSet []int64 `json:"per_set"`
		Reason string  `json:"reason"`
	} `json:"next_target"`
}

type refLongGap struct {
	From        string  `json:"from"`
	To          string  `json:"to"`
	Days        int     `json:"days"`
	ValueBefore int64   `json:"value_before"`
	ValueAfter  int64   `json:"value_after"`
	Delta       int64   `json:"delta"`
	DeltaPct    float64 `json:"delta_pct"`
	Exercise    string  `json:"exercise"`
}

type refWeek struct {
	Monday      string           `json:"monday"`
	Workouts    int              `json:"workouts"`
	Sets        int              `json:"sets"`
	Totals      map[string]int64 `json:"totals"`
	LoadVolumeG int64            `json:"load_volume_g"`
}

type refConsistency struct {
	TotalWorkouts           int      `json:"total_workouts"`
	CompleteWeeks           int      `json:"complete_weeks"`
	Last4Weeks              []string `json:"last4_weeks"`
	Last4Workouts           int      `json:"last4_workouts"`
	Last4PerWeek            float64  `json:"last4_per_week"`
	Prev4Weeks              []string `json:"prev4_weeks"`
	Prev4PerWeek            float64  `json:"prev4_per_week"`
	AllCompleteWeeksPerWeek float64  `json:"all_complete_weeks_per_week"`
	MedianGapDays           float64  `json:"median_gap_between_workouts_days"`
	LongestGap              struct {
		Days int    `json:"days"`
		From string `json:"from"`
		To   string `json:"to"`
	} `json:"longest_gap_between_workouts"`
	WeeksWithZeroWorkouts []string `json:"weeks_with_zero_workouts"`
}

func loadReference(t *testing.T) reference {
	t.Helper()
	var r reference
	readJSON(t, "tools/reference/expected/reference.json", &r)
	return r
}

// asOf is the reference's as-of instant as a local date in the profile time zone.
func (r reference) asOf(t *testing.T) analytics.Date {
	t.Helper()
	instant, err := time.Parse(time.RFC3339, r.Analytics.Dashboard.AsOf)
	if err != nil {
		t.Fatalf("reference as_of %q: %v", r.Analytics.Dashboard.AsOf, err)
	}
	d, err := analytics.LocalDate(instant.UnixMilli(), r.Analytics.TimeZone)
	if err != nil {
		t.Fatalf("as-of date of the reference: %v", err)
	}
	return d
}

func readJSON(t *testing.T, repoPath string, v any) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(repoPath)))
	if err != nil {
		t.Fatalf("reading %s: %v", repoPath, err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatalf("parsing %s: %v", repoPath, err)
	}
}

// within is the golden tolerance: half a unit of the last decimal the reference stores.
func within(got, want, tolerance float64) bool {
	d := got - want
	return d <= tolerance && d >= -tolerance
}

func show(v *float64) string {
	if v == nil {
		return "none"
	}
	return strconv.FormatFloat(*v, 'f', -1, 64)
}
