package controller_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/spushjo/wtrain/internal/web/webtest"
)

type exercise struct {
	ID                   string  `json:"id"`
	Name                 string  `json:"name"`
	Laterality           string  `json:"laterality"`
	Measure              string  `json:"measure"`
	LoadMode             string  `json:"load_mode"`
	DefaultSets          int     `json:"default_sets"`
	DefaultRestS         int     `json:"default_rest_s"`
	Archived             bool    `json:"archived"`
	SessionCount         int     `json:"session_count"`
	LastTrainedLocalDate *string `json:"last_trained_local_date"`
	CreatedAt            string  `json:"created_at"`
	UpdatedAt            string  `json:"updated_at"`
}

const pullUpBody = `{"name":"Pull-up","laterality":"bilateral","measure":"reps","load_mode":"bodyweight"}`

func exerciseBody(name string) string {
	return strings.Replace(pullUpBody, "Pull-up", name, 1)
}

// owner is a logged-in owner of a fresh server.
type owner struct {
	s      *webtest.Server
	cookie *http.Cookie
	csrf   string
}

func newOwner(t *testing.T) owner {
	t.Helper()
	s := webtest.New(t)
	cookie, csrf := s.Login(t)
	return owner{s, cookie, csrf}
}

func (o owner) send(method, path, body string) (int, string, []byte) {
	rec := o.s.As(o.cookie, o.csrf, webtest.Request(method, path, body))
	return rec.Code, webtest.ErrorCode(rec), rec.Body.Bytes()
}

func (o owner) create(t *testing.T, body string) exercise {
	t.Helper()
	code, errCode, raw := o.send(http.MethodPost, "api/v1/exercises", body)
	var e exercise
	if err := json.Unmarshal(raw, &e); code != http.StatusCreated || err != nil {
		t.Fatalf("POST exercises %s answered %d %s (err %v), want 201 Exercise", body, code, errCode, err)
	}
	return e
}

func (o owner) list(t *testing.T, query string) []string {
	t.Helper()
	code, errCode, raw := o.send(http.MethodGet, "api/v1/exercises"+query, "")
	var list struct{ Items []exercise }
	if err := json.Unmarshal(raw, &list); code != http.StatusOK || err != nil {
		t.Fatalf("GET exercises%s answered %d %s (err %v), want 200 with items", query, code, errCode, err)
	}
	names := []string{}
	for _, e := range list.Items {
		names = append(names, e.Name)
	}
	return names
}

func (o owner) nameKey(t *testing.T, id string) string {
	t.Helper()
	var key string
	if err := o.s.DB.Table("exercise").Select("name_key").Where("id = ?", id).Scan(&key).Error; err != nil {
		t.Fatalf("read the name_key of %s: %v", id, err)
	}
	return key
}

