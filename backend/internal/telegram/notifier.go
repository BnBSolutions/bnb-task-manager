package telegram

// The notifier: long polling for /start links, who gets which message, and sending in each reader's language.

import (
	"context"
	"errors"
	"fmt"
	"html"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/auth"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
)

// Notifier sends event notifications. With no bot token every method is a no-op,
// so the rest of the app never has to check whether Telegram is configured.
type Notifier struct {
	bot       *Bot
	store     *store.Store
	log       *slog.Logger
	loc       *time.Location
	publicURL string
	morningH  int

	mu       sync.RWMutex
	username string
}

// NewNotifier creates a Notifier; token may be empty.
func NewNotifier(token string, st *store.Store, log *slog.Logger, loc *time.Location, publicURL string, morningHour int) *Notifier {
	n := &Notifier{store: st, log: log, loc: loc, publicURL: publicURL, morningH: morningHour}
	if token != "" {
		n.bot = NewBot(token)
	}
	return n
}

// Enabled reports whether a bot token is configured.
func (n *Notifier) Enabled() bool { return n.bot != nil }

// BotUsername returns the bot's username once known.
func (n *Notifier) BotUsername() string {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.username
}

// LinkURL creates a one-time link that connects a Telegram chat to a user or a client.
func (n *Notifier) LinkURL(ctx context.Context, userID, clientID *int64) (string, error) {
	username := n.BotUsername()
	if username == "" {
		return "", errors.New("telegram bot is not configured")
	}
	code := auth.RandomToken(18)
	if err := n.store.CreateTelegramLinkCode(ctx, code, userID, clientID, time.Now().Add(24*time.Hour)); err != nil {
		return "", err
	}
	return fmt.Sprintf("https://t.me/%s?start=%s", username, code), nil
}

// Run polls Telegram for /start and /stop commands and sends scheduled
// notifications until ctx ends.
func (n *Notifier) Run(ctx context.Context) {
	if n.bot == nil {
		return
	}
	for ctx.Err() == nil {
		name, err := n.bot.Username(ctx)
		if err == nil {
			n.mu.Lock()
			n.username = name
			n.mu.Unlock()
			break
		}
		n.log.Error("telegram getMe failed", "err", err)
		sleep(ctx, 30*time.Second)
	}
	go n.schedule(ctx)
	n.poll(ctx)
}

func (n *Notifier) poll(ctx context.Context) {
	var offset int64
	for ctx.Err() == nil {
		updates, err := n.bot.Updates(ctx, offset)
		if err != nil {
			if ctx.Err() == nil {
				n.log.Warn("telegram getUpdates failed", "err", err)
				sleep(ctx, 5*time.Second)
			}
			continue
		}
		for _, u := range updates {
			offset = u.UpdateID + 1
			if u.Message != nil && u.Message.Chat.Type == "private" {
				n.handleCommand(ctx, u.Message.Chat.ID, strings.TrimSpace(u.Message.Text))
			}
		}
	}
}

func (n *Notifier) handleCommand(ctx context.Context, chatID int64, msg string) {
	switch {
	case strings.HasPrefix(msg, "/start "):
		code := strings.TrimSpace(strings.TrimPrefix(msg, "/start "))
		kind, name, err := n.store.RedeemTelegramLinkCode(ctx, code, chatID)
		if err != nil {
			n.sendRaw(ctx, chatID, text("ro", "link_invalid"))
			return
		}
		n.sendRaw(ctx, chatID, fmt.Sprintf(text("ro", "linked_"+kind), html.EscapeString(name)))
	case msg == "/stop":
		if err := n.store.UnlinkTelegramChat(ctx, chatID); err != nil {
			n.log.Error("telegram unlink failed", "err", err)
		}
		n.sendRaw(ctx, chatID, text("ro", "stopped"))
	case strings.HasPrefix(msg, "/start"):
		n.sendRaw(ctx, chatID, text("ro", "start_help"))
	}
}

