package api

// Telegram connect links: an admin links or unlinks their own chat, or makes a link for a client.

import (
	"net/http"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
)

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

func (s *Server) handleTelegramLinkClient(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.clientTelegramLink(w, r, id)
}
