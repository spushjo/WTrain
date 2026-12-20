// Package migrations lists every schema migration of the binary (ADR-0004).
package migrations

import "github.com/spushjo/wtrain/internal/database"

// All returns the migrations; each NNNN_name.go file adds its entry here.
func All() []database.Migration {
	return []database.Migration{Init, APIToken, Exercise, Workout, SetEntry, UserAccent}
}

// Latest is the schema version the binary migrates to.
func Latest() int {
	latest := 0
	for _, m := range All() {
		latest = max(latest, m.Version)
	}
	return latest
}
