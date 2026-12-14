// Package openapi embeds the document that tools/openapigen writes (make gen).
package openapi

import _ "embed"

//go:embed openapi.json
var Document []byte
