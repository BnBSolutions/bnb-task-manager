package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/telegram"
)

func (s *Server) handleListTasks(w http.ResponseWriter, r *http.Request, u store.User) {
	q := r.URL.Query()
	f := store.TaskFilter{
		ProjectID:  queryID(r, "project_id"),
		AssigneeID: queryID(r, "assignee_id"),
		From:       q.Get("from"),
		To:         q.Get("to"),
		Unplanned:  q.Get("unplanned") == "1",
		LateOnly:   q.Get("late") == "1",
	}
	if st := q.Get("status"); st != "" {
		f.Statuses = strings.Split(st, ",")
	}
	for _, d := range []string{f.From, f.To} {
		if d != "" {
			if _, err := time.Parse(time.DateOnly, d); err != nil {
				s.fail(w, r, invalid("bad_date", "from/to must be dates"))
				return
			}
		}
	}
	out, err := s.store.ListTasks(r.Context(), s.today(), f)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// TaskDetail is a task with its comments and attachments.
type TaskDetail struct {
	Task     store.Task      `json:"task"`
	Messages []store.Message `json:"messages"`
	Files    []store.File    `json:"files"`
}

func (s *Server) handleGetTask(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var d TaskDetail
	if d.Task, err = s.store.TaskByID(r.Context(), s.today(), id); err == nil {
		if d.Messages, err = s.store.TaskMessages(r.Context(), id); err == nil {
			d.Files, err = s.store.TaskFiles(r.Context(), id)
		}
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (s *Server) handleCreateTask(w http.ResponseWriter, r *http.Request, u store.User) {
	var in store.TaskInput
	if err := decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := validateTask(in, true); err != nil {
		s.fail(w, r, err)
		return
	}
	id, err := s.store.CreateTask(r.Context(), in, store.NewTaskMeta{CreatedBy: &u.ID})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	t, err := s.store.TaskByID(r.Context(), s.today(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if t.Status != "proposed" && t.Status != "rejected" {
		s.notify.TaskCreated(t.ProjectID, t.ProjectName, t.Title, u)
	}
	writeJSON(w, http.StatusCreated, t)
}

func (s *Server) handleUpdateTask(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in store.TaskInput
	if err := decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := validateTask(in, false); err != nil {
		s.fail(w, r, err)
		return
	}
	before, err := s.store.TaskByID(r.Context(), s.today(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.store.UpdateTask(r.Context(), id, in); err != nil {
		s.fail(w, r, err)
		return
	}
	t, err := s.store.TaskByID(r.Context(), s.today(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.taskChanged(u, before, t)
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) handleReorderTasks(w http.ResponseWriter, r *http.Request, u store.User) {
	var in struct {
		IDs []int64 `json:"ids"`
	}
	if err := decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if len(in.IDs) > 500 {
		s.fail(w, r, invalid("too_many", "too many tasks"))
		return
	}
	if err := s.store.ReorderDay(r.Context(), in.IDs); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleDeleteTask(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	t, err := s.store.TaskByID(r.Context(), s.today(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.store.DeleteTask(r.Context(), id); err != nil {
		s.fail(w, r, err)
		return
	}
	s.notify.Activity(u, telegram.CatTasks, "task_deleted", t.ProjectName, t.Title)
	w.WriteHeader(http.StatusNoContent)
}

// ---- messages ----

func readBody(r *http.Request) (string, error) {
	var in struct {
		Body string `json:"body"`
	}
	if err := decode(r, &in); err != nil {
		return "", err
	}
	body := strings.TrimSpace(in.Body)
	if body == "" {
		return "", invalid("body_required", "message is empty")
	}
	if len(body) > 10_000 {
		return "", invalid("body_too_long", "message is too long")
	}
	return body, nil
}

func (s *Server) handleCreateTaskMessage(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	body, err := readBody(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	t, err := s.store.TaskByID(r.Context(), s.today(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	m, err := s.store.CreateMessage(r.Context(), store.Message{ProjectID: t.ProjectID, TaskID: &id, AuthorUserID: &u.ID, Body: body})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.notify.Activity(u, telegram.CatTasks, "task_comment", t.Title, t.ProjectName, body)
	writeJSON(w, http.StatusCreated, m)
}

// handleCreateProjectMessage posts an admin reply in the project conversation
// that the client sees. Replying marks the client's open questions answered.
func (s *Server) handleCreateProjectMessage(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	body, err := readBody(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	p, err := s.store.ProjectByID(r.Context(), s.today(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	m, err := s.store.CreateMessage(r.Context(), store.Message{ProjectID: id, AuthorUserID: &u.ID, Body: body})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.store.ResolveProjectQuestions(r.Context(), id); err != nil {
		s.fail(w, r, err)
		return
	}
	s.notify.AdminReplied(p.ID, p.Name, body)
	s.notify.Activity(u, telegram.CatClients, "reply_client", p.Name, body)
	writeJSON(w, http.StatusCreated, m)
}

func (s *Server) handleUpdateMessage(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		Resolved bool `json:"resolved"`
	}
	if err := decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.store.SetMessageResolved(r.Context(), id, in.Resolved); err != nil {
		s.fail(w, r, err)
		return
	}
	m, err := s.store.MessageByID(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, m)
}

func (s *Server) handleDeleteMessage(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.store.DeleteMessage(r.Context(), id); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
