package controller_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

// prefillAfterOneSet is the Pull-up's prefill two days after its one set of 8: NS-2 aims for 8 + 1 = 9,
// split as 2 · 2 · 2 · 2 · 1 over the 5 default sets.
const prefillAfterOneSet = `{
	"source": "target",
	"last": {
		"workout_id": "019a0f40-0000-7000-8000-000000000001",
		"started_at": "2026-12-13T06:20:00.000Z",
		"sets": [{
			"id": "019a0f42-0000-7000-8000-000000000001", "workout_exercise_id": "019a0f41-0000-7000-8000-000000000001",
			"position": 0, "kind": "work", "reps": 8, "duration_ms": null, "load_g": null, "side": "none", "rir": null,
			"completed_at": "2026-12-13T08:20:00.000Z", "created_at": "2026-12-13T08:20:00.000Z", "updated_at": "2026-12-13T08:20:00.000Z"
		}]
	},
	"sets": [
		{"position": 0, "reps": 2, "duration_ms": null, "load_g": null, "side": "none"},
		{"position": 1, "reps": 2, "duration_ms": null, "load_g": null, "side": "none"},
		{"position": 2, "reps": 2, "duration_ms": null, "load_g": null, "side": "none"},
		{"position": 3, "reps": 2, "duration_ms": null, "load_g": null, "side": "none"},
		{"position": 4, "reps": 1, "duration_ms": null, "load_g": null, "side": "none"}
	],
	"rest_target_s": 120,
	"target": {
		"exercise_id": "PULL_UP", "name": "Pull-up", "days_since_last": 2, "last_value": 8, "target_total": 9,
		"per_set": [2, 2, 2, 2, 1], "reason_key": "ns.reason.last_plus_one", "not_trained_yet": []
	}
}`

type prefillHead struct {
	Source string `json:"source"`
	Target *struct {
		DaysSinceLast int `json:"days_since_last"`
	} `json:"target"`
}

func jsonValue(t *testing.T, raw string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		t.Fatalf("decode %s: %v", raw, err)
	}
	return v
}

func TestPrefill(t *testing.T) {
	t.Run("answers_the_target_after_a_logged_session", func(t *testing.T) {
		o := newOwner(t)
		pullUp := o.start(t)
		o.send(http.MethodPut, setPath, setBody)
		raw := mustGet(t, o, "api/v1/exercises/"+pullUp.ID+"/prefill?as_of=2026-12-15T09:00:00.000Z")
		want := strings.Replace(prefillAfterOneSet, "PULL_UP", pullUp.ID, 1)
		if got := jsonValue(t, string(raw)); !reflect.DeepEqual(got, jsonValue(t, want)) {
			t.Errorf("prefill answered\n%s\nwant\n%s", raw, want)
		}
	})

	t.Run("without_as_of_plans_as_of_now", func(t *testing.T) {
		o := newOwner(t)
		pullUp := o.start(t)
		o.send(http.MethodPut, setPath, setBody)
		path := "api/v1/exercises/" + pullUp.ID + "/prefill"
		if p := decode[prefillHead](t, mustGet(t, o, path)); p.Source != "defaults" {
			t.Errorf("during the workout prefill answered source %q, want defaults: the workout in progress is not history", p.Source)
		}
		o.s.Clock.Advance(48 * time.Hour)
		if p := decode[prefillHead](t, mustGet(t, o, path)); p.Source != "target" || p.Target == nil || p.Target.DaysSinceLast != 2 {
			t.Errorf("two days later prefill answered %+v, want the target 2 days after the workout, as of the server's clock", p)
		}
	})

	t.Run("a_malformed_as_of_is_400", func(t *testing.T) {
		o := newOwner(t)
		pullUp := o.create(t, pullUpBody)
		code, errCode, _ := o.send(http.MethodGet, "api/v1/exercises/"+pullUp.ID+"/prefill?as_of=yesterday", "")
		if code != http.StatusBadRequest || errCode != "bad_request" {
			t.Errorf("as_of=yesterday answered %d %s, want 400 bad_request", code, errCode)
		}
	})

	t.Run("an_unknown_exercise_is_404", func(t *testing.T) {
		o := newOwner(t)
		code, errCode, _ := o.send(http.MethodGet, "api/v1/exercises/019a0f3f-0000-7000-8000-00000000ffff/prefill", "")
		if code != http.StatusNotFound || errCode != "not_found" {
			t.Errorf("prefill of an exercise that does not exist answered %d %s, want 404 not_found", code, errCode)
		}
	})
}
