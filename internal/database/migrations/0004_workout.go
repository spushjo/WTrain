package migrations

import (
	"database/sql"

	"github.com/spushjo/wtrain/internal/database"
)

// Workout creates workouts and the exercises done in them (01-domain-model.md, "workout", "workout_exercise").
var Workout = database.Migration{Version: 4, Name: "workout", Up: func(tx *sql.Tx) error {
	_, err := tx.Exec(`
CREATE TABLE workout (
	id            TEXT    PRIMARY KEY CHECK (length(id) = 36),
	user_id       TEXT    NOT NULL REFERENCES user (id) ON DELETE CASCADE,
	started_at_ms INTEGER NOT NULL,
	time_zone     TEXT    NOT NULL CHECK (length(time_zone) > 0),
	ended_at_ms   INTEGER CHECK (ended_at_ms >= started_at_ms),
	bodyweight_g  INTEGER CHECK (bodyweight_g BETWEEN 20000 AND 400000),
	notes         TEXT    NOT NULL DEFAULT '' CHECK (length(notes) <= 2000),
	created_at_ms INTEGER NOT NULL,
	updated_at_ms INTEGER NOT NULL
);
CREATE INDEX workout_user_started ON workout (user_id, started_at_ms DESC, id DESC);

CREATE TABLE workout_exercise (
	id            TEXT    PRIMARY KEY CHECK (length(id) = 36),
	user_id       TEXT    NOT NULL REFERENCES user (id) ON DELETE CASCADE,
	workout_id    TEXT    NOT NULL REFERENCES workout (id) ON DELETE CASCADE,
	exercise_id   TEXT    NOT NULL REFERENCES exercise (id) ON DELETE RESTRICT,
	position      INTEGER NOT NULL CHECK (position >= 0),
	rest_target_s INTEGER CHECK (rest_target_s BETWEEN 0 AND 900),
	notes         TEXT    NOT NULL DEFAULT '' CHECK (length(notes) <= 1000),
	created_at_ms INTEGER NOT NULL,
	updated_at_ms INTEGER NOT NULL
);
CREATE INDEX workout_exercise_exercise ON workout_exercise (exercise_id, workout_id);
CREATE INDEX workout_exercise_workout ON workout_exercise (workout_id, position);
`)
	return err
}}
