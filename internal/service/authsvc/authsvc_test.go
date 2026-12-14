package authsvc_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/spushjo/wtrain/internal/database/dbtest"
	"github.com/spushjo/wtrain/internal/database/model"
	"github.com/spushjo/wtrain/internal/service/authsvc"
	"github.com/spushjo/wtrain/internal/service/tokensvc"
	"github.com/spushjo/wtrain/internal/web/apierr"
)

// clock is the service's time source, moved by the test.
type clock struct{ now time.Time }

func (c *clock) Now() time.Time { return c.now }

func setup(t *testing.T) (*authsvc.Service, *gorm.DB, *clock, string) {
	t.Helper()
	db := dbtest.InitDB(t)
	c := &clock{now: time.UnixMilli(1797150000000).UTC()}
	svc := authsvc.New(db, c.Now)
	password, err := svc.CreateOwner(context.Background())
	if err != nil {
		t.Fatalf("create the owner: %v", err)
	}
	return svc, db, c, password
}

func wantCode(t *testing.T, err error, code, doing string) {
	t.Helper()
	var e *apierr.Error
	if !errors.As(err, &e) || e.Code != code {
		t.Errorf("%s gave error %v, want %s", doing, err, code)
	}
}

func TestCreateOwner(t *testing.T) {
	t.Run("generates_a_20_character_password_once", func(t *testing.T) {
		svc, db, _, password := setup(t)
		if !regexp.MustCompile(`^[abcdefghjkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789]{20}$`).MatchString(password) {
			t.Errorf("generated password %q is not 20 characters without look-alikes (0 O o 1 l I)", password)
		}
		var owner model.User
		if err := db.First(&owner).Error; err != nil {
			t.Fatalf("read the owner: %v", err)
		}
		if owner.Username != "owner" || owner.TimeZone != "UTC" || owner.PasswordChangedAtMs != nil || owner.SetupCompletedAtMs != nil {
			t.Errorf("owner is %+v, want username owner, zone UTC, password and setup not yet done", owner)
		}
		if !strings.HasPrefix(owner.PasswordHash, "$argon2id$v=19$m=65536,t=3,p=2$") || strings.Contains(owner.PasswordHash, password) {
			t.Errorf("password stored as %q, want an argon2id PHC string with ADR-0010's parameters", owner.PasswordHash)
		}
		if _, err := svc.CreateOwner(context.Background()); !errors.Is(err, authsvc.ErrOwnerExists) {
			t.Errorf("a second owner was not refused: err %v, want ErrOwnerExists", err)
		}
	})
}

func TestLogin(t *testing.T) {
	ctx := context.Background()

	t.Run("stores_only_session_hash", func(t *testing.T) {
		svc, db, c, password := setup(t)
		session, token, err := svc.Login(ctx, "owner", password, "Mozilla/5.0 (iPhone)")
		if err != nil {
			t.Fatalf("login with the generated password: %v", err)
		}
		if len(token) != 43 {
			t.Errorf("session token %q has %d characters, want 43 (base64url of 32 random bytes)", token, len(token))
		}
		var row model.AuthSession
		if err := db.First(&row, "id = ?", session.ID).Error; err != nil {
			t.Fatalf("read the session row: %v", err)
		}
		sum := sha256.Sum256([]byte(token))
		if row.TokenSHA256 != hex.EncodeToString(sum[:]) {
			t.Errorf("token_sha256 is %q, want the SHA-256 of the cookie value", row.TokenSHA256)
		}
		for column, value := range map[string]string{"id": row.ID, "csrf_token": row.CSRFToken, "user_agent": row.UserAgent} {
			if strings.Contains(value, token) {
				t.Errorf("the plaintext session token is stored in %s", column)
			}
		}
		thirtyDays := c.now.Add(30 * 24 * time.Hour).UnixMilli()
		if row.ExpiresAtMs != thirtyDays || !session.ExpiresAt.Equal(time.UnixMilli(thirtyDays)) {
			t.Errorf("session expires at %d (returned %v), want 30 days after login, %d", row.ExpiresAtMs, session.ExpiresAt, thirtyDays)
		}
		if len(row.CSRFToken) != 43 || row.CSRFToken != session.CSRFToken {
			t.Errorf("csrf_token %q (returned %q), want 43 base64url characters handed to the caller", row.CSRFToken, session.CSRFToken)
		}
	})

	t.Run("wrong_password_and_unknown_user_are_the_same_error", func(t *testing.T) {
		svc, _, _, password := setup(t)
		_, _, err := svc.Login(ctx, "owner", password+"x", "")
		wantCode(t, err, "invalid_credentials", "a wrong password")
		_, _, err = svc.Login(ctx, "someone", password, "")
		wantCode(t, err, "invalid_credentials", "an unknown username")
	})

	t.Run("truncates_the_user_agent_to_256_characters", func(t *testing.T) {
		svc, db, _, password := setup(t)
		session, _, err := svc.Login(ctx, "owner", password, strings.Repeat("é", 300))
		if err != nil {
			t.Fatalf("login with a long user agent: %v", err)
		}
		var row model.AuthSession
		db.First(&row, "id = ?", session.ID)
		if row.UserAgent != strings.Repeat("é", 256) {
			t.Errorf("stored user agent has %d characters, want the first 256", len([]rune(row.UserAgent)))
		}
	})
}

