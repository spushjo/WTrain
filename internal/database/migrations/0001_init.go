package migrations

import (
	"database/sql"

	"github.com/spushjo/wtrain/internal/database"
)

// Init creates the owner account and its browser sessions (01-domain-model.md, "user", "auth_session").
var Init = database.Migration{Version: 1, Name: "init", Up: func(tx *sql.Tx) error {
	_, err := tx.Exec(`
CREATE TABLE user (
	id                     TEXT    PRIMARY KEY CHECK (length(id) = 36),
	username               TEXT    NOT NULL UNIQUE
	                               CHECK (length(username) BETWEEN 3 AND 64 AND username NOT GLOB '*[^a-z0-9._-]*'),
	password_hash          TEXT    NOT NULL,
	password_changed_at_ms INTEGER,
	time_zone              TEXT    NOT NULL,
	unit_system            TEXT    NOT NULL DEFAULT 'metric' CHECK (unit_system IN ('metric', 'imperial')),
	locale                 TEXT    NOT NULL DEFAULT 'en-US',
	theme                  TEXT    NOT NULL DEFAULT 'system' CHECK (theme IN ('system', 'light', 'dark')),
	setup_completed_at_ms  INTEGER,
	created_at_ms          INTEGER NOT NULL,
	updated_at_ms          INTEGER NOT NULL
);

CREATE TABLE auth_session (
	id              TEXT    PRIMARY KEY CHECK (length(id) = 36),
	user_id         TEXT    NOT NULL REFERENCES user (id) ON DELETE CASCADE,
	token_sha256    TEXT    NOT NULL UNIQUE CHECK (length(token_sha256) = 64),
	csrf_token      TEXT    NOT NULL CHECK (length(csrf_token) = 43),
	created_at_ms   INTEGER NOT NULL,
	last_seen_at_ms INTEGER NOT NULL,
	expires_at_ms   INTEGER NOT NULL,
	user_agent      TEXT    NOT NULL CHECK (length(user_agent) <= 256)
);

CREATE INDEX auth_session_expires ON auth_session (expires_at_ms);
`)
	return err
}}
