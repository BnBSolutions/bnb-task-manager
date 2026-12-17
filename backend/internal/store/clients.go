package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// Client is a customer of the firm.
type Client struct {
	ID              int64     `json:"id"`
	Kind            string    `json:"kind"`
	Name            string    `json:"name"`
	Company         string    `json:"company"`
	Country         string    `json:"country"`
	Email           string    `json:"email"`
	Phone           string    `json:"phone"`
	Notes           string    `json:"notes"`
	TelegramAllowed bool      `json:"telegram_allowed"`
	TelegramLinked  bool      `json:"telegram_linked"`
	TelegramChatID  *int64    `json:"-"`
	ProjectCount    int       `json:"project_count"`
	CreatedAt       time.Time `json:"created_at"`
}

const clientCols = `c.id, c.kind, c.name, c.company, c.country, c.email, c.phone, c.notes, c.telegram_allowed,
	c.telegram_chat_id, (SELECT count(*) FROM projects p WHERE p.client_id = c.id), c.created_at`

func scanClient(row pgx.Row) (Client, error) {
	var c Client
	err := row.Scan(&c.ID, &c.Kind, &c.Name, &c.Company, &c.Country, &c.Email, &c.Phone, &c.Notes, &c.TelegramAllowed,
		&c.TelegramChatID, &c.ProjectCount, &c.CreatedAt)
	c.TelegramLinked = c.TelegramChatID != nil
	return c, mapErr(err)
}

// ClientInput holds the editable client fields.
type ClientInput struct {
	Kind            Opt[string] `json:"kind"`
	Name            Opt[string] `json:"name"`
	Company         Opt[string] `json:"company"`
	Country         Opt[string] `json:"country"`
	Email           Opt[string] `json:"email"`
	Phone           Opt[string] `json:"phone"`
	Notes           Opt[string] `json:"notes"`
	TelegramAllowed Opt[bool]   `json:"telegram_allowed"`
}

// ListClients returns every client by name.
func (s *Store) ListClients(ctx context.Context) ([]Client, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+clientCols+` FROM clients c ORDER BY lower(c.name)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Client{}
	for rows.Next() {
		c, err := scanClient(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ClientByID loads a client.
func (s *Store) ClientByID(ctx context.Context, id int64) (Client, error) {
	return scanClient(s.pool.QueryRow(ctx, `SELECT `+clientCols+` FROM clients c WHERE c.id = $1`, id))
}

// CreateClient inserts a client; name is required by the caller.
func (s *Store) CreateClient(ctx context.Context, in ClientInput) (Client, error) {
	var id int64
	kind := val(in.Kind)
	if kind == "" {
		kind = "client"
	}
	err := s.pool.QueryRow(ctx, `INSERT INTO clients (name, company, country, email, phone, notes, telegram_allowed, kind)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`,
		val(in.Name), val(in.Company), val(in.Country), val(in.Email), val(in.Phone), val(in.Notes), val(in.TelegramAllowed), kind).Scan(&id)
	if err != nil {
		return Client{}, mapErr(err)
	}
	return s.ClientByID(ctx, id)
}

// UpdateClient applies a patch. Turning Telegram off also forgets the chat.
func (s *Store) UpdateClient(ctx context.Context, id int64, in ClientInput) error {
	var u updater
	addReq(&u, "kind", in.Kind)
	addReq(&u, "name", in.Name)
	addReq(&u, "company", in.Company)
	addReq(&u, "country", in.Country)
	addReq(&u, "email", in.Email)
	addReq(&u, "phone", in.Phone)
	addReq(&u, "notes", in.Notes)
	addReq(&u, "telegram_allowed", in.TelegramAllowed)
	if in.TelegramAllowed.Set && in.TelegramAllowed.Value != nil && !*in.TelegramAllowed.Value {
		u.sets = append(u.sets, "telegram_chat_id = NULL")
	}
	return u.exec(ctx, s.pool, "clients", id)
}

// DeleteClient removes a client; its projects stay, without a client.
func (s *Store) DeleteClient(ctx context.Context, id int64) error {
	return execOne(ctx, s.pool, `DELETE FROM clients WHERE id = $1`, id)
}

// val returns the zero value for an unset or null Opt.
func val[T any](o Opt[T]) T {
	var zero T
	if o.Value == nil {
		return zero
	}
	return *o.Value
}
