package main

import (
	"os"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/app"
	"github.com/rs/zerolog/log"
)

// version is overridden at link time: -ldflags "-X main.version=..."
var version = "0.1.0"

func main() {
	if os.Getenv("APP_VERSION") == "" && version != "" {
		_ = os.Setenv("APP_VERSION", version)
	}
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
