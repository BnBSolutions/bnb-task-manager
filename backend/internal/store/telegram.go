package store

// Telegram links (chat ids of users and clients) and the once-only notification log.

import (
	"context"
	"time"
)

// CreateTelegramLinkCode stores a one-time code that links a chat to a user or a client.
func (s *Store) CreateTelegramLinkCode(ctx context.Context, code string, userID, clientID *int64, expires time.Time) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO telegram_link_codes (code, user_id, client_id, expires_at) VALUES ($1, $2, $3, $4)`,
		code, userID, clientID, expires)
	return mapErr(err)
}

// RedeemTelegramLinkCode attaches chatID to the owner of the code and deletes the code.
// It returns "user" or "client" and the owner's display name.
func (s *Store) RedeemTelegramLinkCode(ctx context.Context, code string, chatID int64) (kind, name string, err error) {
	var userID, clientID *int64
	err = s.pool.QueryRow(ctx, `DELETE FROM telegram_link_codes WHERE code = $1 AND expires_at > now()
		RETURNING user_id, client_id`, code).Scan(&userID, &clientID)
	if err != nil {
		return "", "", mapErr(err)
	}
	if userID != nil {
		err = s.pool.QueryRow(ctx, `UPDATE users SET telegram_chat_id = $2 WHERE id = $1 RETURNING name`, *userID, chatID).Scan(&name)
		return "user", name, mapErr(err)
	}
	err = s.pool.QueryRow(ctx, `UPDATE clients SET telegram_chat_id = $2 WHERE id = $1 AND telegram_allowed RETURNING name`,
		*clientID, chatID).Scan(&name)
	return "client", name, mapErr(err)
}

// UnlinkTelegramChat forgets a chat everywhere (used when someone sends /stop or blocks the bot).
func (s *Store) UnlinkTelegramChat(ctx context.Context, chatID int64) error {
	if _, err := s.pool.Exec(ctx, `UPDATE users SET telegram_chat_id = NULL WHERE telegram_chat_id = $1`, chatID); err != nil {
		return err
	}
	_, err := s.pool.Exec(ctx, `UPDATE clients SET telegram_chat_id = NULL WHERE telegram_chat_id = $1`, chatID)
	return err
}

// UnlinkUserTelegram forgets a user's chat.
func (s *Store) UnlinkUserTelegram(ctx context.Context, userID int64) error {
	_, err := s.pool.Exec(ctx, `UPDATE users SET telegram_chat_id = NULL WHERE id = $1`, userID)
	return err
}

// Recipient is someone who gets Telegram notifications.
type Recipient struct {
	ChatID int64
	Lang   string
	UserID int64 // 0 for clients

	Categories []string // admins only: kinds of activity they want
	NotifyOwn  bool     // admins only: also their own actions
}

// AdminRecipients returns every admin with a linked chat.
func (s *Store) AdminRecipients(ctx context.Context) ([]Recipient, error) {
	rows, err := s.pool.Query(ctx, `SELECT telegram_chat_id, lang, id, notify_categories, notify_own
		FROM users WHERE telegram_chat_id IS NOT NULL`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Recipient
	for rows.Next() {
		var r Recipient
		if err := rows.Scan(&r.ChatID, &r.Lang, &r.UserID, &r.Categories, &r.NotifyOwn); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// ProjectClientRecipient returns the project's client when they may get Telegram messages.
func (s *Store) ProjectClientRecipient(ctx context.Context, projectID int64) (*Recipient, error) {
	var chat *int64
	err := s.pool.QueryRow(ctx, `SELECT c.telegram_chat_id FROM projects p JOIN clients c ON c.id = p.client_id
		WHERE p.id = $1 AND c.telegram_allowed`, projectID).Scan(&chat)
	if err != nil {
		err = mapErr(err)
		if err == ErrNotFound {
			return nil, nil
		}
		return nil, err
	}
	if chat == nil {
		return nil, nil
	}
	return &Recipient{ChatID: *chat, Lang: "ro"}, nil
}

// MarkNotified records a periodic notification; it reports false if it was already sent.
func (s *Store) MarkNotified(ctx context.Context, key string) (bool, error) {
	tag, err := s.pool.Exec(ctx, `INSERT INTO notification_log (key) VALUES ($1) ON CONFLICT DO NOTHING`, key)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// OverdueDebts returns projects whose payment due date has passed with money still owed.
func (s *Store) OverdueDebts(ctx context.Context, today string) ([]Debt, error) {
	debts, err := s.Debts(ctx, today)
	if err != nil {
		return nil, err
	}
	var out []Debt
	for _, d := range debts {
		if d.Overdue {
			out = append(out, d)
		}
	}
	return out, nil
}
