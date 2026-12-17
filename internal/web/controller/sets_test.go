package controller_test

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/spushjo/wtrain/internal/web/webtest"
)

const setPath = "api/v1/sets/019a0f42-0000-7000-8000-000000000001"

type set struct {
	ID                string  `json:"id"`
	WorkoutExerciseID string  `json:"workout_exercise_id"`
	Position          int     `json:"position"`
	Kind              string  `json:"kind"`
	Reps              *int    `json:"reps"`
	DurationMs        *int64  `json:"duration_ms"`
	LoadG             *int64  `json:"load_g"`
	Side              string  `json:"side"`
	Rir               *int    `json:"rir"`
	CompletedAt       *string `json:"completed_at"`
	CreatedAt         string  `json:"created_at"`
	UpdatedAt         string  `json:"updated_at"`
}

// setBody is the Log screen's first set: 8 reps logged at the test clock's now.
const setBody = `{"workout_exercise_id":"019a0f41-0000-7000-8000-000000000001","position":0,"kind":"work","reps":8,` +
	`"duration_ms":null,"load_g":null,"side":"none","rir":null,"completed_at":"2026-12-13T08:20:00.000Z"}`

func TestPutSet(t *testing.T) {
	t.Run("logs_a_set_201_and_corrects_it_200", func(t *testing.T) {
		o := newOwner(t)
		o.start(t)
		code, errCode, raw := o.send(http.MethodPut, setPath, setBody)
		got := decode[set](t, raw)
		want := set{
			ID: "019a0f42-0000-7000-8000-000000000001", WorkoutExerciseID: "019a0f41-0000-7000-8000-000000000001", Kind: "work",
			Reps: new(8), Side: "none", CompletedAt: new("2026-12-13T08:20:00.000Z"),
			CreatedAt: "2026-12-13T08:20:00.000Z", UpdatedAt: "2026-12-13T08:20:00.000Z",
		}
		if code != http.StatusCreated || !reflect.DeepEqual(got, want) {
			t.Fatalf("logging set 1 answered %d %s %+v, want 201 %+v", code, errCode, got, want)
		}
		if code, errCode, _ := o.send(http.MethodPut, setPath, setBody); code != http.StatusOK {
			t.Errorf("a replayed PUT answered %d %s, want 200 (I-11)", code, errCode)
		}
		code, errCode, raw = o.send(http.MethodPut, setPath, strings.Replace(setBody, `"reps":8`, `"reps":6`, 1))
		if got := decode[set](t, raw); code != http.StatusOK || got.Reps == nil || *got.Reps != 6 {
			t.Fatalf("correcting the set to 6 answered %d %s %+v, want 200 with 6 reps", code, errCode, got)
		}
		w := decode[workout](t, mustGet(t, o, workoutPath))
		if len(w.Exercises) != 1 || len(w.Exercises[0].Sets) != 1 || w.Exercises[0].SessionValue == nil || *w.Exercises[0].SessionValue != 6 {
			t.Errorf("the workout answers %+v, want its one set with a session value of 6", w.Exercises)
		}
	})

	t.Run("a_set_that_breaks_its_exercise_is_400", func(t *testing.T) {
		o := newOwner(t)
		o.start(t)
		pistol := o.addExercise(t, 1, `{"name":"Pistol squat","laterality":"unilateral","measure":"reps","load_mode":"bodyweight"}`)
		plank := o.addExercise(t, 2, `{"name":"Plank","laterality":"bilateral","measure":"time","load_mode":"bodyweight"}`)
		squat := o.addExercise(t, 3, `{"name":"Squat","laterality":"bilateral","measure":"reps","load_mode":"external"}`)
		for _, tc := range []struct {
			name, body string
			want       []string
		}{
			{"side_none_on_a_unilateral_exercise", setIn(pistol, setBody), []string{"side side_mismatch"}},
			{"no_reps_on_a_reps_exercise", strings.Replace(setBody, `"reps":8`, `"reps":null`, 1), []string{"reps required"}},
			{"reps_on_a_timed_exercise", setIn(plank, setBody), []string{"duration_ms required", "reps must_be_null"}},
			{"no_load_on_an_external_exercise", setIn(squat, setBody), []string{"load_g required"}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				rec := o.s.As(o.cookie, o.csrf, webtest.Request(http.MethodPut, setPath, tc.body))
				if got := webtest.FieldErrors(t, rec); rec.Code != http.StatusBadRequest || !reflect.DeepEqual(got, tc.want) {
					t.Errorf("PUT answered %d with fields %v, want 400 naming %v (I-05 to I-08)", rec.Code, got, tc.want)
				}
			})
		}
	})

	t.Run("stores_a_timed_set_and_a_loaded_set", func(t *testing.T) {
		o := newOwner(t)
		o.start(t)
		plank := o.addExercise(t, 1, `{"name":"Plank","laterality":"bilateral","measure":"time","load_mode":"bodyweight"}`)
		squat := o.addExercise(t, 2, `{"name":"Squat","laterality":"bilateral","measure":"reps","load_mode":"external"}`)
		timed := strings.Replace(setIn(plank, setBody), `"reps":8,"duration_ms":null`, `"reps":null,"duration_ms":45000`, 1)
		code, errCode, raw := o.send(http.MethodPut, setPath, timed)
		if got := decode[set](t, raw); code != http.StatusCreated || got.Reps != nil || got.DurationMs == nil || *got.DurationMs != 45000 {
			t.Errorf("a 45 s plank set answered %d %s %+v, want 201 with duration_ms 45000 and no reps (I-07)", code, errCode, got)
		}
		loaded := strings.Replace(setIn(squat, setBody), `"load_g":null`, `"load_g":62500`, 1)
		code, errCode, raw = o.send(http.MethodPut, "api/v1/sets/019a0f42-0000-7000-8000-000000000002", loaded)
		if got := decode[set](t, raw); code != http.StatusCreated || got.LoadG == nil || *got.LoadG != 62500 {
			t.Errorf("a 62.5 kg squat set answered %d %s %+v, want 201 with load_g 62500 (I-08)", code, errCode, got)
		}
	})

	t.Run("a_malformed_id_or_body_is_a_validation_failure", func(t *testing.T) {
		o := newOwner(t)
		o.start(t)
		for _, tc := range []struct {
			name, path, body string
			want             []string
		}{
			{"id_not_a_uuid", "api/v1/sets/7", setBody, []string{"id invalid_format"}},
			{
				"every_field_out_of_its_range", setPath,
				`{"workout_exercise_id":"","position":-1,"kind":"dropset","reps":1001,"duration_ms":86400001,"load_g":-1,` +
					`"side":"both","rir":11,"completed_at":"now"}`,
				[]string{
					"completed_at invalid_format", "duration_ms out_of_range", "kind invalid_format", "load_g out_of_range", "position out_of_range",
					"reps out_of_range", "rir out_of_range", "side invalid_format", "workout_exercise_id required",
				},
			},
			{"no_kind_or_side", setPath, strings.NewReplacer(`"kind":"work"`, `"kind":""`, `"side":"none"`, `"side":""`).Replace(setBody), []string{"kind required", "side required"}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				rec := o.s.As(o.cookie, o.csrf, webtest.Request(http.MethodPut, tc.path, tc.body))
				if got := webtest.FieldErrors(t, rec); rec.Code != http.StatusBadRequest || !reflect.DeepEqual(got, tc.want) {
					t.Errorf("PUT %s answered %d with fields %v, want 400 %v in field name order", tc.path, rec.Code, got, tc.want)
				}
			})
		}
	})

	t.Run("an_unknown_workout_exercise_is_404", func(t *testing.T) {
		o := newOwner(t)
		if code, errCode, _ := o.send(http.MethodPut, setPath, setBody); code != http.StatusNotFound || errCode != "not_found" {
			t.Errorf("a set of a workout exercise that was never put answered %d %s, want 404 not_found", code, errCode)
		}
	})
}