func TestCreateExercise(t *testing.T) {
	t.Run("answers_201_with_the_defaults_and_lists_it", func(t *testing.T) {
		o := newOwner(t)
		got := o.create(t, pullUpBody)
		want := exercise{
			ID: got.ID, Name: "Pull-up", Laterality: "bilateral", Measure: "reps", LoadMode: "bodyweight",
			DefaultSets: 5, DefaultRestS: 120, CreatedAt: "2026-12-13T08:20:00.000Z", UpdatedAt: "2026-12-13T08:20:00.000Z",
		}
		if got != want {
			t.Errorf("POST exercises answered %+v, want %+v: 5 sets, 120 s, no sessions and never trained", got, want)
		}
		if key := o.nameKey(t, got.ID); key != "pull-up" {
			t.Errorf("the stored row has name_key %q, want pull-up", key)
		}
		if names := o.list(t, ""); !reflect.DeepEqual(names, []string{"Pull-up"}) {
			t.Errorf("GET exercises lists %v, want the new Pull-up", names)
		}
	})

	t.Run("the_same_name_key_is_409_conflict_on_name", func(t *testing.T) {
		o := newOwner(t)
		o.create(t, pullUpBody)
		rec := o.s.As(o.cookie, o.csrf, webtest.Request(http.MethodPost, "api/v1/exercises", exerciseBody("  pull-UP ")))
		if rec.Code != http.StatusConflict || webtest.ErrorCode(rec) != "conflict" {
			t.Fatalf("a second '  pull-UP ' answered %d %s, want 409 conflict (I-04)", rec.Code, webtest.ErrorCode(rec))
		}
		if got, want := webtest.FieldErrors(t, rec), []string{"name not_unique"}; !reflect.DeepEqual(got, want) {
			t.Errorf("the conflict names fields %v, want %v (R5-11)", got, want)
		}
	})

	t.Run("rejects_what_the_dictionary_does_not_allow", func(t *testing.T) {
		for _, tc := range []struct {
			name, body string
			want       []string
		}{
			{"blank_name", exerciseBody("   "), []string{"name required"}},
			{"name_over_80_characters", exerciseBody(strings.Repeat("n", 81)), []string{"name too_long"}},
			{"unknown_laterality", strings.Replace(pullUpBody, "bilateral", "both", 1), []string{"laterality invalid_format"}},
			{"missing_measure", `{"name":"Dip","laterality":"bilateral","load_mode":"external"}`, []string{"measure required"}},
			{"no_sets", strings.Replace(pullUpBody, "}", `,"default_sets":0}`, 1), []string{"default_sets out_of_range"}},
			{"rest_over_15_minutes", strings.Replace(pullUpBody, "}", `,"default_rest_s":901}`, 1), []string{"default_rest_s out_of_range"}},
			{
				"several_in_name_order", `{"name":"","laterality":"x","measure":"reps","load_mode":"y","default_sets":21}`,
				[]string{"default_sets out_of_range", "laterality invalid_format", "load_mode invalid_format", "name required"},
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				o := newOwner(t)
				rec := o.s.As(o.cookie, o.csrf, webtest.Request(http.MethodPost, "api/v1/exercises", tc.body))
				if rec.Code != http.StatusBadRequest || webtest.ErrorCode(rec) != "validation_failed" {
					t.Fatalf("%s answered %d %s, want 400 validation_failed", tc.body, rec.Code, webtest.ErrorCode(rec))
				}
				if got := webtest.FieldErrors(t, rec); !reflect.DeepEqual(got, tc.want) {
					t.Errorf("%s named fields %v, want %v", tc.body, got, tc.want)
				}
			})
		}
	})

	t.Run("needs_the_write_scope", func(t *testing.T) {
		o := newOwner(t)
		read := o.s.Token(t, o.cookie, o.csrf, "reader", "read")
		if rec := o.s.Bearer(read, webtest.Request(http.MethodPost, "api/v1/exercises", pullUpBody)); rec.Code != http.StatusForbidden {
			t.Errorf("a read token creating an exercise got %d %s, want 403 forbidden", rec.Code, webtest.ErrorCode(rec))
		}
		write := o.s.Token(t, o.cookie, o.csrf, "writer", "write")
		if rec := o.s.Bearer(write, webtest.Request(http.MethodPost, "api/v1/exercises", pullUpBody)); rec.Code != http.StatusCreated {
			t.Errorf("a write token creating an exercise got %d %s, want 201", rec.Code, webtest.ErrorCode(rec))
		}
	})
}

