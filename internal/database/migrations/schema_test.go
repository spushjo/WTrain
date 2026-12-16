package migrations

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spushjo/wtrain/internal/database"
)

func migratedDB(t *testing.T) *sql.DB {
	t.Helper()
	dir := t.TempDir()
	db := openDataDir(t, dir)
	if err := database.Migrate(context.Background(), db, All(), "dev", filepath.Join(dir, "backups")); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

const (
	insertUser = `INSERT INTO user (id, username, password_hash, time_zone, unit_system, locale, theme, created_at_ms, updated_at_ms)
		VALUES (?, ?, '$argon2id$x', 'UTC', 'metric', 'en-US', 'system', 1, 1)`
	insertSession = `INSERT INTO auth_session (id, user_id, token_sha256, csrf_token, created_at_ms, last_seen_at_ms, expires_at_ms, user_agent)
		VALUES (?, ?, ?, 'kq3aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', 1, 1, 2, 'test')`
	insertToken = `INSERT INTO api_token (id, user_id, name, token_prefix, token_sha256, scopes, created_at_ms)
		VALUES (?, ?, ?, 'a1b2c3d4', ?, ?, 1)`
	ownerID = "019a0f3c-8f2e-7b1a-9c3d-5e6f7a8b9c0d"
	otherID = "019a0f3c-8f2e-7b1a-9c3d-5e6f7a8b9c0e"
	hashA   = "9f2c000000000000000000000000000000000000000000000000000000000000"
)

// TestSchema checks the constraints 01-domain-model.md gives the database itself.
func TestSchema(t *testing.T) {
	t.Run("user_and_session_constraints_reject_bad_rows", func(t *testing.T) {
		for _, tc := range []struct {
			name, sql string
			args      []any
			want      string
		}{
			{"duplicate_username", insertUser, []any{"019a0f3c-0000-7000-8000-000000000002", "owner"}, "UNIQUE"},
			{"upper_case_username", insertUser, []any{"019a0f3c-0000-7000-8000-000000000003", "Owner"}, "CHECK"},
			{"short_username", insertUser, []any{"019a0f3c-0000-7000-8000-000000000004", "ow"}, "CHECK"},
			{"session_of_unknown_user", insertSession, []any{"019a0f3d-0000-7000-8000-000000000002", "019a0f3c-0000-7000-8000-00000000ffff", strings.Repeat("b", 64)}, "FOREIGN KEY"},
			{"duplicate_token_hash", insertSession, []any{"019a0f3d-0000-7000-8000-000000000003", ownerID, hashA}, "UNIQUE"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				db := migratedDB(t)
				mustExec(t, db, insertUser, ownerID, "owner")
				mustExec(t, db, insertSession, "019a0f3d-0000-7000-8000-000000000001", ownerID, hashA)
				_, err := db.Exec(tc.sql, tc.args...)
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Errorf("the schema accepted a bad row (err %v), want a %s constraint failure", err, tc.want)
				}
			})
		}
	})

	t.Run("exercise_with_history_cannot_be_deleted", func(t *testing.T) {
		db := workoutDB(t)
		_, err := db.Exec("DELETE FROM exercise WHERE id = ?", pullUpID)
		if err == nil || !strings.Contains(err.Error(), "FOREIGN KEY") {
			t.Errorf("deleting an exercise a workout uses gave err %v, want the RESTRICT foreign key to refuse it (I-09)", err)
		}
	})

	t.Run("deleting_a_user_deletes_its_sessions", func(t *testing.T) {
		db := migratedDB(t)
		mustExec(t, db, insertUser, ownerID, "owner")
		mustExec(t, db, insertSession, "019a0f3d-0000-7000-8000-000000000001", ownerID, hashA)
		mustExec(t, db, "DELETE FROM user WHERE id = ?", ownerID)
		var n int
		if err := db.QueryRow("SELECT count(*) FROM auth_session").Scan(&n); err != nil || n != 0 {
			t.Errorf("%d sessions outlived their user (err %v), want ON DELETE CASCADE to remove them", n, err)
		}
	})
}

