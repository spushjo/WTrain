package model

// APIToken is a scoped token for the REST API; the table holds its SHA-256 and first 8 characters, never the token.
type APIToken struct {
	ID           string `gorm:"primaryKey"`
	UserID       string
	Name         string
	TokenPrefix  string
	TokenSHA256  string `gorm:"column:token_sha256"`
	Scopes       string
	ExpiresAtMs  *int64
	LastUsedAtMs *int64
	RevokedAtMs  *int64
	CreatedAtMs  int64
}
