package golinks

import "embed"

// WebDist is the compiled React frontend served by the Go binary directly.
// The build pipeline populates web/dist before compiling.
//
//go:embed all:web/dist
var WebDist embed.FS
