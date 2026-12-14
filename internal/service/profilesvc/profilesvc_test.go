package profilesvc_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/spushjo/wtrain/internal/database/dbtest"
	"github.com/spushjo/wtrain/internal/database/model"
	"github.com/spushjo/wtrain/internal/service/authsvc"
	"github.com/spushjo/wtrain/internal/service/profilesvc"
	"github.com/spushjo/wtrain/internal/web/apierr"
)

type clock struct{ now time.Time }

func (c *clock) Now() time.Time { return c.now }

func setup(t *testing.T) (*profilesvc.Service, *gorm.DB, *clock, string) {
	t.Helper()
	db := dbtest.InitDB(t)
	c := &clock{now: time.UnixMilli(1797150000000).UTC()}
	if _, err := authsvc.New(db, c.Now).CreateOwner(context.Background()); err != nil {
		t.Fatalf("create the owner: %v", err)
	}
	var owner model.User
	if err := db.First(&owner).Error; err != nil {
		t.Fatalf("read the owner: %v", err)
	}
	return profilesvc.New(db, c.Now), db, c, owner.ID
}

func ptr[T any](v T) *T { return &v }

func TestPatchProfile(t *testing.T) {
	ctx := context.Background()

	t.Run("setup_completed_only_true_once", func(t *testing.T) {
		svc, _, c, ownerID := setup(t)
		first := c.now.Add(time.Minute)
		c.now = first
		got, err := svc.Patch(ctx, ownerID, profilesvc.Patch{
			TimeZone: ptr("Europe/Istanbul"), UnitSystem: ptr("metric"), SetupCompleted: true,
		})
		if err != nil {
			t.Fatalf("finish setup: %v", err)
		}
		if got.SetupCompletedAtMs == nil || *got.SetupCompletedAtMs != first.UnixMilli() || got.TimeZone != "Europe/Istanbul" {
			t.Fatalf("after setup the profile is %+v, want zone Europe/Istanbul and setup completed at %d", got, first.UnixMilli())
		}

		c.now = c.now.Add(time.Hour)
		got, err = svc.Patch(ctx, ownerID, profilesvc.Patch{SetupCompleted: true})
		if err != nil {
			t.Fatalf("send setup_completed again: %v", err)
		}
		if *got.SetupCompletedAtMs != first.UnixMilli() {
			t.Errorf("a second setup_completed moved setup_completed_at to %d, want it kept at the first, %d", *got.SetupCompletedAtMs, first.UnixMilli())
		}
	})

	t.Run("changes_only_the_fields_sent", func(t *testing.T) {
		svc, db, c, ownerID := setup(t)
		if _, err := svc.Patch(ctx, ownerID, profilesvc.Patch{TimeZone: ptr("Europe/Istanbul"), SetupCompleted: true}); err != nil {
			t.Fatalf("finish setup: %v", err)
		}
		c.now = c.now.Add(time.Hour)
		if _, err := svc.Patch(ctx, ownerID, profilesvc.Patch{UnitSystem: ptr("imperial")}); err != nil {
			t.Fatalf("switch to imperial: %v", err)
		}
		var owner model.User
		db.First(&owner, "id = ?", ownerID)
		if owner.UnitSystem != "imperial" || owner.TimeZone != "Europe/Istanbul" || owner.Theme != "system" || owner.Locale != "en-US" {
			t.Errorf("stored profile is %+v, want imperial with the zone, theme and locale unchanged", owner)
		}
		if owner.UpdatedAtMs != c.now.UnixMilli() {
			t.Errorf("updated_at_ms is %d, want the patch time %d", owner.UpdatedAtMs, c.now.UnixMilli())
		}
	})

	t.Run("another_users_id_is_not_found", func(t *testing.T) {
		svc, _, _, _ := setup(t)
		_, err := svc.Patch(ctx, "019a0f3c-0000-7000-8000-000000000000", profilesvc.Patch{UnitSystem: ptr("imperial")})
		if !errors.Is(err, apierr.NotFound) {
			t.Errorf("patching a user that is not the caller gave %v, want not_found (I-01)", err)
		}
		_, err = svc.Get(ctx, "019a0f3c-0000-7000-8000-000000000000")
		if !errors.Is(err, apierr.NotFound) {
			t.Errorf("reading a user that is not the caller gave %v, want not_found (I-01)", err)
		}
	})
}