func TestPatchExercise(t *testing.T) {
	patch := func(o owner, id, body string) (int, string, exercise, []byte) {
		code, errCode, raw := o.send(http.MethodPatch, "api/v1/exercises/"+id, body)
		var e exercise
		_ = json.Unmarshal(raw, &e)
		return code, errCode, e, raw
	}

	t.Run("rename_onto_another_name_is_409_and_onto_a_free_one_200", func(t *testing.T) {
		o := newOwner(t)
		o.create(t, pullUpBody)
		dip := o.create(t, exerciseBody("Bar dip"))
		if code, errCode, _, _ := patch(o, dip.ID, `{"name":"pull-up"}`); code != http.StatusConflict || errCode != "conflict" {
			t.Errorf("renaming Bar dip to pull-up answered %d %s, want 409 conflict (I-04)", code, errCode)
		}
		code, errCode, got, _ := patch(o, dip.ID, `{"name":"Ring dip"}`)
		if code != http.StatusOK || got.Name != "Ring dip" {
			t.Fatalf("renaming Bar dip to Ring dip answered %d %s %+v, want 200 named Ring dip", code, errCode, got)
		}
		if key := o.nameKey(t, dip.ID); key != "ring dip" {
			t.Errorf("the renamed row has name_key %q, want ring dip", key)
		}
	})

	t.Run("default_rest_changes_to_90", func(t *testing.T) {
		o := newOwner(t)
		e := o.create(t, pullUpBody)
		code, errCode, got, _ := patch(o, e.ID, `{"default_rest_s":90}`)
		want := e
		want.DefaultRestS = 90
		if code != http.StatusOK || got != want {
			t.Errorf("PATCH default_rest_s 90 answered %d %s %+v, want 200 %+v", code, errCode, got, want)
		}
	})

	t.Run("rejects_values_outside_the_dictionary", func(t *testing.T) {
		o := newOwner(t)
		e := o.create(t, pullUpBody)
		for _, tc := range []struct{ body, want string }{
			{`{"name":" "}`, "name required"},
			{`{"measure":"distance"}`, "measure invalid_format"},
			{`{"default_sets":21}`, "default_sets out_of_range"},
			{`{"default_rest_s":-15}`, "default_rest_s out_of_range"},
			{`{"archived":"yes"}`, "archived invalid_format"},
		} {
			rec := o.s.As(o.cookie, o.csrf, webtest.Request(http.MethodPatch, "api/v1/exercises/"+e.ID, tc.body))
			if got := webtest.FieldErrors(t, rec); rec.Code != http.StatusBadRequest || !reflect.DeepEqual(got, []string{tc.want}) {
				t.Errorf("PATCH %s answered %d with fields %v, want 400 naming %q", tc.body, rec.Code, got, tc.want)
			}
		}
	})

	t.Run("an_unknown_id_is_404", func(t *testing.T) {
		o := newOwner(t)
		for _, method := range []string{http.MethodGet, http.MethodPatch} {
			if code, errCode, _ := o.send(method, "api/v1/exercises/019a0f3f-0000-7000-8000-000000000001", `{"archived":true}`); code != http.StatusNotFound || errCode != "not_found" {
				t.Errorf("%s of an unknown exercise answered %d %s, want 404 not_found", method, code, errCode)
			}
		}
	})
}

func TestExercises(t *testing.T) {
	t.Run("archived_is_hidden_unless_include_archived", func(t *testing.T) {
		o := newOwner(t)
		e := o.create(t, pullUpBody)
		code, errCode, raw := o.send(http.MethodGet, "api/v1/exercises/"+e.ID, "")
		var got exercise
		if err := json.Unmarshal(raw, &got); code != http.StatusOK || err != nil || got != e {
			t.Fatalf("GET exercises/{id} answered %d %s %+v, want 200 %+v", code, errCode, got, e)
		}
		code, errCode, raw = o.send(http.MethodPatch, "api/v1/exercises/"+e.ID, `{"archived":true}`)
		if err := json.Unmarshal(raw, &got); code != http.StatusOK || err != nil || !got.Archived {
			t.Fatalf("archiving answered %d %s %+v, want 200 with archived true", code, errCode, got)
		}
		if names := o.list(t, ""); len(names) != 0 {
			t.Errorf("GET exercises lists %v after archiving, want the archived Pull-up hidden", names)
		}
		if names := o.list(t, "?include_archived=true"); !reflect.DeepEqual(names, []string{"Pull-up"}) {
			t.Errorf("GET exercises?include_archived=true lists %v, want the archived Pull-up", names)
		}
		if names := o.list(t, "?include_archived=false"); len(names) != 0 {
			t.Errorf("GET exercises?include_archived=false lists %v, want none", names)
		}
	})

	t.Run("an_unreadable_include_archived_is_400", func(t *testing.T) {
		o := newOwner(t)
		rec := o.s.As(o.cookie, "", webtest.Request(http.MethodGet, "api/v1/exercises?include_archived=yes", ""))
		if got := webtest.FieldErrors(t, rec); rec.Code != http.StatusBadRequest || !reflect.DeepEqual(got, []string{"include_archived invalid_format"}) {
			t.Errorf("include_archived=yes answered %d with fields %v, want 400 include_archived invalid_format", rec.Code, got)
		}
	})
}
