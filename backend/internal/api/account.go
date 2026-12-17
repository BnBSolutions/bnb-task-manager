package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/auth"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/telegram"
)

// Clients and partners log in to their own account. It has its own cookie
// and its own endpoints under /api/account; admin endpoints never accept it.

const (
	accountCookie  = "bnb_account"
	inviteLifetime = 7 * 24 * time.Hour
)

var accessLevels = []string{"propose", "view"}

// AccountTask is the part of a task a client or partner may see.
type AccountTask struct {
	ID              int64   `json:"id"`
	Title           string  `json:"title"`
	Description     string  `json:"description"`
	Stage           string  `json:"stage"`
	Status          string  `json:"status"`
	EstimateMinutes int     `json:"estimate_minutes"`
	PlannedDate     *string `json:"planned_date"`
	Mine            bool    `json:"mine"`
}

// AccountMessage is a conversation entry as the account sees it.
type AccountMessage struct {
	ID         int64     `json:"id"`
	AuthorName string    `json:"author_name"`
	FromClient bool      `json:"from_client"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"created_at"`
}

// AccountMe is the account's own profile.
type AccountMe struct {
	ID              int64   `json:"id"`
	Kind            string  `json:"kind"`
	PartnerType     *string `json:"partner_type"`
	Name            string  `json:"name"`
	Company         string  `json:"company"`
	Country         string  `json:"country"`
	Email           string  `json:"email"`
	Phone           string  `json:"phone"`
	Access          string  `json:"access"`
	TelegramAllowed bool    `json:"telegram_allowed"`
	TelegramLinked  bool    `json:"telegram_linked"`
}

func accountMe(c store.Client, telegramOn bool) AccountMe {
	return AccountMe{ID: c.ID, Kind: c.Kind, PartnerType: c.PartnerType, Name: c.Name, Company: c.Company,
		Country: c.Country, Email: c.Email, Phone: c.Phone, Access: c.Access,
		TelegramAllowed: c.TelegramAllowed && telegramOn, TelegramLinked: c.TelegramLinked}
}

// AccountProject is a project as the account sees it. Own is false for a
// project of a client the partner brought: progress only, no money.
type AccountProject struct {
	ID             int64    `json:"id"`
	Name           string   `json:"name"`
	ClientName     *string  `json:"client_name"`
	Kinds          []string `json:"kinds"`
	OwnProduct     bool     `json:"own_product"`
	Own            bool     `json:"own"`
	Stage          string   `json:"stage"`
	Status         string   `json:"status"`
	Deadline       *string  `json:"deadline"`
	Progress       int      `json:"progress"`
	TasksTotal     int      `json:"tasks_total"`
	TasksDone      int      `json:"tasks_done"`
	Currency       string   `json:"currency"`
	PriceCents     int64    `json:"price_cents"`
	MonthlyCents   int64    `json:"monthly_cents"`
	BilledCents    int64    `json:"billed_cents"`
	PaidCents      int64    `json:"paid_cents"`
	RemainingCents int64    `json:"remaining_cents"`
	NextDue        *string  `json:"next_due"`
	Overdue        bool     `json:"overdue"`
}

func accountProject(p store.Project, own bool) AccountProject {
	out := AccountProject{ID: p.ID, Name: p.Name, ClientName: p.ClientName, Kinds: p.Kinds, OwnProduct: p.OwnProduct, Own: own,
		Stage: p.Stage, Status: p.Status, Deadline: p.Deadline, Progress: p.Progress, TasksTotal: p.TasksTotal,
		TasksDone: p.TasksDone, Currency: p.Currency}
	if own {
		out.PriceCents, out.MonthlyCents, out.BilledCents = p.PriceCents, p.MonthlyCents, p.BilledCents
		out.PaidCents, out.RemainingCents, out.NextDue, out.Overdue = p.PaidCents, p.RemainingCents, p.NextDue, p.Overdue
	}
	return out
}

// AccountOverview is the account's home page.
type AccountOverview struct {
	Me        AccountMe        `json:"me"`
	Projects  []AccountProject `json:"projects"`
	Deals     []store.Deal     `json:"deals"`     // partner: what we owe each other
	Referrals []string         `json:"referrals"` // partner: clients they brought
}

