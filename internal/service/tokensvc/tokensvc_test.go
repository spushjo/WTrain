package tokensvc_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"reflect"
	"regexp"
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

type clock struct{ now time.Time }

func (c *clock) Now() time.Time { return c.now }

func setup(t *testing.T) (*tokensvc.Service, *gorm.DB, *clock, string) {
	t.Helper()
	db := dbtest.InitDB(t)
	c := &clock{now: time.UnixMilli(1797150000000).UTC()}
	if _, err := authsvc.New(db, c.Now).CreateOwner(context.Background()); err != nil {
		t.Fatalf("create the owner: %v", err)
	}
	var owner model.User
	if err := db.Take(&owner).Error; err != nil {
		t.Fatalf("read the owner: %v", err)
	}
	return tokensvc.New(db, c.Now), db, c, owner.ID
}

func TestCreateToken(t *testing.T) {
	ctx := context.Background()

	t.Run("stores_hash_and_prefix_only", func(t *testing.T) {
		svc, db, _, ownerID := setup(t)
		created, token, err := svc.Create(ctx, ownerID, tokensvc.Create{Name: "export-script", Scopes: []string{"read"}})
		if err != nil {
			t.Fatalf("create a token: %v", err)
		}
		if !regexp.MustCompile(`^wtr_[A-Za-z0-9_-]{43}$`).MatchString(token) {
			t.Fatalf("token %q is not wtr_ and 43 base64url characters (32 random bytes)", token)
		}
		var row model.APIToken
		if err := db.Take(&row, "id = ?", created.ID).Error; err != nil {
			t.Fatalf("the created token %q has no row: %v", created.ID, err)
		}
		sum := sha256.Sum256([]byte(token))
		if row.TokenSHA256 != hex.EncodeToString(sum[:]) {
			t.Errorf("token_sha256 = %q, want the hex SHA-256 of the whole wtr_ token (R5-1)", row.TokenSHA256)
		}
		if row.TokenPrefix != token[4:12] {
			t.Errorf("token_prefix = %q, want the 8 characters after wtr_ (%q)", row.TokenPrefix, token[4:12])
		}
		if row.Name != "export-script" || row.Scopes != "read" || row.UserID != ownerID || row.RevokedAtMs != nil || row.LastUsedAtMs != nil {
			t.Errorf("row is %+v, want export-script with scope read, owned by %s, never used or revoked", row, ownerID)
		}
		v := reflect.ValueOf(row)
		for i := range v.NumField() {
			if s, ok := v.Field(i).Interface().(string); ok && strings.Contains(s, token[4:]) {
				t.Errorf("column %s stores the token's secret part: %q", v.Type().Field(i).Name, s)
			}
		}
	})

	t.Run("scopes_are_stored_sorted_once", func(t *testing.T) {
		svc, _, _, ownerID := setup(t)
		created, _, err := svc.Create(ctx, ownerID, tokensvc.Create{Name: "ci", Scopes: []string{"write", "read", "write"}})
		if err != nil || created.Scopes != "read,write" {
			t.Errorf("scopes write, read, write were stored as %q (err %v), want read,write: sorted, each once", created.Scopes, err)
		}
	})

	t.Run("a_taken_name_is_a_conflict_on_name", func(t *testing.T) {
		svc, _, _, ownerID := setup(t)
		if _, _, err := svc.Create(ctx, ownerID, tokensvc.Create{Name: "ci", Scopes: []string{"read"}}); err != nil {
			t.Fatalf("create the first token: %v", err)
		}
		_, _, err := svc.Create(ctx, ownerID, tokensvc.Create{Name: "ci", Scopes: []string{"write"}})
		var e *apierr.Error
		if !errors.As(err, &e) || e.Code != "conflict" || len(e.Fields) != 1 || e.Fields[0].Field != "name" || e.Fields[0].Code != "not_unique" {
			t.Errorf("a second token named ci gave %v, want 409 conflict naming name as not_unique (R5-11)", err)
		}
	})

	t.Run("expiry_must_be_in_the_future", func(t *testing.T) {
		svc, _, c, ownerID := setup(t)
		now := c.now.UnixMilli()
		_, _, err := svc.Create(ctx, ownerID, tokensvc.Create{Name: "ci", Scopes: []string{"read"}, ExpiresAtMs: &now})
		var e *apierr.Error
		if !errors.As(err, &e) || e.Code != "validation_failed" || len(e.Fields) != 1 || e.Fields[0].Field != "expires_at" ||
			e.Fields[0].Code != "too_early" || e.Fields[0].Params["min"] != "2026-12-13T08:20:00.000Z" {
			t.Errorf("an expiry at the current instant gave %v, want expires_at too_early with min = now (R5-4)", err)
		}
		later := now + 1
		if created, _, err := svc.Create(ctx, ownerID, tokensvc.Create{Name: "ci", Scopes: []string{"read"}, ExpiresAtMs: &later}); err != nil || created.ExpiresAtMs == nil || *created.ExpiresAtMs != later {
			t.Errorf("an expiry one millisecond ahead gave %+v (err %v), want it stored", created, err)
		}
	})
}

