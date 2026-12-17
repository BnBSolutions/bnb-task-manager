package store

// The report for a date range: work done, late tasks, debts and open partner deals.

import (
	"context"
	"slices"
	"strings"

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
	MonthlyCents   int64   `json:"monthly_cents"`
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
	PartnerDeals  []Deal           `json:"partner_deals"` // deals with money still to settle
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

	if r.PartnerDeals, err = s.openDeals(ctx); err != nil {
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
	projects, err := s.ListProjects(ctx, today, "")
	if err != nil {
		return nil, err
	}
	out := []Debt{}
	for _, p := range projects {
		if p.RemainingCents <= 0 {
			continue
		}
		out = append(out, Debt{
			ProjectID: p.ID, ProjectName: p.Name, ClientName: p.ClientName, Currency: p.Currency,
			MonthlyCents: p.MonthlyCents, PriceCents: p.BilledCents, PaidCents: p.PaidCents, RemainingCents: p.RemainingCents,
			PaymentDue: p.NextDue, Overdue: p.Overdue,
		})
	}
	slices.SortStableFunc(out, func(a, b Debt) int {
		switch {
		case a.PaymentDue == nil && b.PaymentDue == nil:
			return 0
		case a.PaymentDue == nil:
			return 1
		case b.PaymentDue == nil:
			return -1
		}
		return strings.Compare(*a.PaymentDue, *b.PaymentDue)
	})
	return out, nil
}