func TestAuthenticate(t *testing.T) {
	ctx := context.Background()

	t.Run("expired_and_deleted_sessions_fail", func(t *testing.T) {
		svc, _, c, password := setup(t)
		expiring, expiringToken, _ := svc.Login(ctx, "owner", password, "")
		deleted, deletedToken, _ := svc.Login(ctx, "owner", password, "")
		if got, err := svc.Authenticate(ctx, expiringToken); err != nil || got.ID != expiring.ID || got.UserID == "" {
			t.Fatalf("a fresh session did not authenticate: %+v, %v", got, err)
		}
		if err := svc.Logout(ctx, deleted.UserID, deleted.ID); err != nil {
			t.Fatalf("logout: %v", err)
		}
		_, err := svc.Authenticate(ctx, deletedToken)
		wantCode(t, err, "unauthenticated", "a logged-out session")

		c.now = expiring.ExpiresAt
		_, err = svc.Authenticate(ctx, expiringToken)
		wantCode(t, err, "unauthenticated", "a session at its expiry instant")
		_, err = svc.Authenticate(ctx, "not-a-session-token")
		wantCode(t, err, "unauthenticated", "an unknown token")
	})

	t.Run("use_slides_the_expiry_at_most_once_a_minute", func(t *testing.T) {
		svc, db, c, password := setup(t)
		login, token, _ := svc.Login(ctx, "owner", password, "")

		c.now = c.now.Add(59 * time.Second)
		got, err := svc.Authenticate(ctx, token)
		if err != nil || got.Renewed || !got.ExpiresAt.Equal(login.ExpiresAt) {
			t.Errorf("use within a minute gave %+v (err %v), want no renewal and the login's expiry", got, err)
		}

		c.now = c.now.Add(2 * time.Second)
		got, err = svc.Authenticate(ctx, token)
		want := c.now.Add(30 * 24 * time.Hour)
		if err != nil || !got.Renewed || !got.ExpiresAt.Equal(want) {
			t.Errorf("use after a minute gave %+v (err %v), want a renewal to %v", got, err, want)
		}
		var row model.AuthSession
		db.First(&row, "id = ?", login.ID)
		if row.LastSeenAtMs != c.now.UnixMilli() || row.ExpiresAtMs != want.UnixMilli() {
			t.Errorf("row has last_seen %d and expires %d, want %d and %d", row.LastSeenAtMs, row.ExpiresAtMs, c.now.UnixMilli(), want.UnixMilli())
		}
	})

	t.Run("revoked_and_expired_tokens_fail", func(t *testing.T) {
		svc, db, c, _ := setup(t)
		tokens, ownerID := tokensvc.New(db, c.Now), ownerOf(t, db)
		revoked, revokedToken, _ := tokensvc.New(db, c.Now).Create(ctx, ownerID, tokensvc.Create{Name: "revoked", Scopes: []string{"read", "write"}})
		expiry := c.now.Add(time.Hour).UnixMilli()
		_, expiringToken, err := tokens.Create(ctx, ownerID, tokensvc.Create{Name: "expiring", Scopes: []string{"read"}, ExpiresAtMs: &expiry})
		if err != nil {
			t.Fatalf("create the tokens: %v", err)
		}
		got, err := svc.AuthenticateToken(ctx, revokedToken)
		if err != nil || got.ID != revoked.ID || got.UserID != ownerID || !slices.Equal(got.Scopes, []string{"read", "write"}) {
			t.Fatalf("a live token authenticated as %+v (err %v), want %s of the owner with read and write", got, err, revoked.ID)
		}
		if err := tokens.Revoke(ctx, ownerID, revoked.ID); err != nil {
			t.Fatalf("revoke: %v", err)
		}
		_, err = svc.AuthenticateToken(ctx, revokedToken)
		wantCode(t, err, "unauthenticated", "a revoked token")

		if _, err := svc.AuthenticateToken(ctx, expiringToken); err != nil {
			t.Errorf("a token before its expiry failed: %v", err)
		}
		c.now = time.UnixMilli(expiry)
		_, err = svc.AuthenticateToken(ctx, expiringToken)
		wantCode(t, err, "unauthenticated", "a token at its expiry instant")
		_, err = svc.AuthenticateToken(ctx, "wtr_"+strings.Repeat("x", 43))
		wantCode(t, err, "unauthenticated", "an unknown token")
	})

	t.Run("token_use_records_last_used_at_most_once_a_minute", func(t *testing.T) {
		svc, db, c, _ := setup(t)
		created, token, err := tokensvc.New(db, c.Now).Create(ctx, ownerOf(t, db), tokensvc.Create{Name: "ci", Scopes: []string{"read"}})
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		lastUsed := func() *int64 {
			var row model.APIToken
			db.Take(&row, "id = ?", created.ID)
			return row.LastUsedAtMs
		}
		first := c.now.UnixMilli()
		if _, err := svc.AuthenticateToken(ctx, token); err != nil || lastUsed() == nil || *lastUsed() != first {
			t.Fatalf("first use left last_used_at %v (err %v), want %d", lastUsed(), err, first)
		}
		c.now = c.now.Add(59 * time.Second)
		if _, err := svc.AuthenticateToken(ctx, token); err != nil || *lastUsed() != first {
			t.Errorf("use 59 s later set last_used_at to %d (err %v), want it kept at %d", *lastUsed(), err, first)
		}
		c.now = c.now.Add(2 * time.Second)
		if _, err := svc.AuthenticateToken(ctx, token); err != nil || *lastUsed() != c.now.UnixMilli() {
			t.Errorf("use 61 s after the first set last_used_at to %d (err %v), want %d", *lastUsed(), err, c.now.UnixMilli())
		}
	})
}

