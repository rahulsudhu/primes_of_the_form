// Package ui embeds the built web frontend (Vite output) so the server
// ships as a single binary. Run `make ui` to populate dist/; without it the
// server still works and the API is fully usable, but / serves a hint page.
package ui

import "embed"

// Dist holds the frontend build output. The all: prefix keeps the committed
// dist/.gitkeep placeholder valid so `go build ./...` works before the
// frontend has ever been built.
//
//go:embed all:dist
var Dist embed.FS
