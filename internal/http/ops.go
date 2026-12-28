package httpserver

import (
	"net/http"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if err := s.Store.Ping(r.Context()); err != nil {
		s.Log.Error().Err(err).Msg("health ping failed")
		writeError(w, http.StatusServiceUnavailable, codeInternal, "database unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleVersion(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"name":    "alexandria-model-mobile",
		"version": s.Cfg.Version,
	})
}

func (s *Server) handleCapabilities(w http.ResponseWriter, r *http.Request) {
	p, authed := PrincipalFrom(r.Context())
	role := ""
	if authed {
		role = p.Role
	}
	writeJSON(w, http.StatusOK, capabilitiesDoc(authed, role))
}

func capabilitiesDoc(authed bool, role string) map[string]any {
	user := authed && role == store.RoleUser
	agent := authed && role == store.RoleAgent
	domain := authed
	return map[string]any{
		"authenticated": authed,
		"role":          role,
		"auth": map[string]any{
			"cookie":  "HTTP-only session cookie for human users",
			"bearer":  "SHA-256 hashed API keys for agent role",
			"methods": []string{"magic_code", "api_key"},
		},
		"roles": map[string]any{
			store.RoleUser: map[string]any{
				"tasks":    true,
				"notes":    true,
				"api_keys": true,
			},
			store.RoleAgent: map[string]any{
				"tasks":    true,
				"notes":    true,
				"api_keys": false,
			},
		},
		"capabilities": map[string]any{
			"tasks":    domain,
			"notes":    domain,
			"api_keys": user,
			"agent":    agent,
		},
		"discovery": []string{"/healthz", "/version", "/api/openapi.json", "/api/capabilities"},
	}
}

func (s *Server) handleOpenAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(openapiJSON)
}
