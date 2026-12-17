package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// Stages in the order a project goes through them.
var Stages = []string{"tz", "production", "deploy", "testing", "handover", "maintenance"}

// Project is a site or app built for a client, with computed progress and money totals.
type Project struct {
	ID             int64     `json:"id"`
	ClientID       *int64    `json:"client_id"`
	ClientName     *string   `json:"client_name"`
	Name           string    `json:"name"`
	Kinds          []string  `json:"kinds"`
	OwnProduct     bool      `json:"own_product"`
	Country        string    `json:"country"`
	Description    string    `json:"description"`
	Deadline       *string   `json:"deadline"`
	PriceCents     int64     `json:"price_cents"`
	Currency       string    `json:"currency"`
	PaymentDue     *string   `json:"payment_due"`
	MonthlyCents   int64     `json:"monthly_cents"` // sum of the charges running this month
	BilledCents    int64     `json:"billed_cents"`  // price + every monthly charge billed so far
	NextDue        *string   `json:"next_due"`      // date of the oldest obligation not yet paid
	Overdue        bool      `json:"overdue"`
	Stage          string    `json:"stage"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	PaidCents      int64     `json:"paid_cents"`
	RemainingCents int64     `json:"remaining_cents"`
	TasksTotal     int       `json:"tasks_total"`
	TasksDone      int       `json:"tasks_done"`
	MinutesTotal   int       `json:"minutes_total"`
	MinutesDone    int       `json:"minutes_done"`
	Progress       int       `json:"progress"`
	LateTasks      int       `json:"late_tasks"`
	OpenQuestions  int       `json:"open_questions"`
	Proposals      int       `json:"proposals"`
}

// projectSelect needs $1 = today's local date (YYYY-MM-DD).
const projectSelect = `SELECT p.id, p.client_id, c.name, p.name, p.kinds, p.own_product, p.country, p.description,
	` + "to_char(p.deadline, 'YYYY-MM-DD')" + `, p.price_cents, p.currency, ` + "to_char(p.payment_due, 'YYYY-MM-DD')" + `,
	p.stage, p.status, p.created_at, p.updated_at,
	COALESCE(pay.paid, 0),
	COALESCE(t.total, 0), COALESCE(t.done, 0), COALESCE(t.minutes_total, 0), COALESCE(t.minutes_done, 0),
	COALESCE(t.late, 0), COALESCE(t.proposals, 0),
	(SELECT count(*) FROM messages m WHERE m.project_id = p.id AND m.is_question AND NOT m.resolved)
FROM projects p
LEFT JOIN clients c ON c.id = p.client_id
LEFT JOIN LATERAL (SELECT sum(amount_cents) AS paid FROM payments WHERE project_id = p.id) pay ON true
LEFT JOIN LATERAL (
	SELECT count(*) FILTER (WHERE status IN ('todo', 'in_progress', 'done')) AS total,
	       count(*) FILTER (WHERE status = 'done') AS done,
	       sum(estimate_minutes) FILTER (WHERE status IN ('todo', 'in_progress', 'done')) AS minutes_total,
	       sum(estimate_minutes) FILTER (WHERE status = 'done') AS minutes_done,
	       count(*) FILTER (WHERE status IN ('todo', 'in_progress')
	           AND (planned_date < $1::date OR deadline < $1::date)) AS late,
	       count(*) FILTER (WHERE status = 'proposed') AS proposals
	FROM tasks WHERE project_id = p.id) t ON true`

func scanProject(row pgx.Row) (Project, error) {
	var p Project
	err := row.Scan(&p.ID, &p.ClientID, &p.ClientName, &p.Name, &p.Kinds, &p.OwnProduct, &p.Country, &p.Description,
		&p.Deadline, &p.PriceCents, &p.Currency, &p.PaymentDue, &p.Stage, &p.Status, &p.CreatedAt, &p.UpdatedAt,
		&p.PaidCents, &p.TasksTotal, &p.TasksDone, &p.MinutesTotal, &p.MinutesDone, &p.LateTasks, &p.Proposals,
		&p.OpenQuestions)
	if err != nil {
		return p, mapErr(err)
	}
	p.Progress = progress(p.TasksDone, p.TasksTotal, p.MinutesDone, p.MinutesTotal)
	return p, nil
}

// progress prefers estimated time, and falls back to task count when nothing is estimated.
func progress(done, total, minutesDone, minutesTotal int) int {
	if minutesTotal > 0 {
		return minutesDone * 100 / minutesTotal
	}
	if total > 0 {
		return done * 100 / total
	}
	return 0
}

// ListProjects returns projects, active ones first. status may be empty for all.
func (s *Store) ListProjects(ctx context.Context, today, status string) ([]Project, error) {
	rows, err := s.pool.Query(ctx, projectSelect+`
		WHERE ($2 = '' OR p.status = $2)
		ORDER BY CASE p.status WHEN 'active' THEN 0 WHEN 'paused' THEN 1 ELSE 2 END,
		         p.deadline NULLS LAST, p.id DESC`, today, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Project{}
	for rows.Next() {
		p, err := scanProject(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	charges, err := s.chargesByProject(ctx, 0)
	if err != nil {
		return nil, err
	}
	periods, err := s.periodPayments(ctx, 0)
	if err != nil {
		return nil, err
	}
	for i := range out {
		out[i].applyBilling(today, charges[out[i].ID], periods[out[i].ID])
	}
	return out, nil
}

// ProjectByID loads one project.
func (s *Store) ProjectByID(ctx context.Context, today string, id int64) (Project, error) {
	p, err := scanProject(s.pool.QueryRow(ctx, projectSelect+` WHERE p.id = $2`, today, id))
	if err != nil {
		return p, err
	}
	charges, err := s.chargesByProject(ctx, id)
	if err != nil {
		return p, err
	}
	periods, err := s.periodPayments(ctx, id)
	if err != nil {
		return p, err
	}
	p.applyBilling(today, charges[id], periods[id])
	return p, nil
}

// ProjectInput holds the editable project fields.
type ProjectInput struct {
	ClientID    Opt[int64]    `json:"client_id"`
	Name        Opt[string]   `json:"name"`
	Kinds       Opt[[]string] `json:"kinds"`
	OwnProduct  Opt[bool]     `json:"own_product"`
	Country     Opt[string]   `json:"country"`
	Description Opt[string]   `json:"description"`
	Deadline    Opt[string]   `json:"deadline"`
	PriceCents  Opt[int64]    `json:"price_cents"`
	Currency    Opt[string]   `json:"currency"`
	PaymentDue  Opt[string]   `json:"payment_due"`
	Stage       Opt[string]   `json:"stage"`
	Status      Opt[string]   `json:"status"`
}

// CreateProject inserts a project and returns its id.
func (s *Store) CreateProject(ctx context.Context, in ProjectInput) (int64, error) {
	kinds, stage, status, currency := val(in.Kinds), val(in.Stage), val(in.Status), val(in.Currency)
	if len(kinds) == 0 {
		kinds = []string{"site"}
	}
	if stage == "" {
		stage = "tz"
	}
	if status == "" {
		status = "active"
	}
	if currency == "" {
		currency = "EUR"
	}

	var id int64
	err := s.pool.QueryRow(ctx, `INSERT INTO projects
		(client_id, name, kinds, country, description, deadline, price_cents, currency, payment_due, stage, status, own_product)
		VALUES ($1, $2, $3, $4, $5, $6::date, $7, $8, $9::date, $10, $11, $12) RETURNING id`,
		in.ClientID.Value, val(in.Name), kinds, val(in.Country), val(in.Description), in.Deadline.Value,
		val(in.PriceCents), currency, in.PaymentDue.Value, stage, status, val(in.OwnProduct)).Scan(&id)
	return id, mapErr(err)
}

// UpdateProject applies a patch.
func (s *Store) UpdateProject(ctx context.Context, id int64, in ProjectInput) error {
	var u updater
	addOpt(&u, "client_id", in.ClientID)
	addReq(&u, "name", in.Name)
	addReq(&u, "kinds", in.Kinds)
	addReq(&u, "own_product", in.OwnProduct)
	addReq(&u, "country", in.Country)
	addReq(&u, "description", in.Description)
	addOpt(&u, "deadline", in.Deadline)
	addReq(&u, "price_cents", in.PriceCents)
	addReq(&u, "currency", in.Currency)
	addOpt(&u, "payment_due", in.PaymentDue)
	addReq(&u, "stage", in.Stage)
	addReq(&u, "status", in.Status)
	if u.empty() {
		return nil
	}
	return u.exec(ctx, s.pool, "projects", id, "updated_at = now()")
}

// DeleteProject removes a project with its tasks, files and messages.
func (s *Store) DeleteProject(ctx context.Context, id int64) error {
	return execOne(ctx, s.pool, `DELETE FROM projects WHERE id = $1`, id)
}

// Payment is money received for a project.
type Payment struct {
	ID          int64     `json:"id"`
	ProjectID   int64     `json:"project_id"`
	Kind        string    `json:"kind"`
	AmountCents int64     `json:"amount_cents"`
	PaidOn      string    `json:"paid_on"`
	ChargeID    *int64    `json:"charge_id"`
	Period      *string   `json:"period"`
	Note        string    `json:"note"`
	CreatedAt   time.Time `json:"created_at"`
}

// ListPayments returns a project's payments, newest first.
func (s *Store) ListPayments(ctx context.Context, projectID int64) ([]Payment, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, project_id, kind, amount_cents, to_char(paid_on, 'YYYY-MM-DD'), note, created_at,
			charge_id, to_char(period, 'YYYY-MM-DD')
		FROM payments WHERE project_id = $1 ORDER BY paid_on DESC, id DESC`, projectID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Payment, error) {
		var p Payment
		err := r.Scan(&p.ID, &p.ProjectID, &p.Kind, &p.AmountCents, &p.PaidOn, &p.Note, &p.CreatedAt, &p.ChargeID, &p.Period)
		return p, err
	})
}

