package api

import (
	"net/http"
	"time"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
)

func parseRange(r *http.Request, maxDays int) (from, to string, err error) {
	from, to = r.URL.Query().Get("from"), r.URL.Query().Get("to")
	f, err1 := time.Parse(time.DateOnly, from)
	t, err2 := time.Parse(time.DateOnly, to)
	if err1 != nil || err2 != nil {
		return "", "", invalid("bad_date", "from and to must be dates (YYYY-MM-DD)")
	}
	if t.Before(f) || t.Sub(f) > time.Duration(maxDays)*24*time.Hour {
		return "", "", invalid("bad_range", "invalid date range")
	}
	return from, to, nil
}

// Planning is the data of the planning board.
type Planning struct {
	CapacityMinutes int             `json:"capacity_minutes"`
	Today           string          `json:"today"`
	Days            []store.DayLoad `json:"days"`
	Planned         []store.Task    `json:"planned"`
	Backlog         []store.Task    `json:"backlog"`
	Late            []store.Task    `json:"late"`
}

func (s *Server) handlePlanning(w http.ResponseWriter, r *http.Request, _ store.User) {
	from, to, err := parseRange(r, 62)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	ctx, today, assignee := r.Context(), s.today(), queryID(r, "assignee_id")
	p := Planning{CapacityMinutes: s.cfg.DayCapacityMinutes, Today: today}
	open := []string{"todo", "in_progress", "done"}
	if p.Days, err = s.store.DayLoads(ctx, from, to, assignee); err == nil {
		if p.Planned, err = s.store.ListTasks(ctx, today, store.TaskFilter{From: from, To: to, AssigneeID: assignee, Statuses: open}); err == nil {
			if p.Backlog, err = s.store.ListTasks(ctx, today, store.TaskFilter{Unplanned: true, AssigneeID: assignee, Statuses: []string{"todo", "in_progress"}}); err == nil {
				p.Late, err = s.store.ListTasks(ctx, today, store.TaskFilter{LateOnly: true, AssigneeID: assignee})
			}
		}
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// Dashboard is the home page summary.
type Dashboard struct {
	Today           string          `json:"today"`
	CapacityMinutes int             `json:"capacity_minutes"`
	TodayTasks      []store.Task    `json:"today_tasks"`
	Late            []store.Task    `json:"late"`
	Projects        []store.Project `json:"projects"`
	Questions       int             `json:"questions"`
	Proposals       int             `json:"proposals"`
	Debts           []store.Debt    `json:"debts"`
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request, _ store.User) {
	ctx, today := r.Context(), s.today()
	d := Dashboard{Today: today, CapacityMinutes: s.cfg.DayCapacityMinutes}
	var err error
	var questions []store.Message
	var proposals []store.Task
	if d.TodayTasks, err = s.store.ListTasks(ctx, today, store.TaskFilter{From: today, To: today,
		Statuses: []string{"todo", "in_progress", "done"}}); err == nil {
		if d.Late, err = s.store.ListTasks(ctx, today, store.TaskFilter{LateOnly: true}); err == nil {
			if d.Projects, err = s.store.ListProjects(ctx, today, "active"); err == nil {
				if questions, err = s.store.OpenQuestions(ctx); err == nil {
					if proposals, err = s.store.ListTasks(ctx, today, store.TaskFilter{Statuses: []string{"proposed"}}); err == nil {
						d.Debts, err = s.store.Debts(ctx, today)
					}
				}
			}
		}
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	d.Questions, d.Proposals = len(questions), len(proposals)
	writeJSON(w, http.StatusOK, d)
}

// Inbox lists what needs an admin's answer.
type Inbox struct {
	Proposals []store.Task    `json:"proposals"`
	Questions []store.Message `json:"questions"`
}

func (s *Server) handleInbox(w http.ResponseWriter, r *http.Request, _ store.User) {
	var in Inbox
	var err error
	if in.Proposals, err = s.store.ListTasks(r.Context(), s.today(), store.TaskFilter{Statuses: []string{"proposed"}}); err == nil {
		in.Questions, err = s.store.OpenQuestions(r.Context())
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, in)
}

func (s *Server) handleReport(w http.ResponseWriter, r *http.Request, _ store.User) {
	from, to, err := parseRange(r, 366)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	rep, err := s.store.BuildReport(r.Context(), s.today(), from, to, s.cfg.Location.String(), queryID(r, "assignee_id"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

// ---- telegram ----

func (s *Server) handleTelegramLinkMe(w http.ResponseWriter, r *http.Request, u store.User) {
	if !s.notify.Enabled() || s.notify.BotUsername() == "" {
		s.fail(w, r, invalid("telegram_off", "the Telegram bot is not configured"))
		return
	}
	url, err := s.notify.LinkURL(r.Context(), &u.ID, nil)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": url})
}

func (s *Server) handleTelegramUnlinkMe(w http.ResponseWriter, r *http.Request, u store.User) {
	if err := s.store.UnlinkUserTelegram(r.Context(), u.ID); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleTelegramLinkClient(w http.ResponseWriter, r *http.Request, _ store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.clientTelegramLink(w, r, id)
}

func (s *Server) clientTelegramLink(w http.ResponseWriter, r *http.Request, clientID int64) {
	if !s.notify.Enabled() || s.notify.BotUsername() == "" {
		s.fail(w, r, invalid("telegram_off", "the Telegram bot is not configured"))
		return
	}
	c, err := s.store.ClientByID(r.Context(), clientID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !c.TelegramAllowed {
		s.fail(w, r, invalid("telegram_not_allowed", "Telegram notifications are not allowed for this client"))
		return
	}
	url, err := s.notify.LinkURL(r.Context(), nil, &c.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": url})
}
