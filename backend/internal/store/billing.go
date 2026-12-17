package store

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

type obligation struct {
	due    string // "" = no due date
	amount int64
}

// applyBilling computes what the client owes.
//
// Obligations are the one-time price (due on payment_due) and every monthly
// charge whose billing date has come. Payments cover the oldest obligations
// first; the first one not fully covered gives next_due, and the client is
// late once that date has passed. The next upcoming monthly date is shown as
// next_due when everything billed so far is paid.
func (p *Project) applyBilling(today string, charges []MonthlyCharge) {
	now, err := time.Parse(time.DateOnly, today)
	if err != nil {
		return
	}
	var obs []obligation
	if p.PriceCents > 0 {
		due := ""
		if p.PaymentDue != nil {
			due = *p.PaymentDue
		}
		obs = append(obs, obligation{due, p.PriceCents})
	}
	var upcoming string
	p.MonthlyCents = 0
	for _, c := range charges {
		start, err := time.Parse(time.DateOnly, c.StartDate)
		if err != nil {
			continue
		}
		until := now
		if c.EndDate != nil {
			if end, err := time.Parse(time.DateOnly, *c.EndDate); err == nil && end.Before(until) {
				until = end
			}
		}
		for _, d := range MonthlyDates(start, c.BillingDay, until) {
			obs = append(obs, obligation{d.Format(time.DateOnly), c.AmountCents})
		}
		running := !start.After(now) && (c.EndDate == nil || *c.EndDate >= today)
		if running || start.After(now) {
			if running {
				p.MonthlyCents += c.AmountCents
			}
			next := MonthlyDates(start, c.BillingDay, now.AddDate(0, 1, 0))
			for _, d := range next {
				ds := d.Format(time.DateOnly)
				if ds > today && (c.EndDate == nil || ds <= *c.EndDate) {
					if upcoming == "" || ds < upcoming {
						upcoming = ds
					}
					break
				}
			}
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
	p.BilledCents = 0
	for _, o := range obs {
		p.BilledCents += o.amount
	}
	p.RemainingCents = max(p.BilledCents-p.PaidCents, 0)
	p.NextDue, p.Overdue = nil, false
	left := p.PaidCents
	for _, o := range obs {
		if left >= o.amount {
			left -= o.amount
			continue
		}
		if o.due != "" {
			due := o.due
			p.NextDue = &due
			p.Overdue = due < today
		}
		return
	}
	if upcoming != "" {
		p.NextDue = &upcoming
	}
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
