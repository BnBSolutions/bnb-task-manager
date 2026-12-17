package api

// Admin login, logout, the current user and their settings (language, notification categories).
// A login with a client or partner email is passed on to the account login.

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/auth"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
)

const (
	sessionCookie   = "bnb_session"
	sessionLifetime = 30 * 24 * time.Hour
)

type ctxKey int

const tokenKey ctxKey = 1

func (s *Server) requireUser(h func(http.ResponseWriter, *http.Request, store.User)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(sessionCookie)
		if err != nil || c.Value == "" {
			writeError(w, http.StatusUnauthorized, "unauthorized", "login required")
			return
		}
		hash := auth.HashToken(c.Value)
		u, err := s.store.SessionUser(r.Context(), hash)
		if errors.Is(err, store.ErrNotFound) {
			s.clearCookie(w)
			writeError(w, http.StatusUnauthorized, "unauthorized", "login required")
			return
		}
		if err != nil {
			s.fail(w, r, err)
			return
		}
		h(w, r.WithContext(context.WithValue(r.Context(), tokenKey, hash)), u)
	})
}

func (s *Server) setCookie(w http.ResponseWriter, token string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		Secure:   s.cfg.SecureCookies(),
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: s.cfg.SecureCookies(), SameSite: http.SameSiteLaxMode})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if !s.login.Allow(s.clientIP(r)) {
		writeError(w, http.StatusTooManyRequests, "too_many_attempts", "too many login attempts, try again later")
		return
	}
	u, err := s.store.UserByEmail(r.Context(), strings.TrimSpace(in.Email))
	if errors.Is(err, store.ErrNotFound) {
		s.accountLogin(w, r, strings.TrimSpace(in.Email), in.Password)
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !auth.CheckPassword(u.PasswordHash, in.Password) {
		writeError(w, http.StatusUnauthorized, "bad_credentials", "wrong e-mail or password")
		return
	}
	token := auth.RandomToken(32)
	expires := time.Now().Add(sessionLifetime)
	if err := s.store.CreateSession(r.Context(), auth.HashToken(token), u.ID, expires); err != nil {
		s.fail(w, r, err)
		return
	}
	s.setCookie(w, token, expires)
	writeJSON(w, http.StatusOK, u)
}

// accountLogin logs in a client or partner; the answer says so with "account": true.
func (s *Server) accountLogin(w http.ResponseWriter, r *http.Request, email, password string) {
	c, hash, err := s.store.AccountByEmail(r.Context(), email)
	if errors.Is(err, store.ErrNotFound) {
		auth.BurnTime()
		writeError(w, http.StatusUnauthorized, "bad_credentials", "wrong e-mail or password")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !auth.CheckPassword(hash, password) {
		writeError(w, http.StatusUnauthorized, "bad_credentials", "wrong e-mail or password")
		return
	}
	if err := s.startAccountSession(w, r, c); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"account": true, "name": c.Name})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil && c.Value != "" {
		if err := s.store.DeleteSession(r.Context(), auth.HashToken(c.Value)); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	s.clearCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request, u store.User) {
	writeJSON(w, http.StatusOK, u)
}

func (s *Server) handleUpdateMe(w http.ResponseWriter, r *http.Request, u store.User) {
	var in struct {
		Name             store.Opt[string]   `json:"name"`
		Email            store.Opt[string]   `json:"email"`
		Lang             store.Opt[string]   `json:"lang"`
		IsDeveloper      store.Opt[bool]     `json:"is_developer"`
		NotifyCategories store.Opt[[]string] `json:"notify_categories"`
		NotifyOwn        store.Opt[bool]     `json:"notify_own"`
		CurrentPassword  string              `json:"current_password"`
		NewPassword      string              `json:"new_password"`
	}
	if err := decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	patch := store.UserPatch{Name: in.Name, Email: in.Email, Lang: in.Lang, IsDeveloper: in.IsDeveloper,
		NotifyCategories: in.NotifyCategories, NotifyOwn: in.NotifyOwn}
	if err := validateUserPatch(patch); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.NewPassword != "" {
		if !auth.CheckPassword(u.PasswordHash, in.CurrentPassword) {
			s.fail(w, r, invalid("bad_current_password", "current password is wrong"))
			return
		}
		hash, err := auth.HashPassword(in.NewPassword)
		if err != nil {
			s.fail(w, r, invalid("weak_password", "password must have at least 8 characters"))
			return
		}
		patch.PasswordHash = hash
	}
	if err := s.store.UpdateUser(r.Context(), u.ID, patch); err != nil {
		s.fail(w, r, err)
		return
	}
	if patch.PasswordHash != "" {
		// Changing the password signs out every other device.
		token, _ := r.Context().Value(tokenKey).([]byte)
		if err := s.store.DeleteUserSessions(r.Context(), u.ID, token); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	updated, err := s.store.UserByID(r.Context(), u.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request, u store.User) {
	writeJSON(w, http.StatusOK, map[string]any{
		"day_capacity_minutes": s.cfg.DayCapacityMinutes,
		"timezone":             s.cfg.Location.String(),
		"today":                s.today(),
		"telegram_enabled":     s.notify.Enabled(),
		"telegram_bot":         s.notify.BotUsername(),
		"public_url":           s.cfg.PublicURL,
		"stages":               store.Stages,
	})
}
