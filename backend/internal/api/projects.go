package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/auth"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/telegram"
)

// ---- clients ----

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

// ---- projects ----

func (s *Server) handleListProjects(w http.ResponseWriter, r *http.Request, u store.User) {
	out, err := s.store.ListProjects(r.Context(), s.today(), r.URL.Query().Get("status"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// ProjectDetail is everything the project page shows.
type ProjectDetail struct {
	Project  store.Project         `json:"project"`
	Tasks    []store.Task          `json:"tasks"`
	Payments []store.Payment       `json:"payments"`
	Charges  []store.MonthlyCharge `json:"charges"`
	Months   []store.ChargeMonth   `json:"months"`
	Deals    []store.Deal          `json:"deals"`
	Shares   []store.ShareLink     `json:"shares"`
	Files    []store.File          `json:"files"`
	Messages []store.Message       `json:"messages"`
}

func (s *Server) handleGetProject(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	ctx, today := r.Context(), s.today()
	var d ProjectDetail
	if d.Project, err = s.store.ProjectByID(ctx, today, id); err != nil {
		s.fail(w, r, err)
		return
	}
	if d.Tasks, err = s.store.ListTasks(ctx, today, store.TaskFilter{ProjectID: id}); err == nil {
		if d.Payments, err = s.store.ListPayments(ctx, id); err == nil {
			d.Charges, err = s.store.ListCharges(ctx, id)
		}
		if err == nil {
			d.Months, err = s.store.ChargeMonths(ctx, today, id)
		}
		if err == nil {
			d.Deals, err = s.store.ListDeals(ctx, store.DealFilter{ProjectID: id})
		}
		if err == nil {
			if d.Shares, err = s.store.ListShareLinks(ctx, id); err == nil {
				if d.Files, err = s.store.ProjectFiles(ctx, id); err == nil {
					d.Messages, err = s.store.ProjectMessages(ctx, id)
				}
			}
		}
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (s *Server) handleCreateProject(w http.ResponseWriter, r *http.Request, u store.User) {
	var in store.ProjectInput
	if err := decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := validateProject(in, true); err != nil {
		s.fail(w, r, err)
		return
	}
	id, err := s.store.CreateProject(r.Context(), in)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	p, err := s.store.ProjectByID(r.Context(), s.today(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.notify.Activity(u, telegram.CatProjects, "project_created", p.Name)
	writeJSON(w, http.StatusCreated, p)
}

func (s *Server) handleUpdateProject(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in store.ProjectInput
	if err := decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := validateProject(in, false); err != nil {
		s.fail(w, r, err)
		return
	}
	before, err := s.store.ProjectByID(r.Context(), s.today(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.store.UpdateProject(r.Context(), id, in); err != nil {
		s.fail(w, r, err)
		return
	}
	p, err := s.store.ProjectByID(r.Context(), s.today(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if p.Stage != before.Stage {
		s.notify.StageChanged(p.ID, p.Name, p.Stage)
		s.notify.Activity(u, telegram.CatProjects, "project_stage", p.Name, telegram.Stage(p.Stage))
	}
	if p.Status != before.Status {
		s.notify.Activity(u, telegram.CatProjects, "project_status", p.Name, telegram.Word(p.Status))
	}
	if in.ClientID.Set || in.Name.Set || in.Kinds.Set || in.OwnProduct.Set || in.Country.Set || in.Description.Set ||
		in.Deadline.Set || in.PriceCents.Set || in.Currency.Set || in.PaymentDue.Set {
		if projectChanged(before, p) {
			s.notify.Activity(u, telegram.CatProjects, "project_edited", p.Name)
		}
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) handleDeleteProject(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	pn, err := s.store.ProjectName(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.store.DeleteProject(r.Context(), id); err != nil {
		s.fail(w, r, err)
		return
	}
	s.notify.Activity(u, telegram.CatProjects, "project_deleted", pn.ProjectName)
	w.WriteHeader(http.StatusNoContent)
}

// ---- payments ----

func (s *Server) handleCreatePayment(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		Kind        string `json:"kind"`
		AmountCents int64  `json:"amount_cents"`
		PaidOn      string `json:"paid_on"`
		Note        string `json:"note"`
	}
	if err := decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.Kind == "" {
		in.Kind = "payment"
	}
	if in.PaidOn == "" {
		in.PaidOn = s.today()
	}
	if in.Kind != "advance" && in.Kind != "payment" {
		s.fail(w, r, invalid("bad_kind", "kind must be advance or payment"))
		return
	}
	if in.AmountCents <= 0 {
		s.fail(w, r, invalid("bad_amount", "amount must be positive"))
		return
	}
	if _, err := time.Parse(time.DateOnly, in.PaidOn); err != nil {
		s.fail(w, r, invalid("bad_date", "paid_on must be a date"))
		return
	}
	p, err := s.store.CreatePayment(r.Context(), store.Payment{
		ProjectID: id, Kind: in.Kind, AmountCents: in.AmountCents, PaidOn: in.PaidOn, Note: strings.TrimSpace(in.Note),
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if pn, err := s.store.ProjectName(r.Context(), id); err == nil {
		s.notify.Activity(u, telegram.CatMoney, "payment_added", pn.ProjectName, money(p.AmountCents, pn.Currency), telegram.Date(p.PaidOn))
	}
	writeJSON(w, http.StatusCreated, p)
}

func (s *Server) handleDeletePayment(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	pay, err := s.store.PaymentSubject(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.store.DeletePayment(r.Context(), id); err != nil {
		s.fail(w, r, err)
		return
	}
	s.notify.Activity(u, telegram.CatMoney, "payment_deleted", pay.ProjectName, money(pay.AmountCents, pay.Currency))
	w.WriteHeader(http.StatusNoContent)
}

// ---- share links ----

func (s *Server) handleCreateShare(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		Access   string `json:"access"`
		Label    string `json:"label"`
		ClientID *int64 `json:"client_id"`
	}
	if err := decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.Access != "propose" && in.Access != "view" {
		s.fail(w, r, invalid("bad_access", "access must be propose or view"))
		return
	}
	if in.ClientID == nil {
		p, err := s.store.ProjectByID(r.Context(), s.today(), id)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		in.ClientID = p.ClientID
	}
	if _, err := s.store.CreateShareLink(r.Context(), store.ShareLink{
		ProjectID: id, ClientID: in.ClientID, Token: auth.RandomToken(24), Access: in.Access, Label: strings.TrimSpace(in.Label),
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	links, err := s.store.ListShareLinks(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if pn, err := s.store.ProjectName(r.Context(), id); err == nil {
		s.notify.Activity(u, telegram.CatProjects, "share_created", pn.ProjectName)
	}
	writeJSON(w, http.StatusCreated, links)
}

func (s *Server) handleRevokeShare(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	sh, err := s.store.ShareSubject(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.store.RevokeShareLink(r.Context(), id); err != nil {
		s.fail(w, r, err)
		return
	}
	s.notify.Activity(u, telegram.CatProjects, "share_revoked", sh.ProjectName)
	w.WriteHeader(http.StatusNoContent)
}