// AccountProjectDetail is one project as the account sees it.
type AccountProjectDetail struct {
	Project  AccountProject      `json:"project"`
	Stages   []string            `json:"stages"`
	Tasks    []AccountTask       `json:"tasks"`
	Messages []AccountMessage    `json:"messages"`
	Files    []store.File        `json:"files"`
	Payments []store.Payment     `json:"payments"`
	Months   []store.ChargeMonth `json:"months"`
	Deals    []store.Deal        `json:"deals"`
}

// ---- admin side: invites and access ----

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

// ---- account side ----

func (s *Server) requireAccount(h func(http.ResponseWriter, *http.Request, store.Client)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(accountCookie)
		if err != nil || c.Value == "" {
			writeError(w, http.StatusUnauthorized, "unauthorized", "login required")
			return
		}
		hash := auth.HashToken(c.Value)
		cl, err := s.store.SessionClient(r.Context(), hash)
		if errors.Is(err, store.ErrNotFound) {
			s.clearNamedCookie(w, accountCookie)
			writeError(w, http.StatusUnauthorized, "unauthorized", "login required")
			return
		}
		if err != nil {
			s.fail(w, r, err)
			return
		}
		if r.Method != http.MethodGet && !s.portal.Allow("account:"+clientIP(r)) {
			writeError(w, http.StatusTooManyRequests, "too_many_requests", "too many requests, try again later")
			return
		}
		h(w, r.WithContext(context.WithValue(r.Context(), tokenKey, hash)), cl)
	})
}

// startAccountSession logs a client in.
func (s *Server) startAccountSession(w http.ResponseWriter, r *http.Request, c store.Client) error {
	token := auth.RandomToken(32)
	expires := time.Now().Add(sessionLifetime)
	if err := s.store.CreateClientSession(r.Context(), auth.HashToken(token), c.ID, expires); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{Name: accountCookie, Value: token, Path: "/", Expires: expires,
		HttpOnly: true, Secure: s.cfg.SecureCookies(), SameSite: http.SameSiteLaxMode})
	return nil
}

func (s *Server) clearNamedCookie(w http.ResponseWriter, name string) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: s.cfg.SecureCookies(), SameSite: http.SameSiteLaxMode})
}

func (s *Server) inviteFromPath(w http.ResponseWriter, r *http.Request) (store.Client, bool) {
	token := r.PathValue("token")
	if len(token) < 20 || len(token) > 64 {
		writeError(w, http.StatusNotFound, "invite_invalid", "this invite is not valid")
		return store.Client{}, false
	}
	c, err := s.store.ClientByInvite(r.Context(), auth.HashToken(token))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "invite_invalid", "this invite is not valid")
		return c, false
	}
	if err != nil {
		s.fail(w, r, err)
		return c, false
	}
	return c, true
}

func (s *Server) handleGetInvite(w http.ResponseWriter, r *http.Request) {
	c, ok := s.inviteFromPath(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"name": c.Name, "email": c.Email})
}

func (s *Server) handleAcceptInvite(w http.ResponseWriter, r *http.Request) {
	if !s.login.Allow(clientIP(r)) {
		writeError(w, http.StatusTooManyRequests, "too_many_attempts", "too many attempts, try again later")
		return
	}
	c, ok := s.inviteFromPath(w, r)
	if !ok {
		return
	}
	var in struct {
		Password string `json:"password"`
	}
	if err := decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		s.fail(w, r, invalid("weak_password", "password must have at least 8 characters"))
		return
	}
	if taken, err := s.store.EmailTaken(r.Context(), c.Email, c.ID); err != nil || taken {
		if err == nil {
			err = invalid("email_taken", "this e-mail already logs in to another account")
		}
		s.fail(w, r, err)
		return
	}
	if err := s.store.AcceptInvite(r.Context(), c.ID, hash); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.startAccountSession(w, r, c); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, accountMe(c, s.notify.Enabled()))
}

