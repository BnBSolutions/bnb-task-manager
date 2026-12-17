package api

// Admin users (the team): list, add, edit, remove.

import (
	"net/http"
	"net/mail"
	"slices"
	"strings"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/auth"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/telegram"
)

var langs = map[string]bool{"ro": true, "ru": true, "en": true}

func validateUserPatch(p store.UserPatch) error {
	if p.Name.Set && (p.Name.Value == nil || strings.TrimSpace(*p.Name.Value) == "") {
		return invalid("name_required", "name is required")
	}
	if p.Email.Set {
		if p.Email.Value == nil {
			return invalid("bad_email", "e-mail is invalid")
		}
		e := strings.TrimSpace(*p.Email.Value)
		if _, err := mail.ParseAddress(e); err != nil {
			return invalid("bad_email", "e-mail is invalid")
		}
		*p.Email.Value = e
	}
	if p.Lang.Set && (p.Lang.Value == nil || !langs[*p.Lang.Value]) {
		return invalid("bad_lang", "language must be ro, ru or en")
	}
	if p.NotifyCategories.Set {
		if p.NotifyCategories.Value == nil {
			return invalid("bad_notify_categories", "notify_categories must be a list")
		}
		seen := map[string]bool{}
		out := []string{}
		for _, c := range *p.NotifyCategories.Value {
			if !slices.Contains(telegram.Categories, c) {
				return invalid("bad_notify_categories", "unknown category "+c)
			}
			if !seen[c] {
				seen[c] = true
				out = append(out, c)
			}
		}
		*p.NotifyCategories.Value = out
	}
	return nil
}

func (s *Server) handleListUsers(w http.ResponseWriter, r *http.Request, u store.User) {
	users, err := s.store.ListUsers(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, users)
}

func (s *Server) handleCreateUser(w http.ResponseWriter, r *http.Request, _ store.User) {
	var in struct {
		Name        string `json:"name"`
		Email       string `json:"email"`
		Password    string `json:"password"`
		IsDeveloper bool   `json:"is_developer"`
		Lang        string `json:"lang"`
	}
	if err := decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.Lang == "" {
		in.Lang = "ro"
	}
	patch := store.UserPatch{Name: store.Of(in.Name), Email: store.Of(in.Email), Lang: store.Of(in.Lang)}
	if err := validateUserPatch(patch); err != nil {
		s.fail(w, r, err)
		return
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		s.fail(w, r, invalid("weak_password", "password must have at least 8 characters"))
		return
	}
	u, err := s.store.CreateUser(r.Context(), store.NewUser{
		Name: strings.TrimSpace(in.Name), Email: *patch.Email.Value, PasswordHash: hash, IsDeveloper: in.IsDeveloper, Lang: in.Lang,
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, u)
}

func (s *Server) handleUpdateUser(w http.ResponseWriter, r *http.Request, _ store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		Name        store.Opt[string] `json:"name"`
		Email       store.Opt[string] `json:"email"`
		IsDeveloper store.Opt[bool]   `json:"is_developer"`
		Lang        store.Opt[string] `json:"lang"`
		Password    string            `json:"password"`
	}
	if err := decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	patch := store.UserPatch{Name: in.Name, Email: in.Email, IsDeveloper: in.IsDeveloper, Lang: in.Lang}
	if err := validateUserPatch(patch); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.Password != "" {
		if patch.PasswordHash, err = auth.HashPassword(in.Password); err != nil {
			s.fail(w, r, invalid("weak_password", "password must have at least 8 characters"))
			return
		}
	}
	if err := s.store.UpdateUser(r.Context(), id, patch); err != nil {
		s.fail(w, r, err)
		return
	}
	u, err := s.store.UserByID(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, u)
}

func (s *Server) handleDeleteUser(w http.ResponseWriter, r *http.Request, me store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if id == me.ID {
		s.fail(w, r, invalid("cannot_delete_self", "you cannot delete your own account"))
		return
	}
	if err := s.store.DeleteUser(r.Context(), id); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
