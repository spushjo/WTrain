package controller_test

import (
	"encoding/json"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/spushjo/wtrain/internal/service/exercisesvc"
	"github.com/spushjo/wtrain/internal/service/servicetest"
	"github.com/spushjo/wtrain/internal/service/workoutsvc"
	"github.com/spushjo/wtrain/internal/web/webtest"
)

// fixtureAsOf is reference.json's as-of instant, 2026-12-13 12:00 in Istanbul.
const fixtureAsOf = "2026-12-13T09:00:00.000Z"

// analyticsReference is the part of tools/reference/expected/reference.json the endpoints are checked against.
type analyticsReference struct {
	TimeZone  string          `json:"time_zone"`
	Dashboard json.RawMessage `json:"dashboard"`
	Exercises map[string]struct {
		Name     string   `json:"name"`
		Values   []int64  `json:"values"`
		WorkSets []int    `json:"work_sets"`
		Dates    []string `json:"dates"`
		PREvents []struct {
			Date         string `json:"date"`
			FirstSession bool   `json:"first_session"`
		} `json:"pr_events"`
		Trend struct {
			Reliability        string  `json:"reliability"`
			SlopePerWeek       float64 `json:"slope_per_week"`
			P25PerWeek         float64 `json:"slope_per_week_p25"`
			P75PerWeek         float64 `json:"slope_per_week_p75"`
			RelativePctPerWeek float64 `json:"relative_pct_per_week"`
		} `json:"trend"`
		PlateauNow string `json:"plateau_now"`
		CurrentPR  struct {
			Date string `json:"date"`
		} `json:"current_pr"`
		LongGaps []struct {
			From string `json:"from"`
			To   string `json:"to"`
			Days int    `json:"days"`
		} `json:"long_gaps"`
		NextTarget struct {
			Total int64 `json:"total"`
		} `json:"next_target"`
	} `json:"exercises"`
	GapEffect struct {
		EventCount int     `json:"event_count"`
		Long       float64 `json:"median_pct_after_long_gap"`
		Normal     float64 `json:"median_pct_after_normal_gap"`
	} `json:"gap_effect"`
	Weeks map[string]struct {
		Totals map[string]int64 `json:"totals"`
	} `json:"weeks"`
}

// fixtureOwner is a logged-in owner in the fixture's time zone with the history fixture seeded.
type fixtureOwner struct {
	owner
	ids map[string]string // exercise ids by fixture key
	ref analyticsReference
}

func seededOwner(t *testing.T) fixtureOwner {
	t.Helper()
	var ref struct {
		Analytics analyticsReference `json:"analytics"`
	}
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "tools", "reference", "expected", "reference.json"))
	if err == nil {
		err = json.Unmarshal(raw, &ref)
	}
	if err != nil {
		t.Fatalf("read reference.json: %v", err)
	}
	o := newOwner(t)
	if code, errCode, _ := o.send(http.MethodPatch, "api/v1/profile", `{"time_zone":"`+ref.Analytics.TimeZone+`"}`); code != http.StatusOK {
		t.Fatalf("setting the owner's time zone answered %d %s", code, errCode)
	}
	var userID string
	if err := o.s.DB.Table("user").Select("id").Where("username = ?", "owner").Scan(&userID).Error; err != nil || userID == "" {
		t.Fatalf("read the owner's id (err %v)", err)
	}
	services := servicetest.Services{Exercises: exercisesvc.New(o.s.DB, o.s.Clock.Now), Workouts: workoutsvc.New(o.s.DB, o.s.Clock.Now)}
	ids := servicetest.SeedHistory(t, services, userID)
	return fixtureOwner{owner: o, ids: ids, ref: ref.Analytics}
}

// keyed decodes raw and puts each exercise's fixture key in place of its id, wherever the id appears
// (03-analytics.md, "Golden-test contract").
func (f fixtureOwner) keyed(t *testing.T, raw []byte) any {
	t.Helper()
	keys := map[string]string{}
	for key, id := range f.ids {
		keys[id] = key
	}
	var walk func(v any) any
	walk = func(v any) any {
		switch v := v.(type) {
		case map[string]any:
			for k, inner := range v {
				v[k] = walk(inner)
			}
		case []any:
			for i, inner := range v {
				v[i] = walk(inner)
			}
		case string:
			if key, ok := keys[v]; ok {
				return key
			}
		}
		return v
	}
	return walk(jsonValue(t, string(raw)))
}

func TestDashboard(t *testing.T) {
	t.Run("fixture_matches_reference", func(t *testing.T) {
		f := seededOwner(t)
		raw := mustGet(t, f.owner, "api/v1/analytics/dashboard?as_of="+fixtureAsOf)
		got, want := f.keyed(t, raw), jsonValue(t, string(f.ref.Dashboard))
		if !reflect.DeepEqual(got, want) {
			gotJSON, _ := json.MarshalIndent(got, "", " ")
			t.Errorf("the dashboard as of %s is\n%s\nwant analytics.dashboard of reference.json\n%s", fixtureAsOf, gotJSON, f.ref.Dashboard)
		}
	})
}

