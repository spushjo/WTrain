package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/spushjo/wtrain/internal/database/dbtest"
	"github.com/spushjo/wtrain/internal/service/authsvc"
	"github.com/spushjo/wtrain/internal/service/exercisesvc"
	"github.com/spushjo/wtrain/internal/service/tokensvc"
	"github.com/spushjo/wtrain/internal/web/apierr"
)

func wantNotFound(t *testing.T, err error, doing string) {
	t.Helper()
	var e *apierr.Error
	if !errors.As(err, &e) || e.Code != "not_found" {
		t.Errorf("%s gave %v, want not_found: another user's row is 404, never 403 (I-01)", doing, err)
	}
}

// TestUserScoping checks I-01 for every service method that takes an ID (07-testing-strategy.md, "Invariants").
func TestUserScoping(t *testing.T) {
	ctx := context.Background()
	now := func() time.Time { return time.UnixMilli(1797150000000).UTC() }

	t.Run("tokensvc/other_users_row_is_not_found", func(t *testing.T) {
		db := dbtest.InitDB(t)
		owner, other := dbtest.CreateUser(t, db, "owner"), dbtest.CreateUser(t, db, "coach")
		tokens := tokensvc.New(db, now)
		created, token, err := tokens.Create(ctx, owner, tokensvc.Create{Name: "ci", Scopes: []string{"read"}})
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		wantNotFound(t, tokens.Revoke(ctx, other, created.ID), "revoking the owner's token as another user")
		if listed, err := tokens.List(ctx, other); err != nil || len(listed) != 0 {
			t.Errorf("another user listed %d tokens (err %v), want none of the owner's", len(listed), err)
		}
		if _, err := authsvc.New(db, now).AuthenticateToken(ctx, token); err != nil {
			t.Errorf("the owner's token stopped working after another user's revoke: %v", err)
		}
	})

	t.Run("authsvc/other_users_row_is_not_found", func(t *testing.T) {
		db := dbtest.InitDB(t)
		auth := authsvc.New(db, now)
		password, err := auth.CreateOwner(ctx)
		if err != nil {
			t.Fatalf("create the owner: %v", err)
		}
		other := dbtest.CreateUser(t, db, "coach")
		session, token, err := auth.Login(ctx, "owner", password, "")
		if err != nil {
			t.Fatalf("login: %v", err)
		}
		wantNotFound(t, auth.RevokeSession(ctx, other, session.ID), "revoking the owner's session as another user")
		if listed, err := auth.ListSessions(ctx, other); err != nil || len(listed) != 0 {
			t.Errorf("another user listed %d sessions (err %v), want none of the owner's", len(listed), err)
		}
		if _, err := auth.Authenticate(ctx, token); err != nil {
			t.Errorf("the owner's session ended after another user's revoke: %v", err)
		}
	})
	t.Run("exercisesvc/other_users_row_is_not_found", func(t *testing.T) {
		db := dbtest.InitDB(t)
		owner, other := dbtest.CreateUser(t, db, "owner"), dbtest.CreateUser(t, db, "coach")
		exercises := exercisesvc.New(db, now)
		created, err := exercises.Create(ctx, owner, exercisesvc.Create{Name: "Pull-up", Laterality: "bilateral", Measure: "reps", LoadMode: "bodyweight"})
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		_, err = exercises.Get(ctx, other, created.ID)
		wantNotFound(t, err, "reading the owner's exercise as another user")
		archive := true
		_, err = exercises.Patch(ctx, other, created.ID, exercisesvc.Patch{Archived: &archive})
		wantNotFound(t, err, "archiving the owner's exercise as another user")
		if listed, err := exercises.List(ctx, other, true); err != nil || len(listed) != 0 {
			t.Errorf("another user listed %d exercises (err %v), want none of the owner's", len(listed), err)
		}
		if got, err := exercises.Get(ctx, owner, created.ID); err != nil || got.ArchivedAtMs != nil {
			t.Errorf("the owner's exercise is %+v (err %v) after another user's patch, want it unarchived", got, err)
		}
	})
}
