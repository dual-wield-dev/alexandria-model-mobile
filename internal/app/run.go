package app

import (
	"fmt"
	"io/fs"
	"net/http"
	"time"

	"github.com/dual-wield-dev/alexandria-model-mobile/frontend"
	"github.com/dual-wield-dev/alexandria-model-mobile/internal/auth"
	"github.com/dual-wield-dev/alexandria-model-mobile/internal/config"
	"github.com/dual-wield-dev/alexandria-model-mobile/internal/email"
	httpserver "github.com/dual-wield-dev/alexandria-model-mobile/internal/http"
	"github.com/dual-wield-dev/alexandria-model-mobile/internal/notes"
	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store"
	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store/postgres"
	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store/sqlite"
	"github.com/dual-wield-dev/alexandria-model-mobile/internal/tasks"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// Runtime is a fully wired process: config, store, services, and HTTP handler.
type Runtime struct {
	Cfg     config.Config
	Store   store.Store
	Handler http.Handler
	Log     zerolog.Logger
}

// Boot loads config, opens the selected database, and returns a Runtime.
func Boot() (*Runtime, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	logger := zerolog.New(zerolog.NewConsoleWriter()).With().Timestamp().Logger()
	if cfg.AuthPepper == "dev-pepper-change-me" {
		logger.Warn().Msg("AUTH_PEPPER is using the development default; set AUTH_PEPPER or SECRETS_DIR in production")
	}

	st, err := openStore(cfg)
	if err != nil {
		return nil, err
	}

	mail := &email.LogSender{Log: logger}
	authSvc := &auth.Service{
		Store:      st,
		Mail:       mail,
		Pepper:     cfg.AuthPepper,
		SessionTTL: cfg.SessionTTL,
		CodeTTL:    cfg.CodeTTL,
		Log:        logger,
	}
	taskSvc := &tasks.Service{Store: st, Log: logger}
	noteSvc := &notes.Service{Store: st, Log: logger}

	assets, err := fs.Sub(frontend.Dist, "dist")
	if err != nil {
		_ = st.Close()
		return nil, fmt.Errorf("frontend assets: %w", err)
	}
	srv := httpserver.New(cfg, st, authSvc, taskSvc, noteSvc, assets)
	return &Runtime{Cfg: cfg, Store: st, Handler: srv.Handler(), Log: logger}, nil
}

func openStore(cfg config.Config) (store.Store, error) {
	switch cfg.DBDriver {
	case config.DriverPostgres:
		return postgres.Open(cfg.PostgresDSN)
	default:
		return sqlite.Open(cfg.SQLitePath)
	}
}

// ListenAndServe starts the HTTP server on cfg.Port.
func (rt *Runtime) ListenAndServe() error {
	addr := ":" + rt.Cfg.Port
	rt.Log.Info().Str("addr", addr).Str("driver", rt.Cfg.DBDriver).Msg("listening")
	server := &http.Server{
		Addr:              addr,
		Handler:           rt.Handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
	return server.ListenAndServe()
}

// Close releases the store.
func (rt *Runtime) Close() error {
	if rt.Store != nil {
		return rt.Store.Close()
	}
	return nil
}

func init() {
	log.Logger = zerolog.New(zerolog.NewConsoleWriter()).With().Timestamp().Logger()
}
