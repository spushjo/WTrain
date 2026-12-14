package model

// AuthSession is a browser login; the cookie holds the token, the table only its SHA-256.
type AuthSession struct {
	ID           string `gorm:"primaryKey"`
	UserID       string
	TokenSHA256  string `gorm:"column:token_sha256"`
	CSRFToken    string `gorm:"column:csrf_token"`
	CreatedAtMs  int64
	LastSeenAtMs int64
	ExpiresAtMs  int64
	UserAgent    string
}
