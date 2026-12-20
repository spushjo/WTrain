// Package model holds the GORM structs, one file per table (01-domain-model.md, "Data dictionary").
package model

// User is the owner account and its preferences.
type User struct {
	ID                  string `gorm:"primaryKey"`
	Username            string
	PasswordHash        string
	PasswordChangedAtMs *int64
	TimeZone            string
	UnitSystem          string
	Locale              string
	Theme               string
	Accent              string `gorm:"default:classic"`
	SetupCompletedAtMs  *int64
	CreatedAtMs         int64
	UpdatedAtMs         int64
}