func TestTokenSchema(t *testing.T) {
	const tokenA = "019a0f3e-0000-7000-8000-000000000001"
	hashB := strings.Repeat("b", 64)

	t.Run("token_constraints_reject_bad_rows", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			args []any
			want string
		}{
			{"name_taken_by_the_same_user", []any{"019a0f3e-0000-7000-8000-000000000002", ownerID, "export-script", hashB, "read"}, "UNIQUE"},
			{"same_token_hash", []any{"019a0f3e-0000-7000-8000-000000000003", ownerID, "other", hashA, "read"}, "UNIQUE"},
			{"unsorted_scopes", []any{"019a0f3e-0000-7000-8000-000000000004", ownerID, "other", hashB, "write,read"}, "CHECK"},
			{"unknown_scope", []any{"019a0f3e-0000-7000-8000-000000000005", ownerID, "other", hashB, "read,root"}, "CHECK"},
			{"no_scope", []any{"019a0f3e-0000-7000-8000-000000000006", ownerID, "other", hashB, ""}, "CHECK"},
			{"empty_name", []any{"019a0f3e-0000-7000-8000-000000000007", ownerID, "", hashB, "read"}, "CHECK"},
			{"name_over_64_characters", []any{"019a0f3e-0000-7000-8000-000000000008", ownerID, strings.Repeat("n", 65), hashB, "read"}, "CHECK"},
			{"token_of_unknown_user", []any{"019a0f3e-0000-7000-8000-000000000009", "019a0f3c-0000-7000-8000-00000000ffff", "other", hashB, "read"}, "FOREIGN KEY"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				db := migratedDB(t)
				mustExec(t, db, insertUser, ownerID, "owner")
				mustExec(t, db, insertToken, tokenA, ownerID, "export-script", hashA, "read")
				_, err := db.Exec(insertToken, tc.args...)
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Errorf("the schema accepted a bad token row (err %v), want a %s constraint failure", err, tc.want)
				}
			})
		}
	})

	t.Run("another_user_may_reuse_a_token_name", func(t *testing.T) {
		db := migratedDB(t)
		mustExec(t, db, insertUser, ownerID, "owner")
		mustExec(t, db, insertUser, otherID, "coach")
		mustExec(t, db, insertToken, tokenA, ownerID, "export-script", hashA, "admin,read,write")
		if _, err := db.Exec(insertToken, "019a0f3e-0000-7000-8000-000000000002", otherID, "export-script", hashB, "read"); err != nil {
			t.Errorf("a second user could not name a token like the owner's: %v; the name is unique per user only", err)
		}
	})

	t.Run("deleting_a_user_deletes_its_tokens", func(t *testing.T) {
		db := migratedDB(t)
		mustExec(t, db, insertUser, ownerID, "owner")
		mustExec(t, db, insertToken, tokenA, ownerID, "export-script", hashA, "read")
		mustExec(t, db, "DELETE FROM user WHERE id = ?", ownerID)
		var n int
		if err := db.QueryRow("SELECT count(*) FROM api_token").Scan(&n); err != nil || n != 0 {
			t.Errorf("%d tokens outlived their user (err %v), want ON DELETE CASCADE to remove them", n, err)
		}
	})
}

const insertExercise = `INSERT INTO exercise (id, user_id, name, name_key, laterality, measure, load_mode,
	default_sets, default_rest_s, created_at_ms, updated_at_ms) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 1, 1)`

