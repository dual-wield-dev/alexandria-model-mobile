package httpserver

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/auth"
	"github.com/dual-wield-dev/alexandria-model-mobile/internal/notes"
	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store"
	"github.com/dual-wield-dev/alexandria-model-mobile/internal/tasks"
)

const (
	codeInvalid      = "invalid_request"
	codeUnauthorized = "unauthorized"
	codeForbidden    = "forbidden"
	codeNotFound     = "not_found"
	codeConflict     = "conflict"
	codeCooldown     = "cooldown"
	codeLocked       = "locked"
	codeInternal     = "internal"
)

type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorBody{Error: errorDetail{Code: code, Message: message}})
}

func mapError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, auth.ErrInvalidEmail), errors.Is(err, auth.ErrInvalidCode), errors.Is(err, auth.ErrInvalidKeyName),
		errors.Is(err, tasks.ErrValidation), errors.Is(err, notes.ErrValidation):
		writeError(w, http.StatusBadRequest, codeInvalid, err.Error())
	case errors.Is(err, auth.ErrUnauthorized):
		writeError(w, http.StatusUnauthorized, codeUnauthorized, "authentication required")
	case errors.Is(err, auth.ErrForbidden):
		writeError(w, http.StatusForbidden, codeForbidden, "insufficient role")
	case errors.Is(err, auth.ErrCooldown):
		writeError(w, http.StatusTooManyRequests, codeCooldown, "wait 30 seconds before requesting another code")
	case errors.Is(err, auth.ErrLocked):
		writeError(w, http.StatusTooManyRequests, codeLocked, "too many attempts; try again later")
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, codeNotFound, "not found")
	case errors.Is(err, store.ErrConflict):
		writeError(w, http.StatusConflict, codeConflict, "conflict")
	default:
		writeError(w, http.StatusInternalServerError, codeInternal, "internal error")
	}
}

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}
