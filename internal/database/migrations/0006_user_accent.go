package migrations

import (
	"database/sql"

	"github.com/spushjo/wtrain/internal/database"
)

// UserAccent adds the owner's accent preset to the profile (01-domain-model.md, "user"; ADR-0023).
var UserAccent = database.Migration{Version: 6, Name: "user_accent", Up: func(tx *sql.Tx) error {
	_, err := tx.Exec(`
ALTER TABLE user ADD COLUMN accent TEXT NOT NULL DEFAULT 'classic' CHECK (accent IN ('classic', 'contrast', 'ember'));
`)
	return err
}}