// CreatePayment records a payment.
func (s *Store) CreatePayment(ctx context.Context, p Payment) (Payment, error) {
	err := s.pool.QueryRow(ctx, `INSERT INTO payments (project_id, kind, amount_cents, paid_on, note, charge_id, period)
		VALUES ($1, $2, $3, $4::date, $5, $6, $7::date) RETURNING id, to_char(paid_on, 'YYYY-MM-DD'), created_at`,
		p.ProjectID, p.Kind, p.AmountCents, p.PaidOn, p.Note, p.ChargeID, p.Period).Scan(&p.ID, &p.PaidOn, &p.CreatedAt)
	return p, mapErr(err)
}

// DeletePayment removes a payment.
func (s *Store) DeletePayment(ctx context.Context, id int64) error {
	return execOne(ctx, s.pool, `DELETE FROM payments WHERE id = $1`, id)
}

// ShareLink gives one client access to one project.
type ShareLink struct {
	ID         int64      `json:"id"`
	ProjectID  int64      `json:"project_id"`
	ClientID   *int64     `json:"client_id"`
	ClientName *string    `json:"client_name"`
	Token      string     `json:"token"`
	Access     string     `json:"access"`
	Label      string     `json:"label"`
	RevokedAt  *time.Time `json:"revoked_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

const shareCols = `s.id, s.project_id, s.client_id, c.name, s.token, s.access, s.label, s.revoked_at, s.created_at`

func scanShare(row pgx.Row) (ShareLink, error) {
	var l ShareLink
	err := row.Scan(&l.ID, &l.ProjectID, &l.ClientID, &l.ClientName, &l.Token, &l.Access, &l.Label, &l.RevokedAt, &l.CreatedAt)
	return l, mapErr(err)
}

// ListShareLinks returns a project's links, live ones first.
func (s *Store) ListShareLinks(ctx context.Context, projectID int64) ([]ShareLink, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+shareCols+` FROM share_links s LEFT JOIN clients c ON c.id = s.client_id
		WHERE s.project_id = $1 ORDER BY s.revoked_at NULLS FIRST, s.id DESC`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ShareLink{}
	for rows.Next() {
		l, err := scanShare(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// CreateShareLink inserts a link.
func (s *Store) CreateShareLink(ctx context.Context, l ShareLink) (int64, error) {
	var id int64
	err := s.pool.QueryRow(ctx, `INSERT INTO share_links (project_id, client_id, token, access, label)
		VALUES ($1, $2, $3, $4, $5) RETURNING id`, l.ProjectID, l.ClientID, l.Token, l.Access, l.Label).Scan(&id)
	return id, mapErr(err)
}

// ShareLinkByToken loads a link that has not been revoked.
func (s *Store) ShareLinkByToken(ctx context.Context, token string) (ShareLink, error) {
	return scanShare(s.pool.QueryRow(ctx, `SELECT `+shareCols+` FROM share_links s LEFT JOIN clients c ON c.id = s.client_id
		WHERE s.token = $1 AND s.revoked_at IS NULL`, token))
}

// RevokeShareLink turns a link off for good.
func (s *Store) RevokeShareLink(ctx context.Context, id int64) error {
	return execOne(ctx, s.pool, `UPDATE share_links SET revoked_at = now() WHERE id = $1 AND revoked_at IS NULL`, id)
}
