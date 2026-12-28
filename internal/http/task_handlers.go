package httpserver

import (
	"net/http"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/tasks"
)

func (s *Server) handleListTasks(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	items, err := s.Tasks.List(r.Context(), p.User.ID)
	if err != nil {
		mapError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tasks": items})
}

func (s *Server) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	var in tasks.Input
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalid, "invalid JSON")
		return
	}
	task, created, err := s.Tasks.Create(r.Context(), p.User.ID, in)
	if err != nil {
		mapError(w, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, task)
}

func (s *Server) handleGetTask(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	task, err := s.Tasks.Get(r.Context(), p.User.ID, r.PathValue("id"))
	if err != nil {
		mapError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func (s *Server) handleUpdateTask(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	var in tasks.Input
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalid, "invalid JSON")
		return
	}
	task, err := s.Tasks.Update(r.Context(), p.User.ID, r.PathValue("id"), in)
	if err != nil {
		mapError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func (s *Server) handleDeleteTask(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	if err := s.Tasks.Delete(r.Context(), p.User.ID, r.PathValue("id")); err != nil {
		mapError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
