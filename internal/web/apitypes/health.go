// Package apitypes holds the request and response shapes of 04-api.md, "Shapes".
package apitypes

// Health is the body of GET {base}healthz.
type Health struct {
	Status        string `json:"status" example:"ok"`
	Version       string `json:"version" example:"0.1.0"`
	SchemaVersion int    `json:"schema_version" example:"1"`
	Database      string `json:"database" example:"ok"`
}
