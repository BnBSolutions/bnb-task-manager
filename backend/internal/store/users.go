package store

// Admin users and their sessions and notification settings.

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// User is an administrator of the system. Any admin may also be a developer.
type User struct {
	ID               int64     `json:"id"`
	Name             string    `json:"name"`
	Email            string    `json:"email"`
	IsDeveloper      bool      `json:"is_developer"`
	Lang             string    `json:"lang"`
	TelegramLinked   bool      `json:"telegram_linked"`
	NotifyCategories []string  `json:"notify_categories"`
	NotifyOwn        bool      `json:"notify_own"`
	TelegramChatID   *int64    `json:"-"`
	PasswordHash     string    `json:"-"`
	CreatedAt        time.Time `json:"created_at"`
}

const userCols = `id, name, email, is_developer, lang, telegram_chat_id, password_hash, created_at, notify_categories, notify_own`

func scanUser(row pgx.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.IsDeveloper, &u.Lang, &u.TelegramChatID, &u.PasswordHash, &u.CreatedAt, &u.NotifyCategories, &u.NotifyOwn)
	u.TelegramLinked = u.TelegramChatID != nil
	return u, mapErr(err)
}

// CountUsers returns how many users exist.
func (s *Store) CountUsers(ctx context.Context) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&n)
	return n, err
}

// NewUser holds the fields needed to create a user.
type NewUser struct {
	Name         string
	Email        string
	PasswordHash string
	IsDeveloper  bool
	Lang         string
}

// CreateUser inserts a user.
func (s *Store) CreateUser(ctx context.Context, n NewUser) (User, error) {
	if n.Lang == "" {
		n.Lang = "ro"
	}
	return scanUser(s.pool.QueryRow(ctx, `INSERT INTO users (name, email, password_hash, is_developer, lang)
		VALUES ($1, $2, $3, $4, $5) RETURNING `+userCols, n.Name, n.Email, n.PasswordHash, n.IsDeveloper, n.Lang))
}

// UserByID loads a user.
func (s *Store) UserByID(ctx context.Context, id int64) (User, error) {
	return scanUser(s.pool.QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE id = $1`, id))
}

// UserByEmail loads a user by e-mail, ignoring case.
func (s *Store) UserByEmail(ctx context.Context, email string) (User, error) {
	return scanUser(s.pool.QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE lower(email) = lower($1)`, email))
}

// ListUsers returns all users by name.
func (s *Store) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+userCols+` FROM users ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// UserPatch lists the user fields that may change.
type UserPatch struct {
	Name             Opt[string]   `json:"name"`
	Email            Opt[string]   `json:"email"`
	IsDeveloper      Opt[bool]     `json:"is_developer"`
	Lang             Opt[string]   `json:"lang"`
	NotifyCategories Opt[[]string] `json:"notify_categories"`
	NotifyOwn        Opt[bool]     `json:"notify_own"`
	PasswordHash     string        `json:"-"`
}

// UpdateUser applies a patch.
func (s *Store) UpdateUser(ctx context.Context, id int64, p UserPatch) error {
	var u updater
	addReq(&u, "name", p.Name)
	addReq(&u, "email", p.Email)
	addReq(&u, "is_developer", p.IsDeveloper)
	addReq(&u, "lang", p.Lang)
	addReq(&u, "notify_categories", p.NotifyCategories)
	addReq(&u, "notify_own", p.NotifyOwn)
	if p.PasswordHash != "" {
		u.add("password_hash", p.PasswordHash)
	}
	return u.exec(ctx, s.pool, "users", id)
}

// DeleteUser removes a user. The last user can never be deleted.
func (s *Store) DeleteUser(ctx context.Context, id int64) error {
	return execOne(ctx, s.pool, `DELETE FROM users WHERE id = $1 AND (SELECT count(*) FROM users) > 1`, id)
}

// CreateSession stores a hashed session token.
func (s *Store) CreateSession(ctx context.Context, tokenHash []byte, userID int64, expires time.Time) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)`, tokenHash, userID, expires)
	return mapErr(err)
}

// SessionUser returns the user of a live session.
func (s *Store) SessionUser(ctx context.Context, tokenHash []byte) (User, error) {
	return scanUser(s.pool.QueryRow(ctx, `SELECT `+prefixed("u.", userCols)+`
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > now()`, tokenHash))
}

// DeleteSession ends a session.
func (s *Store) DeleteSession(ctx context.Context, tokenHash []byte) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, tokenHash)
	return err
}

// DeleteUserSessions ends every session of a user except the one given.
func (s *Store) DeleteUserSessions(ctx context.Context, userID int64, keep []byte) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1 AND token_hash <> $2`, userID, keep)
	return err
}

// PurgeExpiredSessions deletes expired sessions.
func (s *Store) PurgeExpiredSessions(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE expires_at <= now()`)
	return err
}
