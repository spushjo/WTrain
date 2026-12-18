package controller_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/spushjo/wtrain/internal/service/exercisesvc"
	"github.com/spushjo/wtrain/internal/web/webtest"
)

type workoutExercise struct {
	ID           string `json:"id"`
	WorkoutID    string `json:"workout_id"`
	ExerciseID   string `json:"exercise_id"`
	ExerciseName string `json:"exercise_name"`
	Position     int    `json:"position"`
	RestTargetS  *int   `json:"rest_target_s"`
	Notes        string `json:"notes"`
	Sets         []set  `json:"sets"`
	SessionValue *int64 `json:"session_value"`
}

type workout struct {
	ID          string            `json:"id"`
	StartedAt   string            `json:"started_at"`
	TimeZone    string            `json:"time_zone"`
	LocalDate   string            `json:"local_date"`
	EndedAt     *string           `json:"ended_at"`
	BodyweightG *int64            `json:"bodyweight_g"`
	Notes       string            `json:"notes"`
	Exercises   []workoutExercise `json:"exercises"`
	CreatedAt   string            `json:"created_at"`
	UpdatedAt   string            `json:"updated_at"`
}

const (
	workoutPath = "api/v1/workouts/019a0f40-0000-7000-8000-000000000001"
	entryPath   = "api/v1/workout-exercises/019a0f41-0000-7000-8000-000000000001"
	// Two hours before the test clock (2026-12-13T08:20Z): 10:20 in Istanbul.
	startBody = `{"started_at":"2026-12-13T06:20:00.000Z","time_zone":"Europe/Istanbul"}`
)

func entryBody(exerciseID string) string {
	return `{"workout_id":"019a0f40-0000-7000-8000-000000000001","exercise_id":"` + exerciseID + `","position":0}`
}

func decode[T any](t *testing.T, raw []byte) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("decode %s: %v", raw, err)
	}
	return v
}

// start puts the workout and its Pull-up as the Start button does, and returns the exercise.
func (o owner) start(t *testing.T) exercise {
	t.Helper()
	pullUp := o.create(t, pullUpBody)
	if code, errCode, _ := o.send(http.MethodPut, workoutPath, startBody); code != http.StatusCreated {
		t.Fatalf("PUT workout answered %d %s, want 201", code, errCode)
	}
	if code, errCode, _ := o.send(http.MethodPut, entryPath, entryBody(pullUp.ID)); code != http.StatusCreated {
		t.Fatalf("PUT workout exercise answered %d %s, want 201", code, errCode)
	}
	return pullUp
}

