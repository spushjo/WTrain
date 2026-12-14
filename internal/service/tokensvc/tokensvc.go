// Package tokensvc owns the owner's API tokens: creation, listing and revocation (01-domain-model.md, "api_token").
package tokensvc

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/spushjo/wtrain/internal/database/model"
	"github.com/spushjo/wtrain/internal/uuidv7"
	"github.com/spushjo/wtrain/internal/web/apierr"
	"github.com/spushjo/wtrain/internal/web/apitypes"
)

// Prefix starts every API token (04-api.md, "Authentication and scopes").
const Prefix = "wtr_"

// Token is a stored token as the token endpoints answer it.
type Token = model.APIToken

// Create is a new token's name, scopes and optional expiry; the request shape has checked each.
type Create struct {
	Name        string
	Scopes      []string
	ExpiresAtMs *int64
}

// Service is the token service; now is its clock.
type Service struct {
	db  *gorm.DB
	now func() time.Time
}

// New returns the service over db.
func New(db *gorm.DB, now func() time.Time) *Service { return &Service{db: db, now: now} }

// Create stores a new token and returns it with its plaintext, which is never stored: only its SHA-256
// and the 8 characters after wtr_ (R5-1).
func (s *Service) Create(ctx context.Context, userID string, c Create) (Token, string, error) {
	now := s.now().UnixMilli()
	if c.ExpiresAtMs != nil && *c.ExpiresAtMs <= now {
		return Token{}, "", apierr.Validation(apitypes.FieldError{
			Field: "expires_at", Code: "too_early", Params: map[string]string{"min": apitypes.Instant(now)},
		})
	}
	scopes := slices.Clone(c.Scopes)
	slices.Sort(scopes)
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	token := Prefix + base64.RawURLEncoding.EncodeToString(b)
	row := Token{
		ID: uuidv7.New(), UserID: userID, Name: c.Name, TokenPrefix: token[len(Prefix) : len(Prefix)+8],
		TokenSHA256: Hash(token), Scopes: strings.Join(slices.Compact(scopes), ","),
		ExpiresAtMs: c.ExpiresAtMs, CreatedAtMs: now,
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var taken int64
		if err := tx.Model(&Token{}).Where("user_id = ? AND name = ?", userID, c.Name).Count(&taken).Error; err != nil {
			return err
		}
		if taken > 0 {
			return apierr.Conflict(apitypes.FieldError{Field: "name", Code: "not_unique", Params: map[string]string{}})
		}
		if err := tx.Create(&row).Error; err != nil {
			return fmt.Errorf("create token: %w", err)
		}
		return nil
	})
	if err != nil {
		return Token{}, "", err
	}
	return row, token, nil
}

// Hash is how a token is stored and looked up: the lowercase hex SHA-256 of the whole wtr_ string.
func Hash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// List is every token of the user, revoked ones included, newest first (R5-2).
func (s *Service) List(ctx context.Context, userID string) ([]Token, error) {
	tokens := []Token{}
	err := s.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at_ms DESC, id DESC").Find(&tokens).Error
	return tokens, err
}

// Revoke stops the token from authenticating; revoking it again keeps the first instant (R5-2).
func (s *Service) Revoke(ctx context.Context, userID, id string) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row Token
		err := tx.Where("user_id = ? AND id = ?", userID, id).Take(&row).Error
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			return apierr.NotFound
		case err != nil || row.RevokedAtMs != nil:
			return err
		}
		return tx.Model(&row).Update("revoked_at_ms", s.now().UnixMilli()).Error
	})
}
