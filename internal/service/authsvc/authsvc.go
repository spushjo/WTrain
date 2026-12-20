// Package authsvc owns the owner account, password checks and browser sessions (ADR-0010).
package authsvc

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/spushjo/wtrain/internal/database/model"
	"github.com/spushjo/wtrain/internal/service/tokensvc"
	"github.com/spushjo/wtrain/internal/uuidv7"
	"github.com/spushjo/wtrain/internal/web/apierr"
	"github.com/spushjo/wtrain/internal/web/apitypes"
)

const (
	// OwnerUsername is the account the first start creates (06-architecture.md, "Authentication and security").
	OwnerUsername = "owner"
	// SessionTTL is how long a session lasts after its last renewal (04-api.md, "Authentication and scopes").
	SessionTTL      = 30 * 24 * time.Hour
	renewAfter      = time.Minute
	maxUserAgentLen = 256
)

var (
	// ErrOwnerExists refuses a second owner.
	ErrOwnerExists = errors.New("an owner already exists")
	// ErrNoOwner is a management command run before the owner exists.
	ErrNoOwner = errors.New("there is no owner yet; run wtrain admin init or start the server once")
)

// Service is the auth service; now is its clock.
type Service struct {
	db  *gorm.DB
	now func() time.Time
}

// New returns the service over db.
func New(db *gorm.DB, now func() time.Time) *Service { return &Service{db: db, now: now} }

// Session is an authenticated browser session; Renewed says the expiry slid and the cookie needs re-issuing.
type Session struct {
	ID, UserID, CSRFToken string
	ExpiresAt             time.Time
	Renewed               bool
}

// Me is a session with its user: what the frontend loads after login and on every start.
type Me struct {
	Session
	User model.User
}

// CreateOwner creates the owner with a generated password, which it returns; the owner changes it at first login.
func (s *Service) CreateOwner(ctx context.Context) (string, error) {
	password, err := generatePassword()
	if err != nil {
		return "", err
	}
	now := s.now().UnixMilli()
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var users int64
		if err := tx.Model(&model.User{}).Count(&users).Error; err != nil {
			return err
		}
		if users > 0 {
			return ErrOwnerExists
		}
		return tx.Create(&model.User{
			ID: uuidv7.New(), Username: OwnerUsername, PasswordHash: hashPassword(password),
			TimeZone: "UTC", UnitSystem: "metric", Locale: "en-US", Theme: "system", Accent: "classic",
			CreatedAtMs: now, UpdatedAtMs: now,
		}).Error
	})
	if err != nil {
		return "", err
	}
	return password, nil
}

// OwnerID is the owner's id, for management commands that act as the owner.
func (s *Service) OwnerID(ctx context.Context) (string, error) {
	var owner model.User
	err := s.db.WithContext(ctx).Where("username = ?", OwnerUsername).Take(&owner).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", ErrNoOwner
	}
	return owner.ID, err
}

// Login checks the password and starts a session; the returned token is the cookie value, stored only as its SHA-256.
func (s *Service) Login(ctx context.Context, username, password, userAgent string) (Me, string, error) {
	var user model.User
	err := s.db.WithContext(ctx).Where("username = ?", username).Take(&user).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		passwordMatches(dummyHash(), password)
		return Me{}, "", apierr.InvalidCredentials
	case err != nil:
		return Me{}, "", err
	case !passwordMatches(user.PasswordHash, password):
		return Me{}, "", apierr.InvalidCredentials
	}
	token, csrf := randomToken(), randomToken()
	now := s.now()
	row := model.AuthSession{
		ID: uuidv7.New(), UserID: user.ID, TokenSHA256: tokenHash(token), CSRFToken: csrf,
		CreatedAtMs: now.UnixMilli(), LastSeenAtMs: now.UnixMilli(), ExpiresAtMs: now.Add(SessionTTL).UnixMilli(),
		UserAgent: truncate(userAgent, maxUserAgentLen),
	}
	if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
		return Me{}, "", fmt.Errorf("create session: %w", err)
	}
	return Me{Session: sessionOf(row), User: user}, token, nil
}

// Authenticate finds the live session of a cookie value and slides its expiry at most once a minute (R4-13).
func (s *Service) Authenticate(ctx context.Context, token string) (Session, error) {
	var row model.AuthSession
	now := s.now()
	err := s.db.WithContext(ctx).Where("token_sha256 = ? AND expires_at_ms > ?", tokenHash(token), now.UnixMilli()).Take(&row).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return Session{}, apierr.Unauthenticated
	case err != nil:
		return Session{}, err
	}
	if now.Sub(time.UnixMilli(row.LastSeenAtMs)) <= renewAfter {
		return sessionOf(row), nil
	}
	row.LastSeenAtMs, row.ExpiresAtMs = now.UnixMilli(), now.Add(SessionTTL).UnixMilli()
	if err := s.db.WithContext(ctx).Model(&row).Select("last_seen_at_ms", "expires_at_ms").Updates(&row).Error; err != nil {
		return Session{}, fmt.Errorf("renew session: %w", err)
	}
	session := sessionOf(row)
	session.Renewed = true
	return session, nil
}