func TestStartWorkout(t *testing.T) {
	t.Run("both_puts_create_then_a_repeat_changes_nothing", func(t *testing.T) {
		o := newOwner(t)
		pullUp := o.create(t, pullUpBody)
		code, errCode, raw := o.send(http.MethodPut, workoutPath, startBody)
		if code != http.StatusCreated {
			t.Fatalf("the first PUT workout answered %d %s, want 201", code, errCode)
		}
		created := decode[workout](t, raw)
		want := workout{
			ID: "019a0f40-0000-7000-8000-000000000001", StartedAt: "2026-12-13T06:20:00.000Z", TimeZone: "Europe/Istanbul",
			LocalDate: "2026-12-13", Exercises: []workoutExercise{},
			CreatedAt: "2026-12-13T08:20:00.000Z", UpdatedAt: "2026-12-13T08:20:00.000Z",
		}
		if !reflect.DeepEqual(created, want) {
			t.Errorf("PUT workout answered %+v, want %+v", created, want)
		}
		code, errCode, raw = o.send(http.MethodPut, entryPath, entryBody(pullUp.ID))
		if code != http.StatusCreated {
			t.Fatalf("the first PUT workout exercise answered %d %s, want 201", code, errCode)
		}
		entry := decode[workoutExercise](t, raw)
		wantEntry := workoutExercise{
			ID: "019a0f41-0000-7000-8000-000000000001", WorkoutID: want.ID, ExerciseID: pullUp.ID,
			ExerciseName: "Pull-up", Sets: []set{},
		}
		if !reflect.DeepEqual(entry, wantEntry) {
			t.Errorf("PUT workout exercise answered %+v, want %+v with no sets yet", entry, wantEntry)
		}

		o.s.Clock.Advance(time.Minute)
		for _, put := range []struct{ path, body string }{{workoutPath, startBody}, {entryPath, entryBody(pullUp.ID)}} {
			if code, errCode, _ := o.send(http.MethodPut, put.path, put.body); code != http.StatusOK {
				t.Errorf("repeating PUT %s answered %d %s, want 200 (I-11)", put.path, code, errCode)
			}
		}
		_, _, raw = o.send(http.MethodGet, workoutPath, "")
		if got := decode[workout](t, raw); got.UpdatedAt != want.UpdatedAt || len(got.Exercises) != 1 {
			t.Errorf("after the repeats the workout is updated %s with %d exercises, want %s with 1: a repeat changes nothing",
				got.UpdatedAt, len(got.Exercises), want.UpdatedAt)
		}
	})

	t.Run("a_malformed_id_or_body_is_a_validation_failure", func(t *testing.T) {
		o := newOwner(t)
		pullUp := o.create(t, pullUpBody)
		for _, tc := range []struct {
			name, path, body string
			want             []string
		}{
			{"workout_id_not_a_uuid", "api/v1/workouts/42", startBody, []string{"id invalid_format"}},
			{"workout_id_upper_case", "api/v1/workouts/019A0F40-0000-7000-8000-000000000001", startBody, []string{"id invalid_format"}},
			{"no_start", workoutPath, `{"started_at":"","time_zone":"UTC"}`, []string{"started_at required"}},
			{"start_not_an_instant", workoutPath, `{"started_at":"yesterday","time_zone":"UTC"}`, []string{"started_at invalid_format"}},
			{"unknown_zone", workoutPath, `{"started_at":"2026-12-13T06:20:00.000Z","time_zone":"Mars/Olympus"}`, []string{"time_zone invalid_format"}},
			{
				"ended_before_it_started_and_more", workoutPath,
				`{"started_at":"2026-12-13T06:20:00.000Z","time_zone":"UTC","ended_at":"2026-12-13T06:19:59.999Z","bodyweight_g":19999,"notes":"` + strings.Repeat("n", 2001) + `"}`,
				[]string{"bodyweight_g out_of_range", "ended_at too_early", "notes too_long"},
			},
			{"entry_id_not_a_uuid", "api/v1/workout-exercises/x", entryBody(pullUp.ID), []string{"id invalid_format"}},
			{
				"entry_fields", entryPath,
				`{"workout_id":"w","exercise_id":"","position":-1,"rest_target_s":901,"notes":"` + strings.Repeat("n", 1001) + `"}`,
				[]string{"exercise_id required", "notes too_long", "position out_of_range", "rest_target_s out_of_range", "workout_id invalid_format"},
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				rec := o.s.As(o.cookie, o.csrf, webtest.Request(http.MethodPut, tc.path, tc.body))
				if rec.Code != http.StatusBadRequest || webtest.ErrorCode(rec) != "validation_failed" {
					t.Fatalf("PUT %s answered %d %s, want 400 validation_failed", tc.path, rec.Code, webtest.ErrorCode(rec))
				}
				if got := webtest.FieldErrors(t, rec); !reflect.DeepEqual(got, tc.want) {
					t.Errorf("field errors %v, want %v in field name order", got, tc.want)
				}
			})
		}
	})

	t.Run("an_exercise_of_another_user_is_not_found", func(t *testing.T) {
		o := newOwner(t)
		o.create(t, pullUpBody)
		coach := "019a0f3c-8f2e-7b1a-9c3d-5e6f7a8b9c0e"
		err := o.s.DB.Exec(`INSERT INTO user (id, username, password_hash, time_zone, unit_system, locale, theme, created_at_ms, updated_at_ms)
			VALUES (?, 'coach', '$argon2id$unused', 'UTC', 'metric', 'en-US', 'system', 1, 1)`, coach).Error
		if err != nil {
			t.Fatalf("create another user: %v", err)
		}
		theirs, err := exercisesvc.New(o.s.DB, o.s.Clock.Now).Create(context.Background(), coach,
			exercisesvc.Create{Name: "Pull-up", Laterality: "bilateral", Measure: "reps", LoadMode: "bodyweight"})
		if err != nil {
			t.Fatalf("create another user's exercise: %v", err)
		}
		o.send(http.MethodPut, workoutPath, startBody)
		if code, errCode, _ := o.send(http.MethodPut, entryPath, entryBody(theirs.ID)); code != http.StatusNotFound || errCode != "not_found" {
			t.Errorf("PUT a workout exercise of another user's exercise answered %d %s, want 404 not_found (I-02)", code, errCode)
		}
	})
}

