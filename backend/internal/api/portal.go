package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
)

// PortalTask is the part of a task a client may see.
type PortalTask struct {
	ID              int64   `json:"id"`
	Title           string  `json:"title"`
	Description     string  `json:"description"`
	Stage           string  `json:"stage"`
	Status          string  `json:"status"`
	EstimateMinutes int     `json:"estimate_minutes"`
	PlannedDate     *string `json:"planned_date"`
	Mine            bool    `json:"mine"`
}

// PortalMessage is a conversation entry as the client sees it.
type PortalMessage struct {
	ID         int64  `json:"id"`
	AuthorName string `json:"author_name"`
	FromClient bool   `json:"from_client"`
	Body       string `json:"body"`
	CreatedAt  string `json:"created_at"`
}

// Portal is what a share link shows.
type Portal struct {
	Access          string          `json:"access"`
	ClientName      *string         `json:"client_name"`
	ProjectName     string          `json:"project_name"`
	Kinds           []string        `json:"kinds"`
	Stage           string          `json:"stage"`
	Status          string          `json:"status"`
	Deadline        *string         `json:"deadline"`
	Progress        int             `json:"progress"`
	TasksTotal      int             `json:"tasks_total"`
	TasksDone       int             `json:"tasks_done"`
	Stages          []string        `json:"stages"`
	Tasks           []PortalTask    `json:"tasks"`
	Messages        []PortalMessage `json:"messages"`
	TelegramAllowed bool            `json:"telegram_allowed"`
	TelegramLinked  bool            `json:"telegram_linked"`
}

func (s *Server) shareFromPath(w http.ResponseWriter, r *http.Request) (store.ShareLink, bool) {
	if r.Method != http.MethodGet && !s.portal.Allow("portal:"+clientIP(r)) {
		writeError(w, http.StatusTooManyRequests, "too_many_requests", "too many requests, try again later")
		return store.ShareLink{}, false
	}
	token := r.PathValue("token")
	if len(token) < 20 || len(token) > 64 {
		writeError(w, http.StatusNotFound, "link_invalid", "this link is not valid")
		return store.ShareLink{}, false
	}
	l, err := s.store.ShareLinkByToken(r.Context(), token)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "link_invalid", "this link is not valid")
		return l, false
	}
	if err != nil {
		s.fail(w, r, err)
		return l, false
	}
	return l, true
}

func (s *Server) handlePortal(w http.ResponseWriter, r *http.Request) {
	l, ok := s.shareFromPath(w, r)
	if !ok {
		return
	}
	ctx, today := r.Context(), s.today()
	p, err := s.store.ProjectByID(ctx, today, l.ProjectID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := Portal{
		Access: l.Access, ClientName: p.ClientName, ProjectName: p.Name, Kinds: p.Kinds, Stage: p.Stage, Status: p.Status,
		Deadline: p.Deadline, Progress: p.Progress, TasksTotal: p.TasksTotal, TasksDone: p.TasksDone, Stages: store.Stages,
		Tasks: []PortalTask{}, Messages: []PortalMessage{},
	}
	tasks, err := s.store.ListTasks(ctx, today, store.TaskFilter{ProjectID: p.ID})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	for _, t := range tasks {
		mine := t.ProposedByShare != nil && *t.ProposedByShare == l.ID
		// Proposals and rejections are only shown to the client who made them.
		if (t.Status == "proposed" || t.Status == "rejected") && !mine {
			continue
		}
		out.Tasks = append(out.Tasks, PortalTask{ID: t.ID, Title: t.Title, Description: t.Description, Stage: t.Stage,
			Status: t.Status, EstimateMinutes: t.EstimateMinutes, PlannedDate: t.PlannedDate, Mine: mine})
	}
	msgs, err := s.store.ProjectMessages(ctx, p.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	for _, m := range msgs {
		out.Messages = append(out.Messages, PortalMessage{ID: m.ID, AuthorName: m.AuthorName, FromClient: m.FromClient,
			Body: m.Body, CreatedAt: m.CreatedAt.Format("2006-01-02T15:04:05Z07:00")})
	}
	if l.ClientID != nil {
		if c, err := s.store.ClientByID(ctx, *l.ClientID); err == nil {
			out.TelegramAllowed = c.TelegramAllowed && s.notify.Enabled()
			out.TelegramLinked = c.TelegramLinked
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handlePortalMessage(w http.ResponseWriter, r *http.Request) {
	l, ok := s.shareFromPath(w, r)
	if !ok {
		return
	}
	body, err := readBody(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	m, err := s.store.CreateMessage(r.Context(), store.Message{ProjectID: l.ProjectID, AuthorShareID: &l.ID, Body: body, IsQuestion: true})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.notify.QuestionReceived(l.ProjectID, m.ProjectName, m.AuthorName, body)
	writeJSON(w, http.StatusCreated, PortalMessage{ID: m.ID, AuthorName: m.AuthorName, FromClient: true, Body: m.Body,
		CreatedAt: m.CreatedAt.Format("2006-01-02T15:04:05Z07:00")})
}

func (s *Server) handlePortalProposal(w http.ResponseWriter, r *http.Request) {
	l, ok := s.shareFromPath(w, r)
	if !ok {
		return
	}
	if l.Access != "propose" {
		writeError(w, http.StatusForbidden, "view_only", "this link can only view progress")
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
	input := store.TaskInput{ProjectID: store.Of(l.ProjectID), Title: store.Of(in.Title), Description: store.Of(in.Description),
		Status: store.Of("proposed")}
	id, err := s.store.CreateTask(r.Context(), input, store.NewTaskMeta{ProposedByShare: &l.ID})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	t, err := s.store.TaskByID(r.Context(), s.today(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	who := ""
	if t.ProposedBy != nil {
		who = *t.ProposedBy
	}
	s.notify.ProposalReceived(t.ProjectName, who, t.Title)
	writeJSON(w, http.StatusCreated, PortalTask{ID: t.ID, Title: t.Title, Description: t.Description, Stage: t.Stage,
		Status: t.Status, Mine: true})
}

func (s *Server) handlePortalTelegram(w http.ResponseWriter, r *http.Request) {
	l, ok := s.shareFromPath(w, r)
	if !ok {
		return
	}
	if l.ClientID == nil {
		s.fail(w, r, invalid("telegram_not_allowed", "Telegram notifications are not allowed for this link"))
		return
	}
	s.clientTelegramLink(w, r, *l.ClientID)
}
