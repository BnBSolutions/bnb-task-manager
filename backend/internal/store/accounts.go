package store

// Client and partner accounts: invites, passwords, sessions, and which projects an account may see.

import (
	"context"
	"errors"
	"time"
)

// CreateInvite stores a hashed invite token for a client's account; a new
// invite replaces any older one.
func (s *Store) CreateInvite(ctx context.Context, clientID int64, tokenHash []byte, expires time.Time) error {
	return execOne(ctx, s.pool, `UPDATE clients SET invite_hash = $2, invite_expires = $3 WHERE id = $1`,
		clientID, tokenHash, expires)
}

// ClientByInvite finds the client an unexpired invite belongs to.
func (s *Store) ClientByInvite(ctx context.Context, tokenHash []byte) (Client, error) {
	return s.clientWhere(ctx, `c.invite_hash = $1 AND c.invite_expires > now()`, tokenHash)
}

// AcceptInvite sets the password, turns the account on and uses up the invite.
// It fails with ErrConflict when another account already logs in with that e-mail.
func (s *Store) AcceptInvite(ctx context.Context, clientID int64, passwordHash string) error {
	return execOne(ctx, s.pool, `UPDATE clients SET password_hash = $2, account_active = true,
		invite_hash = NULL, invite_expires = NULL WHERE id = $1`, clientID, passwordHash)
}

// AccountByEmail finds an active account by its login e-mail, ignoring case.
func (s *Store) AccountByEmail(ctx context.Context, email string) (Client, string, error) {
	var id int64
	var hash string
	err := s.pool.QueryRow(ctx, `SELECT id, password_hash FROM clients
		WHERE account_active AND lower(email) = lower($1)`, email).Scan(&id, &hash)
	if err != nil {
		return Client{}, "", mapErr(err)
	}
	c, err := s.ClientByID(ctx, id)
	return c, hash, err
}

// AccountPasswordHash returns the stored password hash of a client.
func (s *Store) AccountPasswordHash(ctx context.Context, clientID int64) (string, error) {
	var hash *string
	err := s.pool.QueryRow(ctx, `SELECT password_hash FROM clients WHERE id = $1`, clientID).Scan(&hash)
	if err != nil {
		return "", mapErr(err)
	}
	if hash == nil {
		return "", nil
	}
	return *hash, nil
}

// SetAccountPassword changes a client's password.
func (s *Store) SetAccountPassword(ctx context.Context, clientID int64, passwordHash string) error {
	return execOne(ctx, s.pool, `UPDATE clients SET password_hash = $2 WHERE id = $1`, clientID, passwordHash)
}

// SetAccountAccess changes what the account may do, or turns it off. Turning
// it off ends every session and any pending invite.
func (s *Store) SetAccountAccess(ctx context.Context, clientID int64, access *string, active *bool) error {
	var u updater
	if access != nil {
		u.add("access", *access)
	}
	if active != nil {
		if *active {
			u.sets = append(u.sets, "account_active = (password_hash IS NOT NULL)")
		} else {
			u.sets = append(u.sets, "account_active = false", "invite_hash = NULL", "invite_expires = NULL")
		}
	}
	if err := u.exec(ctx, s.pool, "clients", clientID); err != nil {
		return err
	}
	if active != nil && !*active {
		_, err := s.pool.Exec(ctx, `DELETE FROM client_sessions WHERE client_id = $1`, clientID)
		return err
	}
	return nil
}

// CreateClientSession stores a hashed session token for a client account.
func (s *Store) CreateClientSession(ctx context.Context, tokenHash []byte, clientID int64, expires time.Time) error {
	if _, err := s.pool.Exec(ctx, `UPDATE clients SET last_login = now() WHERE id = $1`, clientID); err != nil {
		return err
	}
	_, err := s.pool.Exec(ctx, `INSERT INTO client_sessions (token_hash, client_id, expires_at) VALUES ($1, $2, $3)`,
		tokenHash, clientID, expires)
	return mapErr(err)
}

// SessionClient returns the active account a session token belongs to.
func (s *Store) SessionClient(ctx context.Context, tokenHash []byte) (Client, error) {
	var id int64
	err := s.pool.QueryRow(ctx, `SELECT c.id FROM client_sessions cs JOIN clients c ON c.id = cs.client_id
		WHERE cs.token_hash = $1 AND cs.expires_at > now() AND c.account_active`, tokenHash).Scan(&id)
	if err != nil {
		return Client{}, mapErr(err)
	}
	return s.ClientByID(ctx, id)
}

// DeleteClientSession ends one session.
func (s *Store) DeleteClientSession(ctx context.Context, tokenHash []byte) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM client_sessions WHERE token_hash = $1`, tokenHash)
	return err
}

// DeleteClientSessions ends every session of a client except keep.
func (s *Store) DeleteClientSessions(ctx context.Context, clientID int64, keep []byte) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM client_sessions WHERE client_id = $1 AND token_hash <> $2`, clientID, keep)
	return err
}