func (s *Server) handleAccountLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(accountCookie); err == nil && c.Value != "" {
		if err := s.store.DeleteClientSession(r.Context(), auth.HashToken(c.Value)); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	s.clearNamedCookie(w, accountCookie)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleAccountMe(w http.ResponseWriter, r *http.Request, c store.Client) {
	writeJSON(w, http.StatusOK, accountMe(c, s.notify.Enabled()))
}

func (s *Server) handleUpdateAccountMe(w http.ResponseWriter, r *http.Request, c store.Client) {
	var in struct {
		Name            store.Opt[string] `json:"name"`
		Company         store.Opt[string] `json:"company"`
		Country         store.Opt[string] `json:"country"`
		Email           store.Opt[string] `json:"email"`
		Phone           store.Opt[string] `json:"phone"`
		CurrentPassword string            `json:"current_password"`
		NewPassword     string            `json:"new_password"`
	}
	if err := decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	patch := store.UserPatch{Name: in.Name, Email: in.Email}
	if err := validateUserPatch(patch); err != nil { // same rules as an admin's name and e-mail
		s.fail(w, r, err)
		return
	}
	if in.Email.Set {
		if taken, err := s.store.EmailTaken(r.Context(), *in.Email.Value, c.ID); err != nil || taken {
			if err == nil {
				err = invalid("email_taken", "this e-mail already logs in to another account")
			}
			s.fail(w, r, err)
			return
		}
	}
	if in.NewPassword != "" {
		old, err := s.store.AccountPasswordHash(r.Context(), c.ID)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		if !auth.CheckPassword(old, in.CurrentPassword) {
			s.fail(w, r, invalid("bad_current_password", "current password is wrong"))
			return
		}
		hash, err := auth.HashPassword(in.NewPassword)
		if err != nil {
			s.fail(w, r, invalid("weak_password", "password must have at least 8 characters"))
			return
		}
		if err := s.store.SetAccountPassword(r.Context(), c.ID, hash); err != nil {
			s.fail(w, r, err)
			return
		}
		token, _ := r.Context().Value(tokenKey).([]byte)
		if err := s.store.DeleteClientSessions(r.Context(), c.ID, token); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	for _, f := range []*store.Opt[string]{&in.Company, &in.Country, &in.Phone} {
		if f.Value != nil {
			*f.Value = strings.TrimSpace(*f.Value)
		}
	}
	if err := s.store.UpdateClient(r.Context(), c.ID, store.ClientInput{Name: in.Name, Company: in.Company,
		Country: in.Country, Email: in.Email, Phone: in.Phone}); err != nil {
		s.fail(w, r, err)
		return
	}
	updated, err := s.store.ClientByID(r.Context(), c.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, accountMe(updated, s.notify.Enabled()))
}

func (s *Server) handleAccountOverview(w http.ResponseWriter, r *http.Request, c store.Client) {
	ctx := r.Context()
	projects, own, err := s.store.AccountProjects(ctx, s.today(), c.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := AccountOverview{Me: accountMe(c, s.notify.Enabled()), Projects: []AccountProject{}, Deals: []store.Deal{}, Referrals: []string{}}
	for _, p := range projects {
		out.Projects = append(out.Projects, accountProject(p, own[p.ID]))
	}
	if c.Kind == "partner" {
		if out.Deals, err = s.store.ListDeals(ctx, store.DealFilter{PartnerID: c.ID}); err != nil {
			s.fail(w, r, err)
			return
		}
		refs, err := s.store.ReferredClients(ctx, c.ID)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		for _, x := range refs {
			out.Referrals = append(out.Referrals, x.Name)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// accountProjectFromPath loads a project the account may open.
func (s *Server) accountProjectFromPath(w http.ResponseWriter, r *http.Request, c store.Client) (store.Project, bool, bool) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return store.Project{}, false, false
	}
	projects, own, err := s.store.AccountProjects(r.Context(), s.today(), c.ID)
	if err != nil {
		s.fail(w, r, err)
		return store.Project{}, false, false
	}
	for _, p := range projects {
		if p.ID == id {
			return p, own[id], true
		}
	}
	s.fail(w, r, store.ErrNotFound)
	return store.Project{}, false, false
}

func (s *Server) handleAccountProject(w http.ResponseWriter, r *http.Request, c store.Client) {
	p, own, ok := s.accountProjectFromPath(w, r, c)
	if !ok {
		return
	}
	ctx, today := r.Context(), s.today()
	out := AccountProjectDetail{Project: accountProject(p, own), Stages: store.Stages, Tasks: []AccountTask{},
		Messages: []AccountMessage{}, Files: []store.File{}, Payments: []store.Payment{}, Months: []store.ChargeMonth{}}
	tasks, err := s.store.ListTasks(ctx, today, store.TaskFilter{ProjectID: p.ID})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	for _, t := range tasks {
		if !own && (t.Status == "proposed" || t.Status == "rejected") {
			continue
		}
		mine := t.ProposedByClient != nil && *t.ProposedByClient == c.ID
		out.Tasks = append(out.Tasks, AccountTask{ID: t.ID, Title: t.Title, Description: t.Description, Stage: t.Stage,
			Status: t.Status, EstimateMinutes: t.EstimateMinutes, PlannedDate: t.PlannedDate, Mine: mine})
	}
	if own {
		msgs, err := s.store.ProjectMessages(ctx, p.ID)
		if err == nil {
			for _, m := range msgs {
				out.Messages = append(out.Messages, AccountMessage{ID: m.ID, AuthorName: m.AuthorName,
					FromClient: m.FromClient, Body: m.Body, CreatedAt: m.CreatedAt})
			}
			out.Files, err = s.store.ProjectFiles(ctx, p.ID)
		}
		if err == nil {
			out.Payments, err = s.store.ListPayments(ctx, p.ID)
		}
		if err == nil {
			out.Months, err = s.store.ChargeMonths(ctx, today, p.ID)
		}
		if err != nil {
			s.fail(w, r, err)
			return
		}
	}
	deals, err := s.store.ListDeals(ctx, store.DealFilter{ProjectID: p.ID, PartnerID: c.ID})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out.Deals = deals
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleAccountMessage(w http.ResponseWriter, r *http.Request, c store.Client) {
	p, own, ok := s.accountProjectFromPath(w, r, c)
	if !ok {
		return
	}
	if !own {
		s.fail(w, r, store.ErrNotFound)
		return
	}
	body, err := readBody(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	m, err := s.store.CreateMessage(r.Context(), store.Message{ProjectID: p.ID, AuthorClientID: &c.ID, Body: body, IsQuestion: true})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.notify.QuestionReceived(p.ID, p.Name, c.Name, body)
	writeJSON(w, http.StatusCreated, AccountMessage{ID: m.ID, AuthorName: m.AuthorName, FromClient: true, Body: m.Body, CreatedAt: m.CreatedAt})
}

func (s *Server) handleAccountProposal(w http.ResponseWriter, r *http.Request, c store.Client) {
	p, own, ok := s.accountProjectFromPath(w, r, c)
	if !ok {
		return
	}
	if !own {
		s.fail(w, r, store.ErrNotFound)
		return
	}
	if c.Access != "propose" {
		writeError(w, http.StatusForbidden, "view_only", "this account can only view progress")
		return
	}
	var in struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	if err := decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	in.Title, in.Description = strings.TrimSpace(in.Title), strings.TrimSpace(in.Description)
	if in.Title == "" {
		s.fail(w, r, invalid("title_required", "title is required"))
		return
	}
	if len(in.Title) > 300 || len(in.Description) > 10_000 {
		s.fail(w, r, invalid("too_long", "text is too long"))
		return
	}
	input := store.TaskInput{ProjectID: store.Of(p.ID), Title: store.Of(in.Title), Description: store.Of(in.Description),
		Status: store.Of("proposed")}
	id, err := s.store.CreateTask(r.Context(), input, store.NewTaskMeta{ProposedByClient: &c.ID})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	t, err := s.store.TaskByID(r.Context(), s.today(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.notify.ProposalReceived(t.ProjectName, c.Name, t.Title)
	writeJSON(w, http.StatusCreated, AccountTask{ID: t.ID, Title: t.Title, Description: t.Description, Stage: t.Stage,
		Status: t.Status, Mine: true})
}

func (s *Server) handleAccountFile(w http.ResponseWriter, r *http.Request, c store.Client) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	f, err := s.store.FileSubject(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	_, own, err := s.store.AccountProjects(r.Context(), s.today(), c.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !own[f.ProjectID] {
		s.fail(w, r, store.ErrNotFound)
		return
	}
	s.serveFile(w, r, id)
}

func (s *Server) handleAccountTelegramLink(w http.ResponseWriter, r *http.Request, c store.Client) {
	s.clientTelegramLink(w, r, c.ID)
}

func (s *Server) handleAccountTelegramUnlink(w http.ResponseWriter, r *http.Request, c store.Client) {
	if err := s.store.UnlinkClientTelegram(r.Context(), c.ID); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