func TestActiveWorkout(t *testing.T) {
	t.Run("an_unfinished_workout_from_2_hours_ago", func(t *testing.T) {
		o := newOwner(t)
		o.start(t)
		code, errCode, raw := o.send(http.MethodGet, "api/v1/workouts/active", "")
		active := decode[struct{ Workout *workout }](t, raw)
		if code != http.StatusOK || active.Workout == nil || active.Workout.ID != "019a0f40-0000-7000-8000-000000000001" ||
			len(active.Workout.Exercises) != 1 || active.Workout.Exercises[0].ExerciseName != "Pull-up" {
			t.Errorf("GET active answered %d %s %s, want 200 with the workout started 2 hours ago and its Pull-up", code, errCode, raw)
		}
	})

	t.Run("none_is_null", func(t *testing.T) {
		o := newOwner(t)
		code, _, raw := o.send(http.MethodGet, "api/v1/workouts/active", "")
		if code != http.StatusOK || string(raw) != `{"workout":null}` {
			t.Errorf("GET active with no workout answered %d %s, want 200 {\"workout\":null}", code, raw)
		}
	})
}

func TestGetWorkout(t *testing.T) {
	t.Run("dated_in_its_own_zone_with_exercises_in_position_order", func(t *testing.T) {
		o := newOwner(t)
		pullUp := o.create(t, pullUpBody)
		dip := o.create(t, exerciseBody("Bar dip"))
		// 22:30Z on the 12th is 01:30 on the 13th in Istanbul.
		o.send(http.MethodPut, workoutPath, `{"started_at":"2026-12-12T22:30:00.000Z","time_zone":"Europe/Istanbul"}`)
		o.send(http.MethodPut, "api/v1/workout-exercises/019a0f41-0000-7000-8000-000000000002",
			`{"workout_id":"019a0f40-0000-7000-8000-000000000001","exercise_id":"`+dip.ID+`","position":1}`)
		o.send(http.MethodPut, entryPath, entryBody(pullUp.ID))
		code, errCode, raw := o.send(http.MethodGet, workoutPath, "")
		w := decode[workout](t, raw)
		var names []string
		for _, e := range w.Exercises {
			names = append(names, e.ExerciseName)
		}
		if code != http.StatusOK || w.LocalDate != "2026-12-13" || !reflect.DeepEqual(names, []string{"Pull-up", "Bar dip"}) {
			t.Errorf("GET workout answered %d %s dated %s with %v, want 200 dated 2026-12-13 with [Pull-up Bar dip]", code, errCode, w.LocalDate, names)
		}
	})

	t.Run("unknown_is_404", func(t *testing.T) {
		o := newOwner(t)
		if code, errCode, _ := o.send(http.MethodGet, workoutPath, ""); code != http.StatusNotFound || errCode != "not_found" {
			t.Errorf("GET an unknown workout answered %d %s, want 404 not_found", code, errCode)
		}
	})
}

func TestDeleteWorkoutExercise(t *testing.T) {
	t.Run("added_by_mistake_is_204", func(t *testing.T) {
		o := newOwner(t)
		o.start(t)
		if code, errCode, _ := o.send(http.MethodDelete, entryPath, ""); code != http.StatusNoContent {
			t.Fatalf("DELETE workout exercise answered %d %s, want 204", code, errCode)
		}
		_, _, raw := o.send(http.MethodGet, workoutPath, "")
		if w := decode[workout](t, raw); len(w.Exercises) != 0 {
			t.Errorf("the workout still has %d exercises after the delete, want none", len(w.Exercises))
		}
		if code, errCode, _ := o.send(http.MethodDelete, entryPath, ""); code != http.StatusNotFound {
			t.Errorf("a second DELETE answered %d %s, want 404 not_found (the outbox counts it as done)", code, errCode)
		}
	})
}

