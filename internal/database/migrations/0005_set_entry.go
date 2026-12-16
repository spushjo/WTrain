package migrations

import (
	"database/sql"

	"github.com/spushjo/wtrain/internal/database"
)

// SetEntry creates the performed sets (01-domain-model.md, "set_entry"); the rules that depend on the
// exercise (I-05 to I-08) are the service's.
var SetEntry = database.Migration{Version: 5, Name: "set_entry", Up: func(tx *sql.Tx) error {
	_, err := tx.Exec(`
CREATE TABLE set_entry (
	id                  TEXT    PRIMARY KEY CHECK (length(id) = 36),
	user_id             TEXT    NOT NULL REFERENCES user (id) ON DELETE CASCADE,
	workout_exercise_id TEXT    NOT NULL REFERENCES workout_exercise (id) ON DELETE CASCADE,
	position            INTEGER NOT NULL CHECK (position >= 0),
	kind                TEXT    NOT NULL CHECK (kind IN ('work', 'warmup')),
	reps                INTEGER CHECK (reps BETWEEN 0 AND 1000),
	duration_ms         INTEGER CHECK (duration_ms BETWEEN 0 AND 86400000),
	load_g              INTEGER CHECK (load_g BETWEEN 0 AND 1000000),
	side                TEXT    NOT NULL CHECK (side IN ('none', 'each', 'left', 'right')),
	rir                 INTEGER CHECK (rir BETWEEN 0 AND 10),
	completed_at_ms     INTEGER,
	created_at_ms       INTEGER NOT NULL,
	updated_at_ms       INTEGER NOT NULL
);
CREATE INDEX set_entry_workout_exercise ON set_entry (workout_exercise_id, position);
`)
	return err
}}
