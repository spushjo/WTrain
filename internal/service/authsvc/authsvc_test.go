package authsvc_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/spushjo/wtrain/internal/database/dbtest"
	"github.com/spushjo/wtrain/internal/database/model"
	"github.com/spushjo/wtrain/internal/service/authsvc"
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
