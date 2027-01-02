package web

import "embed"

// Static holds the embedded public assets served under /static.
//
//go:embed static
var Static embed.FS
