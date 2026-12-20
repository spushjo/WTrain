package apitypes

import "time"

// LoginRequest is the body of POST /api/v1/auth/login.
type LoginRequest struct {
	Username string `json:"username" example:"owner"`
	Password string `json:"password" example:"correct horse battery staple"`
}

// Me is the signed-in owner and the session's CSRF token.
type Me struct {
	User               Profile `json:"user"`
	CSRFToken          string  `json:"csrf_token" example:"kq3Yt0b2V9xH1mR8sWcJ4nLpZa6dEuFgQiTo7yKhB5v"`
	MustChangePassword bool    `json:"must_change_password" example:"true"`
	SetupCompleted     bool    `json:"setup_completed" example:"false"`
}

// Profile is the owner's account and preferences.
type Profile struct {
	ID               string  `json:"id" example:"019a0f3c-8f2e-7b1a-9c3d-5e6f7a8b9c0d"`
	Username         string  `json:"username" example:"owner"`
	TimeZone         string  `json:"time_zone" example:"Europe/Istanbul"`
	UnitSystem       string  `json:"unit_system" example:"metric"`
	Locale           string  `json:"locale" example:"en-US"`
	Theme            string  `json:"theme" example:"system"`
	Accent           string  `json:"accent" example:"classic"`
	SetupCompletedAt *string `json:"setup_completed_at" example:"2026-10-07T15:26:47.000Z"`
}

// Instant formats epoch milliseconds as the API's RFC 3339 UTC instant (04-api.md, "Conventions").
func Instant(ms int64) string {
	return time.UnixMilli(ms).UTC().Format("2006-01-02T15:04:05.000Z")
}
