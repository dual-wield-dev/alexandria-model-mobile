package httpserver

import (
	"io/fs"
	"net/http"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/auth"
	"github.com/dual-wield-dev/alexandria-model-mobile/internal/config"
	"github.com/dual-wield-dev/alexandria-model-mobile/internal/notes"
	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store"
	"github.com/dual-wield-dev/alexandria-model-mobile/internal/tasks"
	"github.com/rs/zerolog"
)

// Server is the Layer 1 HTTP transport. Handlers decode/encode JSON and
// delegate all business rules to Layer 2 services.
type Server struct {
	Cfg    config.Config
	Store  store.Store
	Auth   *auth.Service
	Tasks  *tasks.Service
	Notes  *notes.Service
	Assets fs.FS
	Log    zerolog.Logger
}

// Handler returns the fully wired HTTP handler.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /version", s.handleVersion)
	mux.HandleFunc("GET /api/openapi.json", s.handleOpenAPI)
	mux.HandleFunc("GET /api/capabilities", s.handleCapabilities)

	mux.HandleFunc("POST /api/auth/request-code", s.handleRequestCode)
	mux.HandleFunc("POST /api/auth/verify", s.handleVerify)
	mux.HandleFunc("POST /api/auth/logout", s.requireAuth(s.handleLogout))
	mux.HandleFunc("GET /api/auth/me", s.requireAuth(s.handleMe))
	mux.HandleFunc("GET /api/auth/keys", s.requireUserRole(s.handleListKeys))
	mux.HandleFunc("POST /api/auth/keys", s.requireUserRole(s.handleCreateKey))
	mux.HandleFunc("DELETE /api/auth/keys/{id}", s.requireUserRole(s.handleRevokeKey))

	mux.HandleFunc("GET /api/tasks", s.requireAuth(s.handleListTasks))
	mux.HandleFunc("POST /api/tasks", s.requireAuth(s.handleCreateTask))
	mux.HandleFunc("GET /api/tasks/{id}", s.requireAuth(s.handleGetTask))
	mux.HandleFunc("PATCH /api/tasks/{id}", s.requireAuth(s.handleUpdateTask))
	mux.HandleFunc("DELETE /api/tasks/{id}", s.requireAuth(s.handleDeleteTask))

	mux.HandleFunc("GET /api/notes", s.requireAuth(s.handleListNotes))
	mux.HandleFunc("POST /api/notes", s.requireAuth(s.handleCreateNote))
	mux.HandleFunc("GET /api/notes/{id}", s.requireAuth(s.handleGetNote))
	mux.HandleFunc("PATCH /api/notes/{id}", s.requireAuth(s.handleUpdateNote))
	mux.HandleFunc("DELETE /api/notes/{id}", s.requireAuth(s.handleDeleteNote))

	mux.Handle("/", s.spaHandler())
	return s.logRequests(s.withPrincipal(mux))
}

// New constructs a Server with default structured logging from cfg.
func New(cfg config.Config, st store.Store, authSvc *auth.Service, taskSvc *tasks.Service, noteSvc *notes.Service, assets fs.FS) *Server {
	return &Server{
		Cfg:    cfg,
		Store:  st,
		Auth:   authSvc,
		Tasks:  taskSvc,
		Notes:  noteSvc,
		Assets: assets,
		Log:    newLogger(cfg.LogLevel),
	}
}