func TestDeleteSet(t *testing.T) {
	t.Run("a_logged_set_is_204_then_404", func(t *testing.T) {
		o := newOwner(t)
		o.start(t)
		o.send(http.MethodPut, setPath, setBody)
		if code, errCode, _ := o.send(http.MethodDelete, setPath, ""); code != http.StatusNoContent {
			t.Fatalf("DELETE of a logged set answered %d %s, want 204", code, errCode)
		}
		if code, errCode, _ := o.send(http.MethodDelete, setPath, ""); code != http.StatusNotFound || errCode != "not_found" {
			t.Errorf("a second DELETE answered %d %s, want 404 not_found", code, errCode)
		}
	})
}

func TestSetHistory(t *testing.T) {
	t.Run("deleting_a_workout_exercise_deletes_its_sets", func(t *testing.T) {
		o := newOwner(t)
		o.start(t)
		o.send(http.MethodPut, setPath, setBody)
		if code, errCode, _ := o.send(http.MethodDelete, entryPath, ""); code != http.StatusNoContent {
			t.Fatalf("DELETE workout exercise answered %d %s, want 204", code, errCode)
		}
		if code, errCode, _ := o.send(http.MethodDelete, setPath, ""); code != http.StatusNotFound {
			t.Errorf("its set still answers DELETE with %d %s, want 404: the set goes with its workout exercise", code, errCode)
		}
	})

	t.Run("an_exercise_with_sets_counts_a_session_and_keeps_its_laterality", func(t *testing.T) {
		o := newOwner(t)
		pullUp := o.start(t)
		o.send(http.MethodPut, setPath, setBody)
		got := decode[exercise](t, mustGet(t, o, "api/v1/exercises/"+pullUp.ID))
		if got.SessionCount != 1 || got.LastTrainedLocalDate == nil || *got.LastTrainedLocalDate != "2026-12-13" {
			t.Errorf("the Pull-up answers %d sessions, last %v, want 1 on 2026-12-13", got.SessionCount, got.LastTrainedLocalDate)
		}
		for _, body := range []string{`{"laterality":"unilateral"}`, `{"measure":"time"}`} {
			if code, errCode, _ := o.send(http.MethodPatch, "api/v1/exercises/"+pullUp.ID, body); code != http.StatusConflict || errCode != "conflict" {
				t.Errorf("PATCH %s of an exercise with sets answered %d %s, want 409 conflict", body, code, errCode)
			}
		}
	})
}

func mustGet(t *testing.T, o owner, path string) []byte {
	t.Helper()
	code, errCode, raw := o.send(http.MethodGet, path, "")
	if code != http.StatusOK {
		t.Fatalf("GET %s answered %d %s, want 200", path, code, errCode)
	}
	return raw
}

// addExercise creates an exercise and adds it to the started workout at position; it returns the
// workout exercise's id.
func (o owner) addExercise(t *testing.T, position int, exercise string) string {
	t.Helper()
	ex := o.create(t, exercise)
	entry := fmt.Sprintf("019a0f41-0000-7000-8000-00000000000%d", position+1)
	body := fmt.Sprintf(`{"workout_id":"019a0f40-0000-7000-8000-000000000001","exercise_id":%q,"position":%d}`, ex.ID, position)
	if code, errCode, _ := o.send(http.MethodPut, "api/v1/workout-exercises/"+entry, body); code != http.StatusCreated {
		t.Fatalf("adding %s answered %d %s", exercise, code, errCode)
	}
	return entry
}

// setIn moves a set body to another workout exercise.
func setIn(entry, body string) string {
	return strings.Replace(body, "019a0f41-0000-7000-8000-000000000001", entry, 1)
}
