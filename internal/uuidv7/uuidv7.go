// Package uuidv7 makes the server's time-ordered ids (01-domain-model.md, "Conventions"; ADR-0008).
package uuidv7

import "github.com/google/uuid"

// New returns a UUIDv7 in canonical lower-case form.
func New() string {
	return uuid.Must(uuid.NewV7()).String()
}