// EmailTaken reports whether an e-mail already logs in somewhere else
// (an admin, or another client's active account).
func (s *Store) EmailTaken(ctx context.Context, email string, exceptClient int64) (bool, error) {
	var taken bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE lower(email) = lower($1))
		OR EXISTS (SELECT 1 FROM clients WHERE account_active AND lower(email) = lower($1) AND id <> $2)`,
		email, exceptClient).Scan(&taken)
	return taken, err
}

func (s *Store) clientWhere(ctx context.Context, cond string, args ...any) (Client, error) {
	var id int64
	err := s.pool.QueryRow(ctx, `SELECT c.id FROM clients c WHERE `+cond, args...).Scan(&id)
	if err != nil {
		return Client{}, mapErr(err)
	}
	return s.ClientByID(ctx, id)
}

// AccountProjects returns the projects an account may open: its own
// (client_id) and, for a partner, those it has a deal on or whose client it
// brought. own is false for the second kind, which the account sees read-only.
func (s *Store) AccountProjects(ctx context.Context, today string, clientID int64) ([]Project, map[int64]bool, error) {
	all, err := s.ListProjects(ctx, today, "")
	if err != nil {
		return nil, nil, err
	}
	rows, err := s.pool.Query(ctx, `SELECT p.id, p.client_id = $1 FROM projects p
		LEFT JOIN clients c ON c.id = p.client_id
		WHERE p.client_id = $1 OR c.referred_by = $1
		   OR EXISTS (SELECT 1 FROM project_partners d WHERE d.project_id = p.id AND d.partner_id = $1)`, clientID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	own := map[int64]bool{}
	for rows.Next() {
		var id int64
		var mine *bool
		if err := rows.Scan(&id, &mine); err != nil {
			return nil, nil, err
		}
		own[id] = mine != nil && *mine
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	out := []Project{}
	for _, p := range all {
		if _, ok := own[p.ID]; ok {
			out = append(out, p)
		}
	}
	return out, own, nil
}

// ErrEmailTaken is returned when a login e-mail is already in use.
var ErrEmailTaken = errors.New("email already used by another account")

// UnlinkClientTelegram forgets a client's Telegram chat.
func (s *Store) UnlinkClientTelegram(ctx context.Context, clientID int64) error {
	return execOne(ctx, s.pool, `UPDATE clients SET telegram_chat_id = NULL WHERE id = $1`, clientID)
}

// ClientPayments returns every payment on a client's projects, newest first.
func (s *Store) ClientPayments(ctx context.Context, clientID int64) ([]ClientPayment, error) {
	rows, err := s.pool.Query(ctx, `SELECT pm.id, pm.project_id, p.name, p.currency, pm.kind, pm.amount_cents,
			to_char(pm.paid_on, 'YYYY-MM-DD'), pm.note
		FROM payments pm JOIN projects p ON p.id = pm.project_id
		WHERE p.client_id = $1 ORDER BY pm.paid_on DESC, pm.id DESC`, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ClientPayment{}
	for rows.Next() {
		var x ClientPayment
		if err := rows.Scan(&x.ID, &x.ProjectID, &x.ProjectName, &x.Currency, &x.Kind, &x.AmountCents, &x.PaidOn, &x.Note); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// ClientPayment is a payment with its project, for a client's profile.
type ClientPayment struct {
	ID          int64  `json:"id"`
	ProjectID   int64  `json:"project_id"`
	ProjectName string `json:"project_name"`
	Currency    string `json:"currency"`
	Kind        string `json:"kind"`
	AmountCents int64  `json:"amount_cents"`
	PaidOn      string `json:"paid_on"`
	Note        string `json:"note"`
}

// ClientMessages returns the newest conversation entries on a client's projects.
func (s *Store) ClientMessages(ctx context.Context, clientID int64, limit int) ([]Message, error) {
	return collectMessages(s.pool.Query(ctx, messageSelect+` WHERE p.client_id = $1 AND m.task_id IS NULL
		ORDER BY m.created_at DESC LIMIT $2`, clientID, limit))
}

// ClientFiles returns the files of a client's projects.
func (s *Store) ClientFiles(ctx context.Context, clientID int64) ([]File, error) {
	return collectFiles(s.pool.Query(ctx, fileSelect+` WHERE f.project_id IN (SELECT id FROM projects WHERE client_id = $1)
		ORDER BY f.created_at DESC`, clientID))
}

// ReferredClients returns the clients a partner brought.
func (s *Store) ReferredClients(ctx context.Context, partnerID int64) ([]Client, error) {
	all, err := s.ListClients(ctx)
	if err != nil {
		return nil, err
	}
	out := []Client{}
	for _, c := range all {
		if c.ReferredBy != nil && *c.ReferredBy == partnerID {
			out = append(out, c)
		}
	}
	return out, nil
}
