package httpserver

import (
	"net/http"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/notes"
)

func (s *Server) handleListNotes(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	items, err := s.Notes.List(r.Context(), p.User.ID)
	if err != nil {
		mapError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"notes": items})
}

func (s *Server) handleCreateNote(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	var in notes.Input
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalid, "invalid JSON")
		return
	}
	note, created, err := s.Notes.Create(r.Context(), p.User.ID, in)
	if err != nil {
		mapError(w, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, note)
}

func (s *Server) handleGetNote(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	note, err := s.Notes.Get(r.Context(), p.User.ID, r.PathValue("id"))
	if err != nil {
		mapError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, note)
}

func (s *Server) handleUpdateNote(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	var in notes.Input
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalid, "invalid JSON")
		return
	}
	note, err := s.Notes.Update(r.Context(), p.User.ID, r.PathValue("id"), in)
	if err != nil {
		mapError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, note)
}

func (s *Server) handleDeleteNote(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	if err := s.Notes.Delete(r.Context(), p.User.ID, r.PathValue("id")); err != nil {
		mapError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
