package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/spushjo/wtrain/internal/service/tokensvc"
	"github.com/spushjo/wtrain/tests/support/dbtest"
	"github.com/spushjo/wtrain/tests/support/webtest"
)

// TestUserScoping checks I-01 and I-11 through HTTP: another user's request for the owner's rows is
// 404 not_found, never 403, their lists hold none of them, and the owner's rows stay as they were.
func TestUserScoping(t *testing.T) {
	o := newOwner(t)
	pullUp := o.start(t)
	if code, errCode, _ := o.send(http.MethodPut, setPath, setBody); code != http.StatusCreated {
		t.Fatalf("the owner's PUT set answered %d %s, want 201", code, errCode)
	}
	code, errCode, raw := o.send(http.MethodPost, "api/v1/tokens", `{"name":"ci","scopes":["read"],"expires_at":null}`)
	var created struct {
		APIToken apiToken `json:"api_token"`
	}
	if err := json.Unmarshal(raw, &created); code != http.StatusCreated || err != nil {
		t.Fatalf("the owner's POST tokens answered %d %s (err %v)", code, errCode, err)
	}
	coach := dbtest.CreateUser(t, o.s.DB, "coach")
	_, bearer, err := tokensvc.New(o.s.DB, o.s.Clock.Now).Create(context.Background(), coach,
		tokensvc.Create{Name: "coach", Scopes: []string{"read", "write", "admin"}})
	if err != nil {
		t.Fatalf("create the other user's token: %v", err)
	}
	asCoach := func(method, path, body string) (int, string) {
		rec := o.s.Bearer(bearer, webtest.Request(method, path, body))
		return rec.Code, webtest.ErrorCode(rec)
	}

	exercisePath := "api/v1/exercises/" + pullUp.ID
	for _, r := range []struct{ method, path, body string }{
		{http.MethodGet, exercisePath, ""},
		{http.MethodPatch, exercisePath, `{"archived":true}`},
		{http.MethodGet, exercisePath + "/prefill", ""},
		{http.MethodGet, "api/v1/analytics/exercises/" + pullUp.ID, ""},
		{http.MethodGet, workoutPath, ""},
		{http.MethodGet, workoutPath + "/summary", ""},
		{http.MethodPatch, workoutPath, `{"notes":"coach"}`},
		{http.MethodPut, workoutPath, startBody},
		{http.MethodPut, entryPath, entryBody(pullUp.ID)},
		{http.MethodPut, setPath, setBody},
		{http.MethodDelete, setPath, ""},
		{http.MethodDelete, entryPath, ""},
		{http.MethodDelete, workoutPath, ""},
		{http.MethodDelete, "api/v1/tokens/" + created.APIToken.ID, ""},
	} {
		if code, errCode := asCoach(r.method, r.path, r.body); code != http.StatusNotFound || errCode != "not_found" {
			t.Errorf("%s %s by another user answered %d %s, want 404 not_found (I-01)", r.method, r.path, code, errCode)
		}
	}
	ownerIDs := map[string]bool{pullUp.ID: true, "019a0f40-0000-7000-8000-000000000001": true, created.APIToken.ID: true}
	for _, path := range []string{"api/v1/exercises", "api/v1/workouts", "api/v1/tokens"} {
		rec := o.s.Bearer(bearer, webtest.Request(http.MethodGet, path, ""))
		var list struct {
			Items []struct{ ID string } `json:"items"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &list); rec.Code != http.StatusOK || err != nil {
			t.Fatalf("GET %s by another user answered %d (err %v): %s", path, rec.Code, err, rec.Body)
		}
		for _, item := range list.Items {
			if ownerIDs[item.ID] {
				t.Errorf("GET %s by another user lists the owner's %s (I-01)", path, item.ID)
			}
		}
	}

	code, _, raw = o.send(http.MethodGet, workoutPath, "")
	mine := decode[workout](t, raw)
	if code != http.StatusOK || mine.Notes != "" || len(mine.Exercises) != 1 || len(mine.Exercises[0].Sets) != 1 {
		t.Errorf("after another user's requests the owner's workout answered %d %+v, want it unchanged with one set", code, mine)
	}
	if code, _, raw = o.send(http.MethodGet, exercisePath, ""); code != http.StatusOK || decode[exercise](t, raw).Archived {
		t.Errorf("after another user's PATCH the owner's exercise answered %d %s, want it unarchived", code, raw)
	}
	if listed := listTokens(t, o.s, o.cookie); len(listed) != 1 {
		t.Errorf("after another user's DELETE the owner lists %d tokens, want the one they made", len(listed))
	}
}
