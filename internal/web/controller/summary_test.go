package controller_test

import (
	"fmt"
	"net/http"
	"reflect"
	"testing"
)

func TestWorkoutSummary(t *testing.T) {
	t.Run("pull_up_40_after_39", func(t *testing.T) {
		f := seededOwner(t)
		if code, errCode, _ := f.send(http.MethodPut, workoutPath, `{"started_at":"2026-12-13T06:20:00.000Z","time_zone":"Europe/Istanbul"}`); code != http.StatusCreated {
			t.Fatalf("PUT workout answered %d %s", code, errCode)
		}
		if code, errCode, _ := f.send(http.MethodPut, entryPath, entryBody(f.ids["pull-up"])); code != http.StatusCreated {
			t.Fatalf("PUT workout exercise answered %d %s", code, errCode)
		}
		for i := range 5 {
			body := fmt.Sprintf(`{"workout_exercise_id":"019a0f41-0000-7000-8000-000000000001","position":%d,"kind":"work","reps":8,`+
				`"duration_ms":null,"load_g":null,"side":"none","rir":null,"completed_at":"2026-12-13T06:3%d:00.000Z"}`, i, i)
			if code, errCode, _ := f.send(http.MethodPut, fmt.Sprintf("api/v1/sets/019a0f42-0000-7000-8000-00000000000%d", i+1), body); code != http.StatusCreated {
				t.Fatalf("PUT set %d answered %d %s", i+1, code, errCode)
			}
		}
		if code, errCode, _ := f.send(http.MethodPatch, workoutPath, `{"ended_at":"2026-12-13T06:50:00.000Z"}`); code != http.StatusOK {
			t.Fatalf("Finish answered %d %s", code, errCode)
		}
		got := f.keyed(t, mustGet(t, f.owner, workoutPath+"/summary"))
		// 40 and +1 are the criterion's; 39 is reference.json's last Pull-up value and current PR.
		want := jsonValue(t, `{"workout_id":"019a0f40-0000-7000-8000-000000000001","items":[{"exercise_id":"pull-up","name":"Pull-up",`+
			`"value":40,"previous_value":39,"delta":1,"previous_best":39,"is_pr":true}]}`)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("the summary of 8, 8, 8, 8, 8 after the fixture is %v, want %v", got, want)
		}
	})

	t.Run("first_session_is_null_where_nothing_came_before", func(t *testing.T) {
		o := newOwner(t)
		o.start(t)
		set := `{"workout_exercise_id":"019a0f41-0000-7000-8000-000000000001","position":0,"kind":"work","reps":7,` +
			`"duration_ms":null,"load_g":null,"side":"none","rir":null,"completed_at":null}`
		if code, errCode, _ := o.send(http.MethodPut, "api/v1/sets/019a0f42-0000-7000-8000-000000000001", set); code != http.StatusCreated {
			t.Fatalf("PUT set answered %d %s", code, errCode)
		}
		got := jsonValue(t, string(mustGet(t, o, workoutPath+"/summary")))
		items, _ := got.(map[string]any)["items"].([]any)
		if len(items) != 1 {
			t.Fatalf("the summary is %v, want one item", got)
		}
		item := items[0].(map[string]any)
		for _, field := range []string{"previous_value", "delta", "previous_best"} {
			if v, ok := item[field]; !ok || v != nil {
				t.Errorf("a first session's %s is %v (present %v), want null: 04 never omits a field", field, v, ok)
			}
		}
		if item["value"] != float64(7) || item["is_pr"] != false {
			t.Errorf("a first session of 7 reps reads value %v, is_pr %v; want 7 and false, the baseline is never celebrated", item["value"], item["is_pr"])
		}
	})

	t.Run("an_unknown_workout_is_404", func(t *testing.T) {
		o := newOwner(t)
		code, errCode, _ := o.send(http.MethodGet, workoutPath+"/summary", "")
		if code != http.StatusNotFound || errCode != "not_found" {
			t.Errorf("the summary of a workout that does not exist answered %d %s, want 404 not_found", code, errCode)
		}
	})
}
