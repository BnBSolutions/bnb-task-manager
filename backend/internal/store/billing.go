package store

// Billing rules: what a project's client owes and when. The one-time price, monthly charges (one
// obligation per month) and priced tasks (extra work, owed once done) are paid oldest first;
// a payment tied to a month pays that month. See applyBilling.

import (
	"context"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
)

// MonthlyCharge is a recurring monthly amount on a project (API, hosting, support...).
type MonthlyCharge struct {
	ID          int64   `json:"id"`
	ProjectID   int64   `json:"project_id"`
	Name        string  `json:"name"`
	AmountCents int64   `json:"amount_cents"`
	BillingDay  int     `json:"billing_day"`
	StartDate   string  `json:"start_date"`
	EndDate     *string `json:"end_date"`
}

// MonthlyDates returns one date per month, on billingDay, from the first such
// date on or after start, up to and including until.
func MonthlyDates(start time.Time, billingDay int, until time.Time) []time.Time {
	d := time.Date(start.Year(), start.Month(), billingDay, 0, 0, 0, 0, time.UTC)
	if d.Before(start) {
		d = d.AddDate(0, 1, 0)
	}
	var out []time.Time
	for !d.After(until) && len(out) < 1200 {
		out = append(out, d)
		d = d.AddDate(0, 1, 0)
	}
	return out
}

// ChargeMonth is one billing month of a monthly charge and whether it is paid.
type ChargeMonth struct {
	ChargeID    int64  `json:"charge_id"`
	ChargeName  string `json:"charge_name"`
	Period      string `json:"period"` // the billing date
	AmountCents int64  `json:"amount_cents"`
	PaidCents   int64  `json:"paid_cents"`
	Paid        bool   `json:"paid"`
	Upcoming    bool   `json:"upcoming"` // billing date not reached yet
	PaymentID   *int64 `json:"payment_id"`
}

// PeriodPayment is the money recorded for one month of one charge.
type PeriodPayment struct {
	ChargeID  int64
	Period    string
	Cents     int64
	PaymentID int64
}

type periodKey struct {
	charge int64
	period string
}

type obligation struct {
	due        string // "" = no due date
	amount     int64
	chargeID   int64
	chargeName string // 0 = the one-time price
	upcoming   bool
	covered    int64
}