func (n *Notifier) sendRaw(ctx context.Context, chatID int64, msg string) {
	if err := n.bot.Send(ctx, chatID, msg); err != nil {
		if IsBlocked(err) {
			_ = n.store.UnlinkTelegramChat(ctx, chatID)
			return
		}
		n.log.Warn("telegram send failed", "err", err)
	}
}

// fanOut renders a message for each recipient in their language and sends it.
func (n *Notifier) fanOut(ctx context.Context, rs []store.Recipient, render func(lang string) string) {
	for _, r := range rs {
		n.sendRaw(ctx, r.ChatID, render(r.Lang))
	}
}

// async runs f in the background with its own timeout, so a slow Telegram
// never delays an HTTP response.
func (n *Notifier) async(f func(ctx context.Context)) {
	if n.bot == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		f(ctx)
	}()
}

// admins returns the admins who want this category of notice. actor is the
// admin who caused it (0 for a client or the scheduler); they are left out
// unless they asked to hear about their own actions.
func (n *Notifier) admins(ctx context.Context, actor int64, category string) []store.Recipient {
	rs, err := n.store.AdminRecipients(ctx)
	if err != nil {
		n.log.Error("load telegram recipients", "err", err)
		return nil
	}
	out := rs[:0]
	for _, r := range rs {
		if wants(r, actor, category) {
			out = append(out, r)
		}
	}
	return out
}

func (n *Notifier) client(ctx context.Context, projectID int64) []store.Recipient {
	r, err := n.store.ProjectClientRecipient(ctx, projectID)
	if err != nil {
		n.log.Error("load client recipient", "err", err)
	}
	if r == nil {
		return nil
	}
	return []store.Recipient{*r}
}

func wants(r store.Recipient, actor int64, category string) bool {
	return slices.Contains(r.Categories, category) && (r.UserID != actor || r.NotifyOwn)
}

func esc(s string) string { return html.EscapeString(s) }

// TaskCreated tells the other admins and, when allowed, the project's client.
func (n *Notifier) TaskCreated(projectID int64, projectName, title string, by store.User) {
	n.Activity(by, CatTasks, "task_created", projectName, title)
	n.async(func(ctx context.Context) {
		n.fanOut(ctx, n.client(ctx, projectID), func(l string) string {
			return fmt.Sprintf(text(l, "new_task_client"), esc(projectName), esc(title))
		})
	})
}

// ProposalReceived tells admins that a client proposed a task.
func (n *Notifier) ProposalReceived(projectName, clientName, title string) {
	n.async(func(ctx context.Context) {
		n.fanOut(ctx, n.admins(ctx, 0, CatClients), func(l string) string {
			return fmt.Sprintf(text(l, "proposal"), esc(clientName), esc(projectName), esc(title), n.publicURL+"/inbox")
		})
	})
}

// QuestionReceived tells admins that a client asked a question.
func (n *Notifier) QuestionReceived(projectID int64, projectName, clientName, body string) {
	n.async(func(ctx context.Context) {
		link := fmt.Sprintf("%s/projects/%d", n.publicURL, projectID)
		n.fanOut(ctx, n.admins(ctx, 0, CatClients), func(l string) string {
			return fmt.Sprintf(text(l, "question"), esc(clientName), esc(projectName), esc(body), link)
		})
	})
}

// AdminReplied tells the project's client about an admin's answer.
func (n *Notifier) AdminReplied(projectID int64, projectName, body string) {
	n.async(func(ctx context.Context) {
		n.fanOut(ctx, n.client(ctx, projectID), func(l string) string {
			return fmt.Sprintf(text(l, "answer_client"), esc(projectName), esc(body))
		})
	})
}

// StageChanged tells the project's client that their project moved on.
func (n *Notifier) StageChanged(projectID int64, projectName, stage string) {
	n.async(func(ctx context.Context) {
		n.fanOut(ctx, n.client(ctx, projectID), func(l string) string {
			return fmt.Sprintf(text(l, "stage_client"), esc(projectName), esc(stageName(l, stage)))
		})
	})
}

func sleep(ctx context.Context, d time.Duration) {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}