// exerciseAnalytics is the part of ExerciseAnalytics the criterion names.
type exerciseAnalytics struct {
	Exercise struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"exercise"`
	Series []struct {
		LocalDate string `json:"local_date"`
		Value     int64  `json:"value"`
		WorkSets  int    `json:"work_sets"`
		IsPR      bool   `json:"is_pr"`
	} `json:"series"`
	Trend struct {
		Shown              bool     `json:"shown"`
		Reliability        string   `json:"reliability"`
		Sessions           int      `json:"sessions"`
		SlopePerWeek       *float64 `json:"slope_per_week"`
		P25PerWeek         *float64 `json:"p25_per_week"`
		P75PerWeek         *float64 `json:"p75_per_week"`
		RelativePctPerWeek *float64 `json:"relative_pct_per_week"`
	} `json:"trend"`
	Plateau struct {
		Status         string  `json:"status"`
		SinceLocalDate *string `json:"since_local_date"`
	} `json:"plateau"`
	Gaps struct {
		Events []struct {
			From string `json:"from"`
			To   string `json:"to"`
			Days int    `json:"days"`
		} `json:"events"`
		EventCount int `json:"event_count"`
		Aggregate  *struct {
			Long   *float64 `json:"median_pct_after_long_gap"`
			Normal *float64 `json:"median_pct_after_normal_gap"`
		} `json:"aggregate"`
	} `json:"gaps"`
	Weekly []struct {
		Week string `json:"week"`
		Reps int64  `json:"reps"`
	} `json:"weekly"`
	NextTarget *struct {
		TargetTotal int64 `json:"target_total"`
	} `json:"next_target"`
}

func TestExerciseAnalytics(t *testing.T) {
	t.Run("pull_up_matches_reference", func(t *testing.T) {
		f := seededOwner(t)
		ref := f.ref.Exercises["pull-up"]
		got := decode[exerciseAnalytics](t, mustGet(t, f.owner, "api/v1/analytics/exercises/"+f.ids["pull-up"]+"?as_of="+fixtureAsOf))

		if got.Exercise.ID != f.ids["pull-up"] || got.Exercise.Name != "Pull-up" {
			t.Errorf("exercise is %+v, want the Pull-up", got.Exercise)
		}
		celebrated := map[string]bool{}
		for _, e := range ref.PREvents {
			if !e.FirstSession {
				celebrated[e.Date] = true
			}
		}
		if len(got.Series) != len(ref.Values) || len(celebrated) != 8 {
			t.Fatalf("series has %d points, want the %d sessions of reference.json (with 8 PRs after the baseline, got %d)", len(got.Series), len(ref.Values), len(celebrated))
		}
		for i, p := range got.Series {
			if p.LocalDate != ref.Dates[i] || p.Value != ref.Values[i] || p.IsPR != celebrated[p.LocalDate] {
				t.Errorf("series point %d is %+v, want %s value %d is_pr %v (M-01, M-02: the baseline is no PR)",
					i, p, ref.Dates[i], ref.Values[i], celebrated[ref.Dates[i]])
			}
			if p.WorkSets != ref.WorkSets[i] {
				t.Errorf("series point %d (%s) counts %d work sets, want %d: the Sessions table's Sets column (05)",
					i, p.LocalDate, p.WorkSets, ref.WorkSets[i])
			}
		}

		tr := got.Trend
		if !tr.Shown || tr.Reliability != ref.Trend.Reliability || tr.Sessions != len(ref.Values) {
			t.Errorf("trend is shown %v, %s over %d sessions, want shown, %s over %d", tr.Shown, tr.Reliability, tr.Sessions, ref.Trend.Reliability, len(ref.Values))
		}
		for _, c := range []struct {
			name string
			got  *float64
			want float64
		}{
			{"slope_per_week", tr.SlopePerWeek, ref.Trend.SlopePerWeek},
			{"p25_per_week", tr.P25PerWeek, ref.Trend.P25PerWeek},
			{"p75_per_week", tr.P75PerWeek, ref.Trend.P75PerWeek},
			{"relative_pct_per_week", tr.RelativePctPerWeek, ref.Trend.RelativePctPerWeek},
		} {
			// reference.json keeps three decimals for the rates and two for the percentage.
			if c.got == nil || math.Abs(*c.got-c.want) > 0.005 {
				t.Errorf("trend %s is %v, want %v (M-03)", c.name, c.got, c.want)
			}
		}

		if got.Plateau.Status != ref.PlateauNow {
			t.Errorf("plateau.status is %q, want %q (M-07)", got.Plateau.Status, ref.PlateauNow)
		}
		if len(got.Gaps.Events) != 1 || len(ref.LongGaps) != 1 || got.Gaps.Events[0].Days != 17 ||
			got.Gaps.Events[0].From != ref.LongGaps[0].From || got.Gaps.Events[0].To != ref.LongGaps[0].To {
			t.Errorf("gap events are %+v, want the one 17-day gap %+v (M-08)", got.Gaps.Events, ref.LongGaps)
		}
		if got.NextTarget == nil || got.NextTarget.TargetTotal != ref.NextTarget.Total || ref.NextTarget.Total != 40 {
			t.Errorf("next_target is %+v, want target_total %d (NS-2)", got.NextTarget, ref.NextTarget.Total)
		}
	})
}

func TestExerciseAnalyticsBarDip(t *testing.T) {
	f := seededOwner(t)
	ref := f.ref.Exercises["bar-dip"]
	got := decode[exerciseAnalytics](t, mustGet(t, f.owner, "api/v1/analytics/exercises/"+f.ids["bar-dip"]+"?as_of="+fixtureAsOf))

	t.Run("on_a_plateau_since_its_best", func(t *testing.T) {
		if got.Plateau.Status != "plateau" || ref.PlateauNow != "plateau" || got.Plateau.SinceLocalDate == nil || *got.Plateau.SinceLocalDate != ref.CurrentPR.Date {
			t.Errorf("plateau is %q since %v, want plateau since the best of %s (M-07)", got.Plateau.Status, got.Plateau.SinceLocalDate, ref.CurrentPR.Date)
		}
	})
	t.Run("gap_aggregate_pools_every_exercise", func(t *testing.T) {
		g, want := got.Gaps, f.ref.GapEffect
		if g.EventCount != want.EventCount || g.Aggregate == nil || g.Aggregate.Long == nil || g.Aggregate.Normal == nil ||
			*g.Aggregate.Long != want.Long || *g.Aggregate.Normal != want.Normal {
			t.Errorf("gaps count %d events with aggregate %+v, want %d events, %v%% after long gaps and %v%% otherwise (M-08)",
				g.EventCount, g.Aggregate, want.EventCount, want.Long, want.Normal)
		}
	})
	t.Run("weekly_reps_end_with_the_as_of_week", func(t *testing.T) {
		if len(got.Weekly) != 12 || got.Weekly[0].Week != "2026-W39" || got.Weekly[0].Reps != 0 {
			t.Fatalf("weekly is %+v, want 12 weeks from 2026-W39, the week before the first workout, with 0 reps", got.Weekly)
		}
		for _, w := range got.Weekly[1:] {
			if want := f.ref.Weeks[w.Week].Totals["bar-dip"]; w.Reps != want {
				t.Errorf("week %s has %d bar dip reps, want %d (M-05)", w.Week, w.Reps, want)
			}
		}
	})
}

func TestSuggestion(t *testing.T) {
	t.Run("fixture_matches_reference", func(t *testing.T) {
		f := seededOwner(t)
		raw := mustGet(t, f.owner, "api/v1/suggestions/next?as_of="+fixtureAsOf)
		var dashboard struct {
			NextSession json.RawMessage `json:"next_session"`
		}
		if err := json.Unmarshal(f.ref.Dashboard, &dashboard); err != nil {
			t.Fatal(err)
		}
		// analytics.next_session holds the reference's working names; the dashboard holds it as NextSession.
		want := map[string]any{"suggestion": jsonValue(t, string(dashboard.NextSession))}
		if got := f.keyed(t, raw); !reflect.DeepEqual(got, want) {
			t.Errorf("the suggestion as of %s is\n%s\nwant analytics.next_session of reference.json as NextSession\n%v", fixtureAsOf, raw, want)
		}
	})
}

func TestAnalyticsAsOf(t *testing.T) {
	o := newOwner(t)
	pullUp := o.create(t, pullUpBody)
	for name, path := range map[string]string{
		"dashboard": "api/v1/analytics/dashboard", "exercise": "api/v1/analytics/exercises/" + pullUp.ID, "suggestion": "api/v1/suggestions/next",
	} {
		t.Run("malformed_is_400/"+name, func(t *testing.T) {
			rec := o.s.As(o.cookie, o.csrf, webtest.Request(http.MethodGet, path+"?as_of=2026-12-13", ""))
			if rec.Code != http.StatusBadRequest || webtest.ErrorCode(rec) != "bad_request" || len(webtest.FieldErrors(t, rec)) != 0 {
				t.Errorf("as_of=2026-12-13 (a date, not an instant) answered %d %s %v, want 400 bad_request without fields (R3-22)",
					rec.Code, webtest.ErrorCode(rec), webtest.FieldErrors(t, rec))
			}
		})
	}
	t.Run("an_unknown_exercise_is_404", func(t *testing.T) {
		code, errCode, _ := o.send(http.MethodGet, "api/v1/analytics/exercises/019a0f3f-0000-7000-8000-00000000ffff", "")
		if code != http.StatusNotFound || errCode != "not_found" {
			t.Errorf("analytics of an exercise that does not exist answered %d %s, want 404 not_found", code, errCode)
		}
	})
}