// applyBilling computes what the client owes and returns every billing month.
//
// Obligations are the one-time price (due on payment_due), every priced task
// that is done (extra work, due the day it was done) and every monthly
// charge whose billing date has come. A payment tied to a month pays that
// month; other payments cover the oldest obligations first. The first
// obligation not fully covered gives next_due, and the client is late once
// that date has passed. The next upcoming month is also listed, so it can be
// paid in advance.
func (p *Project) applyBilling(today string, charges []MonthlyCharge, periods []PeriodPayment) []ChargeMonth {
	now, err := time.Parse(time.DateOnly, today)
	if err != nil {
		return nil
	}
	tied := map[periodKey]PeriodPayment{}
	var tiedTotal int64
	for _, pp := range periods {
		tied[periodKey{pp.ChargeID, pp.Period}] = pp
		tiedTotal += pp.Cents
	}

	var obs []obligation
	if p.PriceCents > 0 {
		due := ""
		if p.PaymentDue != nil {
			due = *p.PaymentDue
		}
		obs = append(obs, obligation{due: due, amount: p.PriceCents})
	}
	p.ExtrasCents, p.ExtrasBilled = 0, 0
	for _, e := range p.extras {
		p.ExtrasCents += e.PriceCents
		if e.DoneOn != nil {
			p.ExtrasBilled += e.PriceCents
			obs = append(obs, obligation{due: *e.DoneOn, amount: e.PriceCents})
		}
	}
	p.MonthlyCents = 0
	for _, c := range charges {
		start, err := time.Parse(time.DateOnly, c.StartDate)
		if err != nil {
			continue
		}
		until := now.AddDate(0, 1, 0) // one month ahead, for the upcoming month
		for _, d := range MonthlyDates(start, c.BillingDay, until) {
			ds := d.Format(time.DateOnly)
			if c.EndDate != nil && ds > *c.EndDate {
				break
			}
			upcoming := ds > today
			obs = append(obs, obligation{due: ds, amount: c.AmountCents, chargeID: c.ID, chargeName: c.Name, upcoming: upcoming})
			if upcoming {
				break
			}
		}
		if !start.After(now) && (c.EndDate == nil || *c.EndDate >= today) {
			p.MonthlyCents += c.AmountCents
		}
	}
	// Dated obligations by date; an undated price goes last.
	sort.SliceStable(obs, func(i, j int) bool {
		a, b := obs[i].due, obs[j].due
		if a == "" || b == "" {
			return a != "" && b == ""
		}
		return a < b
	})

	// Tied payments first, then the free money from the oldest obligation on.
	for i := range obs {
		if obs[i].chargeID != 0 {
			if pp, ok := tied[periodKey{obs[i].chargeID, obs[i].due}]; ok {
				obs[i].covered = min(pp.Cents, obs[i].amount)
			}
		}
	}
	free := p.PaidCents - tiedTotal
	for i := range obs {
		if obs[i].upcoming {
			continue
		}
		take := min(free, obs[i].amount-obs[i].covered)
		if take > 0 {
			obs[i].covered += take
			free -= take
		}
	}

	p.BilledCents, p.NextDue, p.Overdue = 0, nil, false
	var upcomingDue string
	months := []ChargeMonth{}
	for _, o := range obs {
		if o.chargeID != 0 {
			m := ChargeMonth{ChargeID: o.chargeID, ChargeName: o.chargeName, Period: o.due, AmountCents: o.amount, PaidCents: o.covered,
				Paid: o.covered >= o.amount, Upcoming: o.upcoming}
			if pp, ok := tied[periodKey{o.chargeID, o.due}]; ok {
				id := pp.PaymentID
				m.PaymentID = &id
			}
			months = append(months, m)
		}
		if o.upcoming {
			if o.covered < o.amount && (upcomingDue == "" || o.due < upcomingDue) {
				upcomingDue = o.due
			}
			continue
		}
		p.BilledCents += o.amount
		if p.NextDue == nil && o.covered < o.amount && o.due != "" {
			due := o.due
			p.NextDue = &due
			p.Overdue = due < today
		}
	}
	// Remaining counts only money that actually covers billed obligations.
	var coveredBilled int64
	for _, o := range obs {
		if !o.upcoming {
			coveredBilled += o.covered
		}
	}
	p.RemainingCents = p.BilledCents - coveredBilled
	if p.NextDue == nil && upcomingDue != "" {
		p.NextDue = &upcomingDue
	}
	return months
}

// chargesByProject loads monthly charges grouped by project (projectID 0 = all).
func (s *Store) chargesByProject(ctx context.Context, projectID int64) (map[int64][]MonthlyCharge, error) {
	list, err := s.ListCharges(ctx, projectID)
	if err != nil {
		return nil, err
	}
	out := map[int64][]MonthlyCharge{}
	for _, c := range list {
		out[c.ProjectID] = append(out[c.ProjectID], c)
	}
	return out, nil
}

