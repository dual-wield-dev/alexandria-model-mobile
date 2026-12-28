package frontend

import "embed"

// Dist holds the compiled PWA assets produced by `make frontend`.
// cmd/server embeds this filesystem directly into the Go binary.
//
//go:embed all:dist
var Dist embed.FS