func TestExerciseSchema(t *testing.T) {
	const pullUp = "019a0f3f-0000-7000-8000-000000000001"
	ok := func(id, user, name, key string) []any {
		return []any{id, user, name, key, "bilateral", "reps", "bodyweight", 5, 120}
	}
	with := func(args []any, i int, v any) []any {
		args[i] = v
		return args
	}
	id := func(n int) string { return fmt.Sprintf("019a0f3f-0000-7000-8000-%012d", n) }

	t.Run("exercise_constraints_reject_bad_rows", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			args []any
			want string
		}{
			{"name_key_taken_by_the_same_user", ok(id(2), ownerID, "PULL-UP", "pull-up"), "UNIQUE"},
			{"empty_name", ok(id(3), ownerID, "", "x"), "CHECK"},
			{"name_over_80_characters", ok(id(4), ownerID, strings.Repeat("n", 81), "y"), "CHECK"},
			{"unknown_laterality", with(ok(id(5), ownerID, "Dip", "dip"), 4, "both"), "CHECK"},
			{"unknown_measure", with(ok(id(6), ownerID, "Dip", "dip"), 5, "distance"), "CHECK"},
			{"unknown_load_mode", with(ok(id(7), ownerID, "Dip", "dip"), 6, "machine"), "CHECK"},
			{"no_sets", with(ok(id(8), ownerID, "Dip", "dip"), 7, 0), "CHECK"},
			{"over_20_sets", with(ok(id(9), ownerID, "Dip", "dip"), 7, 21), "CHECK"},
			{"negative_rest", with(ok(id(10), ownerID, "Dip", "dip"), 8, -1), "CHECK"},
			{"rest_over_15_minutes", with(ok(id(11), ownerID, "Dip", "dip"), 8, 901), "CHECK"},
			{"exercise_of_unknown_user", ok(id(12), "019a0f3c-0000-7000-8000-00000000ffff", "Dip", "dip"), "FOREIGN KEY"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				db := migratedDB(t)
				mustExec(t, db, insertUser, ownerID, "owner")
				mustExec(t, db, insertExercise, ok(pullUp, ownerID, "Pull-up", "pull-up")...)
				_, err := db.Exec(insertExercise, tc.args...)
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Errorf("the schema accepted a bad exercise row (err %v), want a %s constraint failure", err, tc.want)
				}
			})
		}
	})

	t.Run("defaults_are_5_sets_and_2_minutes_rest", func(t *testing.T) {
		db := migratedDB(t)
		mustExec(t, db, insertUser, ownerID, "owner")
		mustExec(t, db, `INSERT INTO exercise (id, user_id, name, name_key, laterality, measure, load_mode, created_at_ms, updated_at_ms)
			VALUES (?, ?, 'Pull-up', 'pull-up', 'bilateral', 'reps', 'bodyweight', 1, 1)`, pullUp, ownerID)
		var sets, rest int
		if err := db.QueryRow("SELECT default_sets, default_rest_s FROM exercise").Scan(&sets, &rest); err != nil || sets != 5 || rest != 120 {
			t.Errorf("defaults are %d sets and %d s rest (err %v), want 5 and 120", sets, rest, err)
		}
	})

	t.Run("another_user_may_reuse_a_name", func(t *testing.T) {
		db := migratedDB(t)
		mustExec(t, db, insertUser, ownerID, "owner")
		mustExec(t, db, insertUser, otherID, "coach")
		mustExec(t, db, insertExercise, ok(pullUp, ownerID, "Pull-up", "pull-up")...)
		if _, err := db.Exec(insertExercise, ok(id(2), otherID, "Pull-up", "pull-up")...); err != nil {
			t.Errorf("a second user could not name an exercise like the owner's: %v; the key is unique per user only", err)
		}
	})

	t.Run("deleting_a_user_deletes_its_exercises", func(t *testing.T) {
		db := migratedDB(t)
		mustExec(t, db, insertUser, ownerID, "owner")
		mustExec(t, db, insertExercise, ok(pullUp, ownerID, "Pull-up", "pull-up")...)
		mustExec(t, db, "DELETE FROM user WHERE id = ?", ownerID)
		var n int
		if err := db.QueryRow("SELECT count(*) FROM exercise").Scan(&n); err != nil || n != 0 {
			t.Errorf("%d exercises outlived their user (err %v), want ON DELETE CASCADE to remove them", n, err)
		}
	})
}

