package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// Dist is the embedded Vite build, or the placeholder from make dist-stub.
func Dist() fs.FS {
	sub, _ := fs.Sub(dist, "dist") // fails only for an invalid literal path
	return sub
}
