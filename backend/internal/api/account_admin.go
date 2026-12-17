package api

// Admin side of client and partner accounts: invites, access and the profile page.

import (
	"net/http"
	"strings"
	"time"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/auth"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/telegram"
)

func (s *Server) handleInviteClient(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	c, err := s.store.ClientByID(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if strings.TrimSpace(c.Email) == "" {
		s.fail(w, r, invalid("email_required", "add an e-mail first: it is the login"))
		return
	}
	if taken, err := s.store.EmailTaken(r.Context(), c.Email, c.ID); err != nil || taken {
		if err == nil {
			err = invalid("email_taken", "this e-mail already logs in to another account")
		}
		s.fail(w, r, err)
		return
	}
	token := auth.RandomToken(24)
	expires := time.Now().Add(inviteLifetime)
	if err := s.store.CreateInvite(r.Context(), id, auth.HashToken(token), expires); err != nil {
		s.fail(w, r, err)
		return
	}
	s.notify.Activity(u, telegram.CatClients, "account_invited", c.Name)
	writeJSON(w, http.StatusOK, map[string]any{"url": s.cfg.PublicURL + "/invite/" + token, "expires_at": expires})
}

func (s *Server) handleUpdateAccountAccess(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		Access *string `json:"access"`
		Active *bool   `json:"active"`
	}
	if err := decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.Access != nil {
		if err := checkEnum("access", store.Of(*in.Access), accessLevels); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	if err := s.store.SetAccountAccess(r.Context(), id, in.Access, in.Active); err != nil {
		s.fail(w, r, err)
		return
	}
	s.handleGetClient(w, r, u)
}

// ClientProfile is everything the admin profile page shows.
type ClientProfile struct {
	Client    store.Client          `json:"client"`
	Projects  []store.Project       `json:"projects"`
	Payments  []store.ClientPayment `json:"payments"`
	Deals     []store.Deal          `json:"deals"`
	Referrals []store.Client        `json:"referrals"`
	Messages  []store.Message       `json:"messages"`
	Files     []store.File          `json:"files"`
}

func (s *Server) handleClientProfile(w http.ResponseWriter, r *http.Request, _ store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	ctx, today := r.Context(), s.today()
	var p ClientProfile
	if p.Client, err = s.store.ClientByID(ctx, id); err != nil {
		s.fail(w, r, err)
		return
	}
	all, err := s.store.ListProjects(ctx, today, "")
	if err == nil {
		p.Projects = []store.Project{}
		for _, x := range all {
			if x.ClientID != nil && *x.ClientID == id {
				p.Projects = append(p.Projects, x)
			}
		}
		p.Payments, err = s.store.ClientPayments(ctx, id)
	}
	if err == nil {
		p.Deals, err = s.store.ListDeals(ctx, store.DealFilter{PartnerID: id})
	}
	if err == nil {
		p.Referrals, err = s.store.ReferredClients(ctx, id)
	}
	if err == nil {
		p.Messages, err = s.store.ClientMessages(ctx, id, 50)
	}
	if err == nil {
		p.Files, err = s.store.ClientFiles(ctx, id)
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}