const (
	pullUpID          = "019a0f3f-0000-7000-8000-000000000001"
	workoutID         = "019a0f40-0000-7000-8000-000000000001"
	workoutExerciseID = "019a0f41-0000-7000-8000-000000000001"
	insertWorkout     = `INSERT INTO workout (id, user_id, started_at_ms, time_zone, ended_at_ms, bodyweight_g, notes, created_at_ms, updated_at_ms)
		VALUES (?, ?, ?, 'Europe/Istanbul', ?, ?, ?, 1, 1)`
	insertWorkoutExercise = `INSERT INTO workout_exercise (id, user_id, workout_id, exercise_id, position, rest_target_s, notes, created_at_ms, updated_at_ms)
		VALUES (?, ?, ?, ?, ?, ?, ?, 1, 1)`
)

// workoutDB holds the owner's Pull-up, done in one workout.
func workoutDB(t *testing.T) *sql.DB {
	t.Helper()
	db := migratedDB(t)
	mustExec(t, db, insertUser, ownerID, "owner")
	mustExec(t, db, insertExercise, pullUpID, ownerID, "Pull-up", "pull-up", "bilateral", "reps", "bodyweight", 5, 120)
	mustExec(t, db, insertWorkout, workoutID, ownerID, 1790609400000, nil, nil, "")
	mustExec(t, db, insertWorkoutExercise, workoutExerciseID, ownerID, workoutID, pullUpID, 0, nil, "")
	return db
}

func TestWorkoutSchema(t *testing.T) {
	id := func(n int) string { return fmt.Sprintf("019a0f42-0000-7000-8000-%012d", n) }
	const started = 1790609400000

	t.Run("workout_constraints_reject_bad_rows", func(t *testing.T) {
		for _, tc := range []struct {
			name, sql string
			args      []any
			want      string
		}{
			{"ended_before_it_started", insertWorkout, []any{id(1), ownerID, started, started - 1, nil, ""}, "CHECK"},
			{"bodyweight_under_20_kg", insertWorkout, []any{id(2), ownerID, started, nil, 19999, ""}, "CHECK"},
			{"bodyweight_over_400_kg", insertWorkout, []any{id(3), ownerID, started, nil, 400001, ""}, "CHECK"},
			{"workout_notes_over_2000_characters", insertWorkout, []any{id(4), ownerID, started, nil, nil, strings.Repeat("n", 2001)}, "CHECK"},
			{"workout_of_unknown_user", insertWorkout, []any{id(5), otherID, started, nil, nil, ""}, "FOREIGN KEY"},
			{"negative_position", insertWorkoutExercise, []any{id(6), ownerID, workoutID, pullUpID, -1, nil, ""}, "CHECK"},
			{"rest_target_over_15_minutes", insertWorkoutExercise, []any{id(7), ownerID, workoutID, pullUpID, 1, 901, ""}, "CHECK"},
			{"exercise_notes_over_1000_characters", insertWorkoutExercise, []any{id(8), ownerID, workoutID, pullUpID, 1, nil, strings.Repeat("n", 1001)}, "CHECK"},
			{"unknown_workout", insertWorkoutExercise, []any{id(9), ownerID, id(99), pullUpID, 1, nil, ""}, "FOREIGN KEY"},
			{"unknown_exercise", insertWorkoutExercise, []any{id(10), ownerID, workoutID, id(98), 1, nil, ""}, "FOREIGN KEY"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				db := workoutDB(t)
				_, err := db.Exec(tc.sql, tc.args...)
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Errorf("the schema accepted a bad row (err %v), want a %s constraint failure", err, tc.want)
				}
			})
		}
	})

	t.Run("an_unfinished_workout_has_no_end_and_empty_notes", func(t *testing.T) {
		db := workoutDB(t)
		mustExec(t, db, `INSERT INTO workout (id, user_id, started_at_ms, time_zone, created_at_ms, updated_at_ms)
			VALUES (?, ?, ?, 'UTC', 1, 1)`, id(1), ownerID, started)
		var notes string
		var ended sql.NullInt64
		if err := db.QueryRow("SELECT ended_at_ms, notes FROM workout WHERE id = ?", id(1)).Scan(&ended, &notes); err != nil || ended.Valid || notes != "" {
			t.Errorf("a new workout has ended_at_ms %v and notes %q (err %v), want NULL and empty", ended, notes, err)
		}
	})

	t.Run("deleting_a_workout_deletes_its_exercises", func(t *testing.T) {
		db := workoutDB(t)
		mustExec(t, db, "DELETE FROM workout WHERE id = ?", workoutID)
		var n int
		if err := db.QueryRow("SELECT count(*) FROM workout_exercise").Scan(&n); err != nil || n != 0 {
			t.Errorf("%d workout exercises outlived their workout (err %v), want ON DELETE CASCADE to remove them", n, err)
		}
	})

	t.Run("deleting_a_user_deletes_its_workouts", func(t *testing.T) {
		db := workoutDB(t)
		mustExec(t, db, "DELETE FROM user WHERE id = ?", ownerID)
		var n int
		if err := db.QueryRow("SELECT (SELECT count(*) FROM workout) + (SELECT count(*) FROM workout_exercise)").Scan(&n); err != nil || n != 0 {
			t.Errorf("%d workout rows outlived their user (err %v), want ON DELETE CASCADE to remove them", n, err)
		}
	})
}