func TestListTokens(t *testing.T) {
	t.Run("newest_first_with_revoked", func(t *testing.T) {
		ctx := context.Background()
		svc, _, c, ownerID := setup(t)
		var ids []string
		for _, name := range []string{"first", "second", "third"} {
			created, _, err := svc.Create(ctx, ownerID, tokensvc.Create{Name: name, Scopes: []string{"read"}})
			if err != nil {
				t.Fatalf("create %s: %v", name, err)
			}
			ids = append(ids, created.ID)
			c.now = c.now.Add(time.Second)
		}
		if err := svc.Revoke(ctx, ownerID, ids[1]); err != nil {
			t.Fatalf("revoke second: %v", err)
		}
		tokens, err := svc.List(ctx, ownerID)
		var names []string
		for _, tok := range tokens {
			names = append(names, tok.Name)
		}
		if err != nil || !reflect.DeepEqual(names, []string{"third", "second", "first"}) {
			t.Fatalf("listed %v (err %v), want third, second, first: newest first, the revoked one kept", names, err)
		}
		if tokens[1].RevokedAtMs == nil || tokens[0].RevokedAtMs != nil {
			t.Errorf("revoked_at of third and second: %v and %v, want only second revoked", tokens[0].RevokedAtMs, tokens[1].RevokedAtMs)
		}
	})
}

func TestRevokeToken(t *testing.T) {
	t.Run("repeated_revoke_keeps_the_first_instant", func(t *testing.T) {
		ctx := context.Background()
		svc, db, c, ownerID := setup(t)
		created, _, err := svc.Create(ctx, ownerID, tokensvc.Create{Name: "ci", Scopes: []string{"read"}})
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		first := c.now.UnixMilli()
		if err := svc.Revoke(ctx, ownerID, created.ID); err != nil {
			t.Fatalf("revoke: %v", err)
		}
		c.now = c.now.Add(time.Hour)
		if err := svc.Revoke(ctx, ownerID, created.ID); err != nil {
			t.Errorf("revoking again gave %v, want success (204, R5-2)", err)
		}
		var row model.APIToken
		db.Take(&row, "id = ?", created.ID)
		if row.RevokedAtMs == nil || *row.RevokedAtMs != first {
			t.Errorf("revoked_at = %v after a second revoke, want the first instant %d", row.RevokedAtMs, first)
		}
	})

	t.Run("unknown_id_is_not_found", func(t *testing.T) {
		svc, _, _, ownerID := setup(t)
		err := svc.Revoke(context.Background(), ownerID, "019a0f3e-0000-7000-8000-00000000ffff")
		var e *apierr.Error
		if !errors.As(err, &e) || e.Code != "not_found" {
			t.Errorf("revoking a token that does not exist gave %v, want not_found", err)
		}
	})
}
