package public

import "embed"

// BuildFS embeds Vite's production build output (`public/build/*`) into the single Go binary.
//
//go:embed all:build
var BuildFS embed.FS
