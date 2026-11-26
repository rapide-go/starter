package public

import (
	"embed"

	"github.com/rapide-go/rapide"
)

// BuildFS embeds Vite's production build output (`public/build/*`) into the single Go binary.
//
//go:embed all:build
var BuildFS embed.FS

func init() {
	rapide.RegisterAssets(BuildFS, "build")
}
