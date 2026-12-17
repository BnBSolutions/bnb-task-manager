package api

// Messages: task comments and the project conversation with the client (questions, answers, resolved).

import (
	"net/http"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/telegram"
)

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