// Logout deletes the user's session.
func (s *Service) Logout(ctx context.Context, userID, sessionID string) error {
	return s.db.WithContext(ctx).Where("user_id = ? AND id = ?", userID, sessionID).Delete(&model.AuthSession{}).Error
}

// Me adds the session's user.
func (s *Service) Me(ctx context.Context, session Session) (Me, error) {
	var user model.User
	err := s.db.WithContext(ctx).Where("id = ?", session.UserID).Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Me{}, apierr.Unauthenticated
	}
	return Me{Session: session, User: user}, err
}

// DeleteExpiredSessions is the sweep run at start and hourly (06-architecture.md, "Authentication and security").
func (s *Service) DeleteExpiredSessions(ctx context.Context) error {
	return s.db.WithContext(ctx).Where("expires_at_ms <= ?", s.now().UnixMilli()).Delete(&model.AuthSession{}).Error
}

func sessionOf(row model.AuthSession) Session {
	return Session{ID: row.ID, UserID: row.UserID, CSRFToken: row.CSRFToken, ExpiresAt: time.UnixMilli(row.ExpiresAtMs)}
}

// randomToken is 32 random bytes as 43 base64url characters.
func randomToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func tokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n])
}

// ChangePassword replaces the password after checking the current one and ends every other session of the user,
// so a leaked generated password stops working everywhere. The request shape has checked the new one's length.
func (s *Service) ChangePassword(ctx context.Context, userID, sessionID, current, next string) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user model.User
		if err := tx.Where("id = ?", userID).Take(&user).Error; err != nil {
			return err
		}
		if !passwordMatches(user.PasswordHash, current) {
			return apierr.InvalidCredentials
		}
		if next == current {
			return apierr.Validation(apitypes.FieldError{Field: "new_password", Code: "same_as_current", Params: map[string]string{}})
		}
		now := s.now().UnixMilli()
		err := tx.Model(&user).Select("password_hash", "password_changed_at_ms", "updated_at_ms").Updates(&model.User{
			PasswordHash: hashPassword(next), PasswordChangedAtMs: &now, UpdatedAtMs: now,
		}).Error
		if err != nil {
			return fmt.Errorf("store the new password: %w", err)
		}
		return tx.Where("user_id = ? AND id <> ?", userID, sessionID).Delete(&model.AuthSession{}).Error
	})
}

// ResetPassword gives the user a new generated password, which it returns, and ends all of the user's sessions.
func (s *Service) ResetPassword(ctx context.Context, userID string) (string, error) {
	password, err := generatePassword()
	if err != nil {
		return "", err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Model(&model.User{}).Where("id = ?", userID).Updates(map[string]any{
			"password_hash": hashPassword(password), "password_changed_at_ms": nil, "updated_at_ms": s.now().UnixMilli(),
		}).Error
		if err != nil {
			return fmt.Errorf("store the new password: %w", err)
		}
		return tx.Where("user_id = ?", userID).Delete(&model.AuthSession{}).Error
	})
	if err != nil {
		return "", err
	}
	return password, nil
}

// Token is an authenticated API token with the scopes it was created with.
type Token struct {
	ID, UserID, Prefix string
	Scopes             []string
}

// AuthenticateToken finds the live API token of a bearer value and records its use at most once a minute (R5-6).
func (s *Service) AuthenticateToken(ctx context.Context, token string) (Token, error) {
	var row model.APIToken
	now := s.now().UnixMilli()
	err := s.db.WithContext(ctx).
		Where("token_sha256 = ? AND revoked_at_ms IS NULL AND (expires_at_ms IS NULL OR expires_at_ms > ?)", tokensvc.Hash(token), now).
		Take(&row).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return Token{}, apierr.Unauthenticated
	case err != nil:
		return Token{}, err
	}
	if row.LastUsedAtMs == nil || time.Duration(now-*row.LastUsedAtMs)*time.Millisecond > renewAfter {
		if err := s.db.WithContext(ctx).Model(&row).Update("last_used_at_ms", now).Error; err != nil {
			return Token{}, fmt.Errorf("record token use: %w", err)
		}
	}
	return Token{ID: row.ID, UserID: row.UserID, Prefix: row.TokenPrefix, Scopes: strings.Split(row.Scopes, ",")}, nil
}

// ListSessions is every live session of the user, most recently seen first.
func (s *Service) ListSessions(ctx context.Context, userID string) ([]model.AuthSession, error) {
	sessions := []model.AuthSession{}
	err := s.db.WithContext(ctx).Where("user_id = ? AND expires_at_ms > ?", userID, s.now().UnixMilli()).
		Order("last_seen_at_ms DESC, id DESC").Find(&sessions).Error
	return sessions, err
}

// RevokeSession ends one session of the user.
func (s *Service) RevokeSession(ctx context.Context, userID, id string) error {
	res := s.db.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).Delete(&model.AuthSession{})
	if res.Error == nil && res.RowsAffected == 0 {
		return apierr.NotFound
	}
	return res.Error
}