func TestPatchWorkout(t *testing.T) {
	t.Run("finish_is_200_with_ended_at", func(t *testing.T) {
		o := newOwner(t)
		o.start(t)
		code, errCode, raw := o.send(http.MethodPatch, workoutPath, `{"ended_at":"2026-12-13T07:05:00.000Z"}`)
		w := decode[workout](t, raw)
		if code != http.StatusOK || w.EndedAt == nil || *w.EndedAt != "2026-12-13T07:05:00.000Z" || len(w.Exercises) != 1 {
			t.Errorf("PATCH ended_at answered %d %s %s, want 200 with the workout ended at 07:05 and its Pull-up", code, errCode, raw)
		}
	})

	t.Run("end_before_start_is_400", func(t *testing.T) {
		o := newOwner(t)
		o.start(t)
		rec := o.s.As(o.cookie, o.csrf, webtest.Request(http.MethodPatch, workoutPath, `{"ended_at":"2026-12-13T06:19:59.999Z"}`))
		if rec.Code != http.StatusBadRequest || webtest.ErrorCode(rec) != "validation_failed" {
			t.Fatalf("PATCH an end before the start answered %d %s, want 400 validation_failed (I-03)", rec.Code, webtest.ErrorCode(rec))
		}
		var envelope struct {
			Error struct {
				Fields []struct {
					Field, Code string
					Params      map[string]string
				}
			}
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil || len(envelope.Error.Fields) != 1 ||
			envelope.Error.Fields[0].Code != "too_early" || envelope.Error.Fields[0].Params["min"] != "2026-12-13T06:20:00.000Z" {
			t.Errorf("answered %s, want one ended_at too_early field error with min = the stored start", rec.Body.Bytes())
		}
	})

	t.Run("notes_and_bodyweight_are_stored", func(t *testing.T) {
		o := newOwner(t)
		o.start(t)
		if code, errCode, _ := o.send(http.MethodPatch, workoutPath, `{"notes":"Felt strong","bodyweight_g":78500}`); code != http.StatusOK {
			t.Fatalf("PATCH notes and bodyweight answered %d %s, want 200", code, errCode)
		}
		_, _, raw := o.send(http.MethodGet, workoutPath, "")
		w := decode[workout](t, raw)
		if w.Notes != "Felt strong" || w.BodyweightG == nil || *w.BodyweightG != 78500 || w.StartedAt != "2026-12-13T06:20:00.000Z" {
			t.Errorf("GET after the PATCH answered %s, want notes Felt strong, bodyweight_g 78500 and the start kept", raw)
		}
	})

	t.Run("a_malformed_body_is_a_validation_failure", func(t *testing.T) {
		o := newOwner(t)
		o.start(t)
		for _, tc := range []struct {
			name, body string
			want       []string
		}{
			{
				"every_field", `{"started_at":"today","ended_at":"later","bodyweight_g":400001,"notes":"` + strings.Repeat("n", 2001) + `"}`,
				[]string{"bodyweight_g out_of_range", "ended_at invalid_format", "notes too_long", "started_at invalid_format"},
			},
			{"time_zone_is_fixed_at_creation", `{"time_zone":"UTC"}`, []string{"time_zone unknown_field"}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				rec := o.s.As(o.cookie, o.csrf, webtest.Request(http.MethodPatch, workoutPath, tc.body))
				if rec.Code != http.StatusBadRequest || webtest.ErrorCode(rec) != "validation_failed" {
					t.Fatalf("PATCH %s answered %d %s, want 400 validation_failed", tc.name, rec.Code, webtest.ErrorCode(rec))
				}
				if got := webtest.FieldErrors(t, rec); !reflect.DeepEqual(got, tc.want) {
					t.Errorf("field errors %v, want %v in field name order", got, tc.want)
				}
			})
		}
	})

	t.Run("unknown_is_404", func(t *testing.T) {
		o := newOwner(t)
		if code, errCode, _ := o.send(http.MethodPatch, workoutPath, `{"notes":"Felt strong"}`); code != http.StatusNotFound || errCode != "not_found" {
			t.Errorf("PATCH an unknown workout answered %d %s, want 404 not_found", code, errCode)
		}
	})
}

