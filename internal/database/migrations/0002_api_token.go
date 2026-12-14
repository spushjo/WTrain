package migrations

import (
	"database/sql"

	"github.com/spushjo/wtrain/internal/database"
)

// APIToken creates the owner's scoped API tokens (01-domain-model.md, "api_token").
var APIToken = database.Migration{Version: 2, Name: "api_token", Up: func(tx *sql.Tx) error {
	_, err := tx.Exec(`
CREATE TABLE api_token (
	id              TEXT    PRIMARY KEY CHECK (length(id) = 36),
	user_id         TEXT    NOT NULL REFERENCES user (id) ON DELETE CASCADE,
	name            TEXT    NOT NULL CHECK (length(name) BETWEEN 1 AND 64),
	token_prefix    TEXT    NOT NULL CHECK (length(token_prefix) = 8),
	token_sha256    TEXT    NOT NULL UNIQUE CHECK (length(token_sha256) = 64),
	scopes          TEXT    NOT NULL CHECK (scopes IN
	                        ('admin', 'read', 'write', 'admin,read', 'admin,write', 'read,write', 'admin,read,write')),
	expires_at_ms   INTEGER,
	last_used_at_ms INTEGER,
	revoked_at_ms   INTEGER,
	created_at_ms   INTEGER NOT NULL,
	UNIQUE (user_id, name)
);
`)
	return err
}}
