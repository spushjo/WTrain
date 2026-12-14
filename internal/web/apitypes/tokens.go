package apitypes

import (
	"slices"
	"strconv"
	"time"
	"unicode/utf8"
)

// AuthSession is one live browser session of the owner.
type AuthSession struct {
	ID         string `json:"id" example:"019a0f3d-0000-7000-8000-000000000001"`
	CreatedAt  string `json:"created_at" example:"2026-10-07T15:26:47.000Z"`
	LastSeenAt string `json:"last_seen_at" example:"2026-10-08T06:02:11.000Z"`
	ExpiresAt  string `json:"expires_at" example:"2026-11-07T06:02:11.000Z"`
	UserAgent  string `json:"user_agent" example:"Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X)"`
	Current    bool   `json:"current" example:"true"`
}

// AuthSessionList is the answer of GET /api/v1/auth/sessions.
type AuthSessionList struct {
	Items []AuthSession `json:"items"`
}

// ApiToken (04-api.md's shape name) is an API token as listed; the token itself is shown only once, in CreatedToken.
type ApiToken struct {
	ID          string   `json:"id" example:"019a0f3e-0000-7000-8000-000000000001"`
	Name        string   `json:"name" example:"export-script"`
	TokenPrefix string   `json:"token_prefix" example:"a1b2c3d4"`
	Scopes      []string `json:"scopes"`
	ExpiresAt   *string  `json:"expires_at" example:"2027-01-01T00:00:00.000Z"`
	LastUsedAt  *string  `json:"last_used_at" example:"2026-10-08T06:02:11.000Z"`
	CreatedAt   string   `json:"created_at" example:"2026-10-07T15:26:47.000Z"`
	RevokedAt   *string  `json:"revoked_at" example:"2026-10-09T18:40:00.000Z"`
}

// ApiTokenList is the answer of GET /api/v1/tokens.
type ApiTokenList struct {
	Items []ApiToken `json:"items"`
}

// CreateTokenRequest is the body of POST /api/v1/tokens.
type CreateTokenRequest struct {
	Name      string   `json:"name" example:"export-script" minLength:"1" maxLength:"64"`
	Scopes    []string `json:"scopes"`
	ExpiresAt *string  `json:"expires_at" example:"2027-01-01T00:00:00.000Z"`
}

// CreatedToken is the answer of POST /api/v1/tokens: the only time the token appears.
type CreatedToken struct {
	ApiToken ApiToken `json:"api_token"`
	Token    string   `json:"token" example:"wtr_kq3Yt0b2V9xH1mR8sWcJ4nLpZa6dEuFgQiTo7yKhB5v"`
}

// TokenScopes are the scopes a token may hold (01-domain-model.md, "Enumerations").
var TokenScopes = []string{"admin", "read", "write"}

const tokenNameMaxLength = 64

// Validate checks the request against 01-domain-model.md, "api_token"; the service checks that the expiry is ahead.
func (r CreateTokenRequest) Validate() []FieldError {
	var fields []FieldError
	field := func(name, code string, params map[string]string) {
		fields = append(fields, FieldError{Field: name, Code: code, Params: params})
	}
	if r.ExpiresAt != nil {
		if _, err := ParseInstant(*r.ExpiresAt); err != nil {
			field("expires_at", "invalid_format", map[string]string{})
		}
	}
	switch n := utf8.RuneCountInString(r.Name); {
	case n == 0:
		field("name", "required", map[string]string{})
	case n > tokenNameMaxLength:
		field("name", "too_long", map[string]string{"max": strconv.Itoa(tokenNameMaxLength)})
	}
	switch {
	case len(r.Scopes) == 0:
		field("scopes", "required", map[string]string{})
	case slices.ContainsFunc(r.Scopes, func(s string) bool { return !slices.Contains(TokenScopes, s) }):
		field("scopes", "invalid_format", map[string]string{})
	}
	return fields
}

// ParseInstant reads an RFC 3339 instant (04-api.md, "Conventions") as epoch milliseconds.
func ParseInstant(s string) (int64, error) {
	t, err := time.Parse(time.RFC3339, s)
	return t.UnixMilli(), err
}