func TestDeleteWorkout(t *testing.T) {
	t.Run("deleted_with_its_sets_then_404", func(t *testing.T) {
		o := newOwner(t)
		o.start(t)
		if code, errCode, _ := o.send(http.MethodPut, "api/v1/sets/019a0f42-0000-7000-8000-000000000001",
			`{"workout_exercise_id":"019a0f41-0000-7000-8000-000000000001","position":0,"kind":"work","reps":8,"duration_ms":null,"load_g":null,"side":"none","rir":null,"completed_at":null}`); code != http.StatusCreated {
			t.Fatalf("PUT set answered %d %s, want 201", code, errCode)
		}
		if code, errCode, _ := o.send(http.MethodDelete, workoutPath, ""); code != http.StatusNoContent {
			t.Fatalf("DELETE workout answered %d %s, want 204", code, errCode)
		}
		if code, errCode, _ := o.send(http.MethodGet, workoutPath, ""); code != http.StatusNotFound || errCode != "not_found" {
			t.Errorf("GET the deleted workout answered %d %s, want 404 not_found", code, errCode)
		}
		if code, errCode, _ := o.send(http.MethodDelete, "api/v1/sets/019a0f42-0000-7000-8000-000000000001", ""); code != http.StatusNotFound {
			t.Errorf("DELETE its set answered %d %s, want 404: the set went with its workout", code, errCode)
		}
		if code, errCode, _ := o.send(http.MethodDelete, workoutPath, ""); code != http.StatusNotFound {
			t.Errorf("a second DELETE answered %d %s, want 404 not_found", code, errCode)
		}
	})
}

// workoutPage is the answer of GET /api/v1/workouts.
type workoutPage struct {
	Items []struct {
		ID        string  `json:"id"`
		StartedAt string  `json:"started_at"`
		TimeZone  string  `json:"time_zone"`
		LocalDate string  `json:"local_date"`
		EndedAt   *string `json:"ended_at"`
		Exercises []struct {
			ExerciseID   string `json:"exercise_id"`
			Name         string `json:"name"`
			SessionValue *int64 `json:"session_value"`
			WorkSets     int    `json:"work_sets"`
		} `json:"exercises"`
	} `json:"items"`
	NextCursor *string `json:"next_cursor"`
}

func (p workoutPage) dates() []string {
	dates := []string{}
	for _, w := range p.Items {
		dates = append(dates, w.LocalDate)
	}
	return dates
}

// fixtureWorkoutDates are the local dates of the fixture's workouts, newest first, from every exercise's dates.
func (f fixtureOwner) fixtureWorkoutDates() []string {
	seen := map[string]bool{}
	dates := []string{}
	for _, e := range f.ref.Exercises {
		for _, d := range e.Dates {
			if !seen[d] {
				seen[d] = true
				dates = append(dates, d)
			}
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(dates)))
	return dates
}

