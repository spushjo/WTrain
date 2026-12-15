package migrations

import (
	"database/sql"

	"github.com/spushjo/wtrain/internal/database"
)

// Exercise creates the owner's exercise catalogue (01-domain-model.md, "exercise").
var Exercise = database.Migration{Version: 3, Name: "exercise", Up: func(tx *sql.Tx) error {
	_, err := tx.Exec(`
CREATE TABLE exercise (
	id             TEXT    PRIMARY KEY CHECK (length(id) = 36),
	user_id        TEXT    NOT NULL REFERENCES user (id) ON DELETE CASCADE,
	name           TEXT    NOT NULL CHECK (length(name) BETWEEN 1 AND 80),
	name_key       TEXT    NOT NULL,
	laterality     TEXT    NOT NULL CHECK (laterality IN ('bilateral', 'unilateral')),
	measure        TEXT    NOT NULL CHECK (measure IN ('reps', 'time')),
	load_mode      TEXT    NOT NULL CHECK (load_mode IN ('bodyweight', 'external')),
	default_sets   INTEGER NOT NULL DEFAULT 5 CHECK (default_sets BETWEEN 1 AND 20),
	default_rest_s INTEGER NOT NULL DEFAULT 120 CHECK (default_rest_s BETWEEN 0 AND 900),
	archived_at_ms INTEGER,
	created_at_ms  INTEGER NOT NULL,
	updated_at_ms  INTEGER NOT NULL,
	UNIQUE (user_id, name_key)
);
`)
	return err
}}