func TestListSessions(t *testing.T) {
	t.Run("most_recently_seen_first_without_expired", func(t *testing.T) {
		ctx := context.Background()
		svc, _, c, password := setup(t)
		old, _, _ := svc.Login(ctx, "owner", password, "old phone")
		c.now = c.now.Add(24 * time.Hour)
		laptop, _, _ := svc.Login(ctx, "owner", password, "laptop")
		c.now = c.now.Add(time.Hour)
		phone, _, _ := svc.Login(ctx, "owner", password, "phone")
		c.now = old.ExpiresAt

		sessions, err := svc.ListSessions(ctx, phone.UserID)
		var ids []string
		for _, s := range sessions {
			ids = append(ids, s.ID)
		}
		if err != nil || !slices.Equal(ids, []string{phone.ID, laptop.ID}) {
			t.Errorf("listed %v (err %v), want phone then laptop (%s, %s): the expired one left out", ids, err, phone.ID, laptop.ID)
		}
	})
}

func TestRevokeSession(t *testing.T) {
	ctx := context.Background()

	t.Run("ends_only_that_session", func(t *testing.T) {
		svc, _, _, password := setup(t)
		kept, keptToken, _ := svc.Login(ctx, "owner", password, "")
		ended, endedToken, _ := svc.Login(ctx, "owner", password, "")
		if err := svc.RevokeSession(ctx, kept.UserID, ended.ID); err != nil {
			t.Fatalf("revoke: %v", err)
		}
		_, err := svc.Authenticate(ctx, endedToken)
		wantCode(t, err, "unauthenticated", "the revoked session")
		if _, err := svc.Authenticate(ctx, keptToken); err != nil {
			t.Errorf("the other session stopped working: %v", err)
		}
	})

	t.Run("unknown_session_is_not_found", func(t *testing.T) {
		svc, _, _, password := setup(t)
		me, _, _ := svc.Login(ctx, "owner", password, "")
		err := svc.RevokeSession(ctx, me.UserID, "019a0f3d-0000-7000-8000-00000000ffff")
		wantCode(t, err, "not_found", "revoking a session that does not exist")
	})
}

func ownerOf(t *testing.T, db *gorm.DB) string {
	t.Helper()
	var owner model.User
	if err := db.Take(&owner).Error; err != nil {
		t.Fatalf("read the owner: %v", err)
	}
	return owner.ID
}

