package apitypes

import (
	"slices"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/spushjo/wtrain/internal/i18n"
)

// ChangePasswordRequest is the body of PUT /api/v1/auth/password.
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" example:"7kQm2xPw9rTn4vBz6hJc"`
	NewPassword     string `json:"new_password" example:"a long sentence of my own" minLength:"12" maxLength:"128"`
}

// ProfilePatch is the body of PATCH /api/v1/profile; a field left out keeps its value.
type ProfilePatch struct {
	TimeZone       *string `json:"time_zone,omitempty" example:"Europe/Istanbul"`
	UnitSystem     *string `json:"unit_system,omitempty" example:"metric"`
	Locale         *string `json:"locale,omitempty" example:"en-US"`
	Theme          *string `json:"theme,omitempty" example:"system"`
	Accent         *string `json:"accent,omitempty" example:"classic"`
	SetupCompleted *bool   `json:"setup_completed,omitempty" example:"true"`
}

// The new password's length in characters (06-architecture.md, "Authentication and security"), as its tags state it.
const (
	passwordMinLength = 12
	passwordMaxLength = 128
)

// Validate checks the new password's length; the service checks it against the current one.
func (r ChangePasswordRequest) Validate() []FieldError {
	switch n := utf8.RuneCountInString(r.NewPassword); {
	case n < passwordMinLength:
		return []FieldError{{Field: "new_password", Code: "too_short", Params: map[string]string{"min": strconv.Itoa(passwordMinLength)}}}
	case n > passwordMaxLength:
		return []FieldError{{Field: "new_password", Code: "too_long", Params: map[string]string{"max": strconv.Itoa(passwordMaxLength)}}}
	}
	return nil
}

// Validate checks each value sent against 01-domain-model.md, "user"; fields come in name order.
func (p ProfilePatch) Validate() []FieldError {
	var fields []FieldError
	check := func(name string, value *string, valid func(string) bool) {
		if value != nil && !valid(*value) {
			fields = append(fields, FieldError{Field: name, Code: "invalid_format", Params: map[string]string{}})
		}
	}
	oneOf := func(values ...string) func(string) bool {
		return func(v string) bool { return slices.Contains(values, v) }
	}
	check("accent", p.Accent, oneOf("classic", "contrast", "ember"))
	check("locale", p.Locale, func(l string) bool { _, err := i18n.Messages(l); return err == nil })
	if p.SetupCompleted != nil && !*p.SetupCompleted {
		fields = append(fields, FieldError{Field: "setup_completed", Code: "invalid_format", Params: map[string]string{}})
	}
	check("theme", p.Theme, oneOf("system", "light", "dark"))
	check("time_zone", p.TimeZone, validZone)
	check("unit_system", p.UnitSystem, oneOf("metric", "imperial"))
	return fields
}

// validZone accepts IANA names; LoadLocation also takes "" for UTC and "Local" for the host's zone, which are not names.
func validZone(name string) bool {
	if name == "" || name == "Local" {
		return false
	}
	_, err := time.LoadLocation(name)
	return err == nil
}
