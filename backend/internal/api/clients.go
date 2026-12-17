package api

// Clients and partners records: list with balances, one record, create, edit, delete.

import (
	"context"
	"net/http"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/telegram"
)

// validateClient checks the client fields; id is 0 when creating.
func (s *Server) validateClient(ctx context.Context, in store.ClientInput, id int64) error {
	if err := firstErr(
		checkRequired("name", in.Name, id == 0),
		checkEnum("kind", in.Kind, clientKinds),
	); err != nil {
		return err
	}
	// null partner_type is fine: the form sends it for clients.
	if in.PartnerType.Value != nil {
		if err := checkEnum("partner_type", in.PartnerType, partnerTypes); err != nil {
			return err
		}
	}
	if in.ReferredBy.Set && in.ReferredBy.Value != nil {
		ref := *in.ReferredBy.Value
		if ref == id {
			return invalid("bad_referred_by", "a client cannot refer itself")
		}
		p, err := s.store.ClientByID(ctx, ref)
		if err != nil || p.Kind != "partner" {
			return invalid("bad_referred_by", "referred_by must be a partner")
		}
	}
	return nil
}

func (s *Server) handleListClients(w http.ResponseWriter, r *http.Request, u store.User) {
	out, err := s.store.ListClients(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleGetClient(w http.ResponseWriter, r *http.Request, u store.User) {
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
	writeJSON(w, http.StatusOK, c)
}

func (s *Server) handleCreateClient(w http.ResponseWriter, r *http.Request, u store.User) {
	var in store.ClientInput
	if err := decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.validateClient(r.Context(), in, 0); err != nil {
		s.fail(w, r, err)
		return
	}
	c, err := s.store.CreateClient(r.Context(), in)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.notify.Activity(u, telegram.CatClients, "client_created", telegram.Word(c.Kind), c.Name)
	writeJSON(w, http.StatusCreated, c)
}

func (s *Server) handleUpdateClient(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in store.ClientInput
	if err := decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.validateClient(r.Context(), in, id); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.store.UpdateClient(r.Context(), id, in); err != nil {
		s.fail(w, r, err)
		return
	}
	if c, err := s.store.ClientByID(r.Context(), id); err == nil {
		s.notify.Activity(u, telegram.CatClients, "client_edited", c.Name)
	}
	s.handleGetClient(w, r, store.User{})
}

func (s *Server) handleDeleteClient(w http.ResponseWriter, r *http.Request, u store.User) {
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
	if err := s.store.DeleteClient(r.Context(), id); err != nil {
		s.fail(w, r, err)
		return
	}
	s.notify.Activity(u, telegram.CatClients, "client_deleted", c.Name)
	w.WriteHeader(http.StatusNoContent)
}