func TestListWorkouts(t *testing.T) {
	t.Run("fixture_is_27_newest_first", func(t *testing.T) {
		f := seededOwner(t)
		page := decode[workoutPage](t, mustGet(t, f.owner, "api/v1/workouts?limit=30"))
		want := f.fixtureWorkoutDates()
		if got := page.dates(); !slices.Equal(got, want) || page.NextCursor != nil {
			t.Errorf("GET workouts?limit=30 lists %v (next_cursor %v), want the fixture's %d workouts newest first %v and next_cursor null",
				got, page.NextCursor, len(want), want)
		}
		first := page.Items[len(page.Items)-1]
		if len(first.Exercises) != 2 || first.Exercises[0].ExerciseID != f.ids["pull-up"] || first.Exercises[0].Name != "Pull-up" ||
			first.Exercises[0].SessionValue == nil || *first.Exercises[0].SessionValue != f.ref.Exercises["pull-up"].Values[0] ||
			first.Exercises[0].WorkSets != f.ref.Exercises["pull-up"].WorkSets[0] {
			t.Errorf("the first workout lists %+v, want Pull-up first with the reference's first value and work sets", first.Exercises)
		}
	})

	t.Run("cursor_pages_through_the_fixture", func(t *testing.T) {
		f := seededOwner(t)
		first := decode[workoutPage](t, mustGet(t, f.owner, "api/v1/workouts?limit=20"))
		if len(first.Items) != 20 || first.NextCursor == nil {
			t.Fatalf("the first page of 20 has %d items and next_cursor %v, want 20 and a cursor", len(first.Items), first.NextCursor)
		}
		second := decode[workoutPage](t, mustGet(t, f.owner, "api/v1/workouts?limit=20&cursor="+url.QueryEscape(*first.NextCursor)))
		got, want := append(first.dates(), second.dates()...), f.fixtureWorkoutDates()
		if !slices.Equal(got, want) || second.NextCursor != nil {
			t.Errorf("two pages of 20 list %v (next_cursor %v), want every fixture workout once, newest first %v, then null", got, second.NextCursor, want)
		}
	})

	t.Run("filters_by_exercise_and_local_dates", func(t *testing.T) {
		f := seededOwner(t)
		page := decode[workoutPage](t, mustGet(t, f.owner, "api/v1/workouts?exercise_id="+f.ids["pull-up"]+"&from=2026-11-01&to=2026-11-30"))
		var want []string
		for _, d := range f.ref.Exercises["pull-up"].Dates {
			if strings.HasPrefix(d, "2026-11-") {
				want = append([]string{d}, want...)
			}
		}
		if got := page.dates(); !slices.Equal(got, want) {
			t.Errorf("Pull-up in November lists %v, want the reference's %v", got, want)
		}
	})

	t.Run("no_workouts_is_an_empty_list", func(t *testing.T) {
		o := newOwner(t)
		if raw := mustGet(t, o, "api/v1/workouts"); !reflect.DeepEqual(jsonValue(t, string(raw)), jsonValue(t, `{"items":[],"next_cursor":null}`)) {
			t.Errorf("GET workouts without workouts answered %s, want an empty items array and next_cursor null", raw)
		}
	})

	t.Run("invalid_cursor_is_400", func(t *testing.T) {
		o := newOwner(t)
		for _, cursor := range []string{
			"not-base64!",
			base64.RawURLEncoding.EncodeToString([]byte("not json")),
			base64.RawURLEncoding.EncodeToString([]byte(`{"t":1797150000000}`)),
			base64.RawURLEncoding.EncodeToString([]byte(`{"t":"soon","id":"019a0f40-0000-7000-8000-000000000001"}`)),
		} {
			if code, errCode, _ := o.send(http.MethodGet, "api/v1/workouts?cursor="+url.QueryEscape(cursor), ""); code != http.StatusBadRequest || errCode != "bad_request" {
				t.Errorf("cursor %q answered %d %s, want 400 bad_request (04-api.md, \"Pagination\")", cursor, code, errCode)
			}
		}
	})

	t.Run("invalid_query_is_a_field_error", func(t *testing.T) {
		o := newOwner(t)
		for query, field := range map[string]string{
			"limit=0":                "limit",
			"limit=201":              "limit",
			"limit=ten":              "limit",
			"exercise_id=pull-up":    "exercise_id",
			"from=2026-11-31":        "from",
			"to=30.11.2026":          "to",
			"from=2026-11-01&to=nov": "to",
		} {
			code, errCode, raw := o.send(http.MethodGet, "api/v1/workouts?"+query, "")
			env := decode[struct {
				Error struct {
					Fields []struct {
						Field string `json:"field"`
					} `json:"fields"`
				} `json:"error"`
			}](t, raw)
			if code != http.StatusBadRequest || errCode != "validation_failed" || len(env.Error.Fields) != 1 || env.Error.Fields[0].Field != field {
				t.Errorf("GET workouts?%s answered %d %s %s, want 400 validation_failed on %s", query, code, errCode, raw, field)
			}
		}
	})
}
