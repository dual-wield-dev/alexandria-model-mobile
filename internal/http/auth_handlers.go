package httpserver

import (
	"net/http"
	"time"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/auth"
)

type emailBody struct {
	Email string `json:"email"`
}

type verifyBody struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

type keyBody struct {
	Name string `json:"name"`
}

func (s *Server) handleRequestCode(w http.ResponseWriter, r *http.Request) {
	var body emailBody
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalid, "invalid JSON")
		return
	}
	if err := s.Auth.RequestCode(r.Context(), body.Email); err != nil {
		if err != auth.ErrInvalidEmail && err != auth.ErrCooldown && err != auth.ErrLocked {
			s.Log.Error().Err(err).Msg("request code")
		}
		mapError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "cooldown_seconds": 30})
}

func (s *Server) handleVerify(w http.ResponseWriter, r *http.Request) {
	var body verifyBody
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalid, "invalid JSON")
		return
	}
	user, sess, token, err := s.Auth.VerifyCode(r.Context(), body.Email, body.Code)
	if err != nil {
		mapError(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     auth.CookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   s.cookieSecure(r),
		SameSite: http.SameSiteLaxMode,
		Expires:  sess.ExpiresAt,
		MaxAge:   int(time.Until(sess.ExpiresAt).Seconds()),
	})
	writeJSON(w, http.StatusOK, map[string]any{"user": user})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	if err := s.Auth.Logout(r.Context(), p.SessionID); err != nil {
		mapError(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     auth.CookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   s.cookieSecure(r),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{
		"user": p.User,
		"role": p.Role,
	})
}

func (s *Server) handleListKeys(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	keys, err := s.Auth.ListAPIKeys(r.Context(), p.User.ID)
	if err != nil {
		mapError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"keys": keys})
}

func (s *Server) handleCreateKey(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	var body keyBody
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalid, "invalid JSON")
		return
	}
	created, err := s.Auth.CreateAPIKey(r.Context(), p.User.ID, body.Name)
	if err != nil {
		mapError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) handleRevokeKey(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	if err := s.Auth.RevokeAPIKey(r.Context(), p.User.ID, r.PathValue("id")); err != nil {
		mapError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) cookieSecure(r *http.Request) bool {
	if s.Cfg.CookieSecure {
		return true
	}
	return r.Header.Get("X-Forwarded-Proto") == "https"
}