func TestDeleteExpiredSessions(t *testing.T) {
	t.Run("removes_only_expired_sessions", func(t *testing.T) {
		ctx := context.Background()
		svc, db, c, password := setup(t)
		if _, _, err := svc.Login(ctx, "owner", password, ""); err != nil {
			t.Fatalf("login: %v", err)
		}
		c.now = c.now.Add(24 * time.Hour)
		kept, keptToken, _ := svc.Login(ctx, "owner", password, "")
		c.now = c.now.Add(29*24*time.Hour + time.Millisecond)

		if err := svc.DeleteExpiredSessions(ctx); err != nil {
			t.Fatalf("delete expired sessions: %v", err)
		}
		var ids []string
		db.Model(&model.AuthSession{}).Pluck("id", &ids)
		if len(ids) != 1 || ids[0] != kept.ID {
			t.Errorf("sessions left: %v, want only the one still valid (%s)", ids, kept.ID)
		}
		if _, err := svc.Authenticate(ctx, keptToken); err != nil {
			t.Errorf("the valid session no longer authenticates: %v", err)
		}
	})
}

func TestChangePassword(t *testing.T) {
	ctx := context.Background()
	const newPassword = "a long sentence of my own"

	t.Run("deletes_other_sessions", func(t *testing.T) {
		svc, db, c, password := setup(t)
		current, currentToken, _ := svc.Login(ctx, "owner", password, "")
		_, phoneToken, _ := svc.Login(ctx, "owner", password, "")
		_, laptopToken, _ := svc.Login(ctx, "owner", password, "")
		c.now = c.now.Add(time.Hour)

		if err := svc.ChangePassword(ctx, current.UserID, current.ID, password, newPassword); err != nil {
			t.Fatalf("change the generated password: %v", err)
		}
		if _, err := svc.Authenticate(ctx, currentToken); err != nil {
			t.Errorf("the session that changed the password was logged out: %v", err)
		}
		for name, token := range map[string]string{"phone": phoneToken, "laptop": laptopToken} {
			_, err := svc.Authenticate(ctx, token)
			wantCode(t, err, "unauthenticated", "the "+name+" session after the password change")
		}
		var owner model.User
		db.First(&owner)
		if owner.PasswordChangedAtMs == nil || *owner.PasswordChangedAtMs != c.now.UnixMilli() || owner.UpdatedAtMs != c.now.UnixMilli() {
			t.Errorf("password_changed_at_ms %v and updated_at_ms %d, want both %d", owner.PasswordChangedAtMs, owner.UpdatedAtMs, c.now.UnixMilli())
		}
		if _, _, err := svc.Login(ctx, "owner", newPassword, ""); err != nil {
			t.Errorf("login with the new password: %v", err)
		}
		_, _, err := svc.Login(ctx, "owner", password, "")
		wantCode(t, err, "invalid_credentials", "login with the generated password after the change")
	})

	t.Run("wrong_current_password_changes_nothing", func(t *testing.T) {
		svc, db, _, password := setup(t)
		current, _, _ := svc.Login(ctx, "owner", password, "")
		_, otherToken, _ := svc.Login(ctx, "owner", password, "")

		err := svc.ChangePassword(ctx, current.UserID, current.ID, password+"x", newPassword)
		wantCode(t, err, "invalid_credentials", "a wrong current password")
		var owner model.User
		db.First(&owner)
		if owner.PasswordChangedAtMs != nil {
			t.Errorf("password_changed_at_ms is %d after a refused change, want null", *owner.PasswordChangedAtMs)
		}
		if _, err := svc.Authenticate(ctx, otherToken); err != nil {
			t.Errorf("a refused change logged the other session out: %v", err)
		}
	})

	t.Run("new_password_equal_to_the_current_one_names_new_password", func(t *testing.T) {
		svc, db, _, password := setup(t)
		current, _, _ := svc.Login(ctx, "owner", password, "")

		err := svc.ChangePassword(ctx, current.UserID, current.ID, password, password)
		var e *apierr.Error
		if !errors.As(err, &e) || e.Code != "validation_failed" || len(e.Fields) != 1 ||
			e.Fields[0].Field != "new_password" || e.Fields[0].Code != "same_as_current" {
			t.Fatalf("reusing the current password gave %v, want validation_failed with new_password same_as_current", err)
		}
		var owner model.User
		db.First(&owner)
		if owner.PasswordChangedAtMs != nil {
			t.Errorf("reusing the current password counted as a change at %d", *owner.PasswordChangedAtMs)
		}
	})
}
