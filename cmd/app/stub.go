//go:build !wails

package main

import (
	"fmt"
	"os"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/app"
	"github.com/rs/zerolog/log"
)

// Default build (no Wails SDK): run the same HTTP/PWA server as cmd/server so
// `go build ./...` and Linux CI succeed without native desktop/mobile headers.
// Native shells: see README and docs/architecture.md (`-tags wails`).
func main() {
	fmt.Fprintln(os.Stderr, "cmd/app: Wails tags not set; starting the embedded HTTP/PWA server.")
	fmt.Fprintln(os.Stderr, "Desktop: wails3 build  (from a Wails 3 environment) or: go build -tags wails ./cmd/app")
	fmt.Fprintln(os.Stderr, "Android: wails3 task android:build")
	fmt.Fprintln(os.Stderr, "iOS:     wails3 task ios:build")
	rt, err := app.Boot()
	if err != nil {
		log.Error().Err(err).Msg("boot failed")
		os.Exit(1)
	}
	defer rt.Close()
	if err := rt.ListenAndServe(); err != nil {
		log.Error().Err(err).Msg("server stopped")
		os.Exit(1)
	}
}
