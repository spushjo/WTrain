// Package profilesvc owns the owner's preferences: time zone, units, locale, theme, accent and finishing setup.
package profilesvc

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/spushjo/wtrain/internal/database/model"
	"github.com/spushjo/wtrain/internal/web/apierr"
)

// Profile is the owner's row as the profile endpoints answer it.
type Profile = model.User

// Patch holds the preferences to change; a nil field is left as it is.
type Patch struct {
	TimeZone, UnitSystem, Locale, Theme, Accent *string
	SetupCompleted                              bool
}

// Service is the profile service; now is its clock.
type Service struct {
	db  *gorm.DB
	now func() time.Time
}

// New returns the service over db.
func New(db *gorm.DB, now func() time.Time) *Service { return &Service{db: db, now: now} }

// Get is the user's profile.
func (s *Service) Get(ctx context.Context, userID string) (Profile, error) {
	return find(s.db.WithContext(ctx), userID)
}

// Patch changes the preferences p names. Setup completes once: a later setup_completed keeps the first instant.
func (s *Service) Patch(ctx context.Context, userID string, p Patch) (Profile, error) {
	var user Profile
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		if user, err = find(tx, userID); err != nil {
			return err
		}
		for _, f := range []struct {
			from *string
			to   *string
		}{{p.TimeZone, &user.TimeZone}, {p.UnitSystem, &user.UnitSystem}, {p.Locale, &user.Locale}, {p.Theme, &user.Theme}, {p.Accent, &user.Accent}} {
			if f.from != nil {
				*f.to = *f.from
			}
		}
		now := s.now().UnixMilli()
		if p.SetupCompleted && user.SetupCompletedAtMs == nil {
			user.SetupCompletedAtMs = &now
		}
		user.UpdatedAtMs = now
		return tx.Model(&user).
			Select("time_zone", "unit_system", "locale", "theme", "accent", "setup_completed_at_ms", "updated_at_ms").
			Updates(&user).Error
	})
	return user, err
}

func find(db *gorm.DB, userID string) (Profile, error) {
	var user Profile
	err := db.Where("id = ?", userID).Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Profile{}, apierr.NotFound
	}
	return user, err
}