// ListCharges returns the monthly charges of a project (projectID 0 = all projects).
func (s *Store) ListCharges(ctx context.Context, projectID int64) ([]MonthlyCharge, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, project_id, name, amount_cents, billing_day,
			to_char(start_date, 'YYYY-MM-DD'), to_char(end_date, 'YYYY-MM-DD')
		FROM monthly_charges WHERE $1 = 0 OR project_id = $1 ORDER BY start_date, id`, projectID)
	if err != nil {
		return nil, mapErr(err)
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (MonthlyCharge, error) {
		var c MonthlyCharge
		err := r.Scan(&c.ID, &c.ProjectID, &c.Name, &c.AmountCents, &c.BillingDay, &c.StartDate, &c.EndDate)
		return c, err
	})
}

// ChargeInput holds the editable fields of a monthly charge.
type ChargeInput struct {
	Name        Opt[string] `json:"name"`
	AmountCents Opt[int64]  `json:"amount_cents"`
	BillingDay  Opt[int]    `json:"billing_day"`
	StartDate   Opt[string] `json:"start_date"`
	EndDate     Opt[string] `json:"end_date"`
}

// CreateCharge adds a monthly charge to a project.
func (s *Store) CreateCharge(ctx context.Context, projectID int64, in ChargeInput) (int64, error) {
	day := val(in.BillingDay)
	if day == 0 {
		day = 1
	}
	var id int64
	err := s.pool.QueryRow(ctx, `INSERT INTO monthly_charges (project_id, name, amount_cents, billing_day, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5::date, $6::date) RETURNING id`,
		projectID, val(in.Name), val(in.AmountCents), day, val(in.StartDate), in.EndDate.Value).Scan(&id)
	return id, mapErr(err)
}

// UpdateCharge applies a patch to a monthly charge.
func (s *Store) UpdateCharge(ctx context.Context, id int64, in ChargeInput) error {
	var u updater
	addReq(&u, "name", in.Name)
	addReq(&u, "amount_cents", in.AmountCents)
	addReq(&u, "billing_day", in.BillingDay)
	addReq(&u, "start_date", in.StartDate)
	addOpt(&u, "end_date", in.EndDate)
	return u.exec(ctx, s.pool, "monthly_charges", id)
}

// DeleteCharge removes a monthly charge.
func (s *Store) DeleteCharge(ctx context.Context, id int64) error {
	return execOne(ctx, s.pool, `DELETE FROM monthly_charges WHERE id = $1`, id)
}

// periodPayments loads month-tied payments grouped by project (projectID 0 = all).
func (s *Store) periodPayments(ctx context.Context, projectID int64) (map[int64][]PeriodPayment, error) {
	rows, err := s.pool.Query(ctx, `SELECT project_id, charge_id, to_char(period, 'YYYY-MM-DD'), amount_cents, id
		FROM payments WHERE charge_id IS NOT NULL AND ($1 = 0 OR project_id = $1)`, projectID)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := map[int64][]PeriodPayment{}
	for rows.Next() {
		var pid int64
		var pp PeriodPayment
		if err := rows.Scan(&pid, &pp.ChargeID, &pp.Period, &pp.Cents, &pp.PaymentID); err != nil {
			return nil, err
		}
		out[pid] = append(out[pid], pp)
	}
	return out, rows.Err()
}

// ChargeMonths returns every billing month of a project's monthly charges.
func (s *Store) ChargeMonths(ctx context.Context, today string, projectID int64) ([]ChargeMonth, error) {
	p, err := scanProject(s.pool.QueryRow(ctx, projectSelect+` WHERE p.id = $2`, today, projectID))
	if err != nil {
		return nil, err
	}
	charges, err := s.chargesByProject(ctx, projectID)
	if err != nil {
		return nil, err
	}
	periods, err := s.periodPayments(ctx, projectID)
	if err != nil {
		return nil, err
	}
	extras, err := s.TaskExtras(ctx, projectID)
	if err != nil {
		return nil, err
	}
	p.extras = extras[projectID]
	return p.applyBilling(today, charges[projectID], periods[projectID]), nil
}

// ChargeByID loads one monthly charge.
func (s *Store) ChargeByID(ctx context.Context, id int64) (MonthlyCharge, error) {
	var c MonthlyCharge
	err := s.pool.QueryRow(ctx, `SELECT id, project_id, name, amount_cents, billing_day,
			to_char(start_date, 'YYYY-MM-DD'), to_char(end_date, 'YYYY-MM-DD')
		FROM monthly_charges WHERE id = $1`, id).Scan(&c.ID, &c.ProjectID, &c.Name, &c.AmountCents, &c.BillingDay, &c.StartDate, &c.EndDate)
	return c, mapErr(err)
}

// TaskExtra is a priced task: extra work billed on top of the project price.
type TaskExtra struct {
	TaskID     int64   `json:"task_id"`
	Title      string  `json:"title"`
	PriceCents int64   `json:"price_cents"`
	Status     string  `json:"status"`
	DoneOn     *string `json:"done_on"` // owed from this day; nil while not done
}

// TaskExtras loads the approved priced tasks grouped by project (projectID 0 = all).
func (s *Store) TaskExtras(ctx context.Context, projectID int64) (map[int64][]TaskExtra, error) {
	rows, err := s.pool.Query(ctx, `SELECT project_id, id, title, price_cents, status,
			CASE WHEN status = 'done' THEN to_char(COALESCE(done_at, updated_at), 'YYYY-MM-DD') END
		FROM tasks WHERE price_cents > 0 AND status IN ('todo', 'in_progress', 'done') AND ($1 = 0 OR project_id = $1)
		ORDER BY done_at NULLS LAST, id`, projectID)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := map[int64][]TaskExtra{}
	for rows.Next() {
		var pid int64
		var e TaskExtra
		if err := rows.Scan(&pid, &e.TaskID, &e.Title, &e.PriceCents, &e.Status, &e.DoneOn); err != nil {
			return nil, err
		}
		out[pid] = append(out[pid], e)
	}
	return out, rows.Err()
}