func mustExec(t *testing.T, db *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(query, args...); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

const insertSet = `INSERT INTO set_entry (id, user_id, workout_exercise_id, position, kind, reps, duration_ms, load_g, side, rir,
		completed_at_ms, created_at_ms, updated_at_ms) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, 1, 1)`

// TestSetSchema checks set_entry's own constraints; the rules between a set and its exercise (I-05 to I-08)
// are the service's.
func TestSetSchema(t *testing.T) {
	id := func(n int) string { return fmt.Sprintf("019a0f43-0000-7000-8000-%012d", n) }
	ok := func(n int) []any {
		return []any{id(n), ownerID, workoutExerciseID, 0, "work", 8, nil, nil, "none", nil}
	}
	with := func(args []any, i int, v any) []any {
		args[i] = v
		return args
	}

	t.Run("set_constraints_reject_bad_rows", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			args []any
			want string
		}{
			{"negative_position", with(ok(1), 3, -1), "CHECK"},
			{"unknown_kind", with(ok(2), 4, "dropset"), "CHECK"},
			{"negative_reps", with(ok(3), 5, -1), "CHECK"},
			{"reps_over_1000", with(ok(4), 5, 1001), "CHECK"},
			{"duration_over_a_day", with(ok(5), 6, 86_400_001), "CHECK"},
			{"load_over_a_tonne", with(ok(6), 7, 1_000_001), "CHECK"},
			{"unknown_side", with(ok(7), 8, "both"), "CHECK"},
			{"rir_over_10", with(ok(8), 9, 11), "CHECK"},
			{"unknown_workout_exercise", with(ok(9), 2, id(99)), "FOREIGN KEY"},
			{"set_of_unknown_user", with(ok(10), 1, otherID), "FOREIGN KEY"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				db := workoutDB(t)
				_, err := db.Exec(insertSet, tc.args...)
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Errorf("the schema accepted a bad set row (err %v), want a %s constraint failure", err, tc.want)
				}
			})
		}
	})

	t.Run("deleting_a_workout_exercise_deletes_its_sets", func(t *testing.T) {
		db := workoutDB(t)
		mustExec(t, db, insertSet, ok(1)...)
		mustExec(t, db, "DELETE FROM workout_exercise WHERE id = ?", workoutExerciseID)
		var n int
		if err := db.QueryRow("SELECT count(*) FROM set_entry").Scan(&n); err != nil || n != 0 {
			t.Errorf("%d sets outlived their workout exercise (err %v), want ON DELETE CASCADE to remove them", n, err)
		}
	})

	t.Run("deleting_a_user_deletes_its_sets", func(t *testing.T) {
		db := workoutDB(t)
		mustExec(t, db, insertSet, ok(1)...)
		mustExec(t, db, "DELETE FROM user WHERE id = ?", ownerID)
		var n int
		if err := db.QueryRow("SELECT count(*) FROM set_entry").Scan(&n); err != nil || n != 0 {
			t.Errorf("%d sets outlived their user (err %v), want ON DELETE CASCADE to remove them", n, err)
		}
	})
}
