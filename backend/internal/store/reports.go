package store

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// ReportDay is one day in a report.
type ReportDay struct {
	Date           string `json:"date"`
	PlannedMinutes int    `json:"planned_minutes"`
	PlannedTasks   int    `json:"planned_tasks"`
	DoneTasks      int    `json:"done_tasks"`
	DoneMinutes    int    `json:"done_minutes"`
	LateTasks      int    `json:"late_tasks"`
}

// Debt is what a client still owes for a project.
type Debt struct {
	ProjectID      int64   `json:"project_id"`
	ProjectName    string  `json:"project_name"`
	ClientName     *string `json:"client_name"`
	Currency       string  `json:"currency"`
	PriceCents     int64   `json:"price_cents"`
	PaidCents      int64   `json:"paid_cents"`
	RemainingCents int64   `json:"remaining_cents"`
	PaymentDue     *string `json:"payment_due"`
	Overdue        bool    `json:"overdue"`
}

// Report summarises work and money for a period.
type Report struct {
	From          string           `json:"from"`
	To            string           `json:"to"`
	Days          []ReportDay      `json:"days"`
	DoneTasks     []Task           `json:"done_tasks"`
	LateTasks     []Task           `json:"late_tasks"`
	Debts         []Debt           `json:"debts"`
	ReceivedCents map[string]int64 `json:"received_cents"`
}

// lateCond is true for a task that was not finished by its planned day
// (or by its deadline when it has no planned day). Needs $1 = today, $4 = time zone.
const lateCond = `(t.status IN ('todo', 'in_progress', 'done') AND COALESCE(t.planned_date, t.deadline) IS NOT NULL AND (
	(t.status <> 'done' AND COALESCE(t.planned_date, t.deadline) < $1::date) OR
	(t.status = 'done' AND (t.done_at AT TIME ZONE $4)::date > COALESCE(t.planned_date, t.deadline))))`

// BuildReport computes a report for [from, to] in the given time zone.
func (s *Store) BuildReport(ctx context.Context, today, from, to, tz string, assigneeID int64) (Report, error) {
	r := Report{From: from, To: to, ReceivedCents: map[string]int64{}}
	// $1 today, $2 from, $3 to, $4 tz, $5 assignee (0 = all)
	args := []any{today, from, to, tz, assigneeID}
	const who = ` AND ($5 = 0 OR t.assignee_id = $5)`

	rows, err := s.pool.Query(ctx, `
		WITH days AS (SELECT d::date AS day FROM generate_series($2::date, $3::date, interval '1 day') d)
		SELECT to_char(days.day, 'YYYY-MM-DD'),
			COALESCE((SELECT sum(t.estimate_minutes) FROM tasks t WHERE t.planned_date = days.day
				AND t.status IN ('todo', 'in_progress', 'done')`+who+`), 0),
			(SELECT count(*) FROM tasks t WHERE t.planned_date = days.day
				AND t.status IN ('todo', 'in_progress', 'done')`+who+`),
			(SELECT count(*) FROM tasks t WHERE t.status = 'done' AND (t.done_at AT TIME ZONE $4)::date = days.day`+who+`),
			COALESCE((SELECT sum(t.estimate_minutes) FROM tasks t WHERE t.status = 'done'
				AND (t.done_at AT TIME ZONE $4)::date = days.day`+who+`), 0),
			(SELECT count(*) FROM tasks t WHERE COALESCE(t.planned_date, t.deadline) = days.day AND `+lateCond+who+`)
		FROM days ORDER BY days.day`, args...)
	if err != nil {
		return r, mapErr(err)
	}
	r.Days, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (ReportDay, error) {
		var d ReportDay
		err := row.Scan(&d.Date, &d.PlannedMinutes, &d.PlannedTasks, &d.DoneTasks, &d.DoneMinutes, &d.LateTasks)
		return d, err
	})
	if err != nil {
		return r, err
	}

	if r.DoneTasks, err = s.reportTasks(ctx, `t.status = 'done' AND (t.done_at AT TIME ZONE $4)::date BETWEEN $2::date AND $3::date`+who+
		` ORDER BY t.done_at`, args); err != nil {
		return r, err
	}
	if r.LateTasks, err = s.reportTasks(ctx, `COALESCE(t.planned_date, t.deadline) BETWEEN $2::date AND $3::date AND `+lateCond+who+
		` ORDER BY COALESCE(t.planned_date, t.deadline), t.id`, args); err != nil {
		return r, err
	}

	if r.Debts, err = s.Debts(ctx, today); err != nil {
		return r, err
	}

	rows, err = s.pool.Query(ctx, `SELECT p.currency, sum(pm.amount_cents) FROM payments pm JOIN projects p ON p.id = pm.project_id
		WHERE pm.paid_on BETWEEN $1::date AND $2::date GROUP BY p.currency`, from, to)
	if err != nil {
		return r, mapErr(err)
	}
	defer rows.Close()
	for rows.Next() {
		var cur string
		var sum int64
		if err := rows.Scan(&cur, &sum); err != nil {
			return r, err
		}
		r.ReceivedCents[cur] = sum
	}
	return r, rows.Err()
}

func (s *Store) reportTasks(ctx context.Context, where string, args []any) ([]Task, error) {
	rows, err := s.pool.Query(ctx, taskSelect+` WHERE `+where, args...)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := []Task{}
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// Debts returns every project whose client still owes money, earliest due date first.
func (s *Store) Debts(ctx context.Context, today string) ([]Debt, error) {
	rows, err := s.pool.Query(ctx, `SELECT p.id, p.name, c.name, p.currency, p.price_cents, COALESCE(pay.paid, 0),
			to_char(p.payment_due, 'YYYY-MM-DD'), p.payment_due < $1::date
		FROM projects p
		LEFT JOIN clients c ON c.id = p.client_id
		LEFT JOIN LATERAL (SELECT sum(amount_cents) AS paid FROM payments WHERE project_id = p.id) pay ON true
		WHERE p.price_cents > COALESCE(pay.paid, 0)
		ORDER BY p.payment_due NULLS LAST, p.name`, today)
	if err != nil {
		return nil, mapErr(err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Debt, error) {
		var d Debt
		var overdue *bool
		err := row.Scan(&d.ProjectID, &d.ProjectName, &d.ClientName, &d.Currency, &d.PriceCents, &d.PaidCents, &d.PaymentDue, &overdue)
		d.RemainingCents = d.PriceCents - d.PaidCents
		d.Overdue = overdue != nil && *overdue
		return d, err
	})
}
