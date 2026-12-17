package store

// Partner deals and settlements: amounts due, monthly months and balances per partner.

import (
	"context"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
)

// Deal is what a partner and we owe each other, on a project or on its own.
//
// Mode "receive": the partner pays us AmountCents. Mode "owe": we pay the
// partner AmountCents. Mode "percent": the partner holds Percent of the
// project, so we owe them that share of everything the project has been paid.
// A "monthly" deal repeats its amount every month from StartMonth (until
// EndMonth, if set), and Months says which months are settled.
type Deal struct {
	ID             int64         `json:"id"`
	ProjectID      *int64        `json:"project_id"` // nil: a deal with the partner alone
	ProjectName    string        `json:"project_name"`
	OwnProduct     bool          `json:"own_product"`
	Currency       string        `json:"currency"`
	PartnerID      int64         `json:"partner_id"`
	PartnerName    string        `json:"partner_name"`
	PartnerType    *string       `json:"partner_type"`
	Mode           string        `json:"mode"`
	Recurrence     string        `json:"recurrence"`   // once | monthly
	AmountCents    int64         `json:"amount_cents"` // per month for a monthly deal
	Percent        float64       `json:"percent"`
	StartMonth     *string       `json:"start_month"` // first day of the first month
	EndMonth       *string       `json:"end_month"`
	Note           string        `json:"note"`
	ProjectPaid    int64         `json:"project_paid_cents"` // what the project earned, the base of a percentage
	DueCents       int64         `json:"due_cents"`          // the amount, the months so far, or the percentage of ProjectPaid
	PaidCents      int64         `json:"paid_cents"`         // settled so far
	RemainingCents int64         `json:"remaining_cents"`
	Months         []DealMonth   `json:"months"` // monthly deals: newest first, the next month included
	Payments       []DealPayment `json:"payments"`
	CreatedAt      time.Time     `json:"created_at"`
}

// DealMonth is one month of a monthly deal.
type DealMonth struct {
	Period    string `json:"period"` // first day of the month
	Paid      bool   `json:"paid"`
	Upcoming  bool   `json:"upcoming"`   // the month has not started yet
	PaymentID *int64 `json:"payment_id"` // the payment that names this month
}

// DealPayment is money settled on a deal: received for "receive", paid out otherwise.
type DealPayment struct {
	ID          int64     `json:"id"`
	DealID      int64     `json:"deal_id"`
	AmountCents int64     `json:"amount_cents"`
	PaidOn      string    `json:"paid_on"`
	Period      *string   `json:"period"` // the month it pays, for a monthly deal
	Note        string    `json:"note"`
	CreatedAt   time.Time `json:"created_at"`
}

// DealInput holds the editable deal fields.
type DealInput struct {
	PartnerID   Opt[int64]   `json:"partner_id"`
	ProjectID   Opt[int64]   `json:"project_id"`
	Mode        Opt[string]  `json:"mode"`
	Recurrence  Opt[string]  `json:"recurrence"`
	AmountCents Opt[int64]   `json:"amount_cents"`
	Percent     Opt[float64] `json:"percent"`
	Currency    Opt[string]  `json:"currency"`
	StartMonth  Opt[string]  `json:"start_month"`
	EndMonth    Opt[string]  `json:"end_month"`
	Note        Opt[string]  `json:"note"`
}

// DealFilter picks deals by project or by partner; zero means any.
type DealFilter struct {
	ProjectID int64
	PartnerID int64
	DealID    int64
}

const dealSelect = `SELECT d.id, d.project_id, COALESCE(p.name, ''), COALESCE(p.own_product, false),
	COALESCE(p.currency, d.currency, 'EUR'), d.partner_id, c.name, c.partner_type,
	d.mode, d.recurrence, d.amount_cents, d.percent::float8,
	to_char(d.start_month, 'YYYY-MM-DD'), to_char(d.end_month, 'YYYY-MM-DD'), d.note, d.created_at,
	COALESCE((SELECT sum(amount_cents) FROM payments WHERE project_id = d.project_id), 0),
	COALESCE((SELECT sum(amount_cents) FROM partner_payments WHERE deal_id = d.id), 0)
FROM project_partners d
LEFT JOIN projects p ON p.id = d.project_id
JOIN clients c ON c.id = d.partner_id
WHERE ($1 = 0 OR d.project_id = $1) AND ($2 = 0 OR d.partner_id = $2) AND ($3 = 0 OR d.id = $3)
ORDER BY d.project_id IS NOT NULL, lower(COALESCE(p.name, '')), lower(c.name), d.id`

// ListDeals returns deals with their totals and payments.
func (s *Store) ListDeals(ctx context.Context, f DealFilter) ([]Deal, error) {
	rows, err := s.pool.Query(ctx, dealSelect, f.ProjectID, f.PartnerID, f.DealID)
	if err != nil {
		return nil, err
	}
	deals, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Deal, error) {
		var d Deal
		err := r.Scan(&d.ID, &d.ProjectID, &d.ProjectName, &d.OwnProduct, &d.Currency, &d.PartnerID, &d.PartnerName,
			&d.PartnerType, &d.Mode, &d.Recurrence, &d.AmountCents, &d.Percent, &d.StartMonth, &d.EndMonth,
			&d.Note, &d.CreatedAt, &d.ProjectPaid, &d.PaidCents)
		d.Payments = []DealPayment{}
		d.Months = []DealMonth{}
		return d, err
	})
	if err != nil || len(deals) == 0 {
		return deals, err
	}
	ids := make([]int64, len(deals))
	byID := make(map[int64]*Deal, len(deals))
	for i := range deals {
		ids[i] = deals[i].ID
		byID[deals[i].ID] = &deals[i]
	}
	prows, err := s.pool.Query(ctx, `SELECT id, deal_id, amount_cents, to_char(paid_on, 'YYYY-MM-DD'),
		to_char(period, 'YYYY-MM-DD'), note, created_at
		FROM partner_payments WHERE deal_id = ANY($1) ORDER BY paid_on DESC, id DESC`, ids)
	if err != nil {
		return nil, err
	}
	payments, err := pgx.CollectRows(prows, func(r pgx.CollectableRow) (DealPayment, error) {
		var p DealPayment
		err := r.Scan(&p.ID, &p.DealID, &p.AmountCents, &p.PaidOn, &p.Period, &p.Note, &p.CreatedAt)
		return p, err
	})
	if err != nil {
		return nil, err
	}
	for _, p := range payments {
		byID[p.DealID].Payments = append(byID[p.DealID].Payments, p)
	}
	today := s.Today()
	for i := range deals {
		deals[i].settle(today)
	}
	return deals, nil
}

// MonthStart returns the first day of the month of a YYYY-MM-DD or YYYY-MM date.
func MonthStart(date string) (string, bool) {
	if len(date) >= 7 {
		if t, err := time.Parse("2006-01", date[:7]); err == nil {
			return t.Format(time.DateOnly), true
		}
	}
	return "", false
}

// settle computes what is due and what is left, and for a monthly deal
// which months are paid. A payment naming a month pays that month; other
// payments cover the oldest months first.
func (d *Deal) settle(today string) {
	switch {
	case d.Mode == "percent":
		d.DueCents = int64(math.Round(float64(d.ProjectPaid) * d.Percent / 100))
	case d.Recurrence == "monthly" && d.StartMonth != nil:
		d.DueCents = 0
		current, _ := MonthStart(today)
		start, err := time.Parse(time.DateOnly, *d.StartMonth)
		if err != nil {
			break
		}
		named := map[string]*DealPayment{}
		var namedTotal int64
		for i := range d.Payments {
			if p := &d.Payments[i]; p.Period != nil {
				named[*p.Period] = p
				namedTotal += p.AmountCents
			}
		}
		free := d.PaidCents - namedTotal
		var months []DealMonth
		for m := start; len(months) < 1200; m = m.AddDate(0, 1, 0) {
			ms := m.Format(time.DateOnly)
			if d.EndMonth != nil && ms > *d.EndMonth {
				break
			}
			dm := DealMonth{Period: ms, Upcoming: ms > current}
			if p, ok := named[ms]; ok {
				dm.PaymentID = &p.ID
				dm.Paid = p.AmountCents >= d.AmountCents
			}
			if !dm.Upcoming {
				d.DueCents += d.AmountCents
				if !dm.Paid && free >= d.AmountCents {
					dm.Paid = true
					free -= d.AmountCents
				}
			}
			months = append(months, dm)
			if dm.Upcoming {
				break
			}
		}
		for i, j := 0, len(months)-1; i < j; i, j = i+1, j-1 {
			months[i], months[j] = months[j], months[i]
		}
		d.Months = months
	default:
		d.DueCents = d.AmountCents
	}
	d.RemainingCents = max(d.DueCents-d.PaidCents, 0)
}

// DealByID loads one deal.
func (s *Store) DealByID(ctx context.Context, id int64) (Deal, error) {
	deals, err := s.ListDeals(ctx, DealFilter{DealID: id})
	if err != nil {
		return Deal{}, err
	}
	if len(deals) == 0 {
		return Deal{}, ErrNotFound
	}
	return deals[0], nil
}

// CreateDeal records a deal with a partner, on a project when ProjectID is set.
func (s *Store) CreateDeal(ctx context.Context, in DealInput) (int64, error) {
	var id int64
	recurrence := "once"
	if in.Recurrence.Value != nil {
		recurrence = *in.Recurrence.Value
	}
	err := s.pool.QueryRow(ctx, `INSERT INTO project_partners
		(project_id, partner_id, mode, recurrence, amount_cents, percent, currency, start_month, end_month, note)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8::date, $9::date, $10) RETURNING id`,
		in.ProjectID.Value, val(in.PartnerID), val(in.Mode), recurrence, val(in.AmountCents), val(in.Percent),
		in.Currency.Value, in.StartMonth.Value, in.EndMonth.Value, val(in.Note)).Scan(&id)
	return id, mapErr(err)
}

// UpdateDeal applies a patch. Switching mode clears the field the new mode does not use.
func (s *Store) UpdateDeal(ctx context.Context, id int64, in DealInput) error {
	var u updater
	addReq(&u, "mode", in.Mode)
	addReq(&u, "amount_cents", in.AmountCents)
	addReq(&u, "percent", in.Percent)
	addReq(&u, "note", in.Note)
	addReq(&u, "recurrence", in.Recurrence)
	addOpt(&u, "start_month", in.StartMonth)
	addOpt(&u, "end_month", in.EndMonth)
	if in.Mode.Set && in.Mode.Value != nil {
		if *in.Mode.Value == "percent" && !in.AmountCents.Set {
			u.sets = append(u.sets, "amount_cents = 0")
		}
		if *in.Mode.Value != "percent" && !in.Percent.Set {
			u.sets = append(u.sets, "percent = 0")
		}
	}
	return u.exec(ctx, s.pool, "project_partners", id)
}

// DeleteDeal removes a deal with its payments.
func (s *Store) DeleteDeal(ctx context.Context, id int64) error {
	return execOne(ctx, s.pool, `DELETE FROM project_partners WHERE id = $1`, id)
}

// CreateDealPayment records money settled on a deal.
func (s *Store) CreateDealPayment(ctx context.Context, p DealPayment) (DealPayment, error) {
	err := s.pool.QueryRow(ctx, `INSERT INTO partner_payments (deal_id, amount_cents, paid_on, period, note)
		VALUES ($1, $2, $3::date, $4::date, $5) RETURNING id, to_char(paid_on, 'YYYY-MM-DD'), created_at`,
		p.DealID, p.AmountCents, p.PaidOn, p.Period, p.Note).Scan(&p.ID, &p.PaidOn, &p.CreatedAt)
	return p, mapErr(err)
}

// DeleteDealPayment removes a settlement.
func (s *Store) DeleteDealPayment(ctx context.Context, id int64) error {
	return execOne(ctx, s.pool, `DELETE FROM partner_payments WHERE id = $1`, id)
}

// Money is an amount in cents per currency code.
type Money map[string]int64

func (m Money) orEmpty() Money {
	if m == nil {
		return Money{}
	}
	return m
}

type balance struct{ receive, owe Money }

// partnerBalances sums, per partner, what is still to receive and to pay.
func (s *Store) partnerBalances(ctx context.Context) (map[int64]balance, error) {
	deals, err := s.ListDeals(ctx, DealFilter{})
	if err != nil {
		return nil, err
	}
	out := map[int64]balance{}
	for _, d := range deals {
		if d.RemainingCents == 0 {
			continue
		}
		b := out[d.PartnerID]
		if b.receive == nil {
			b = balance{receive: Money{}, owe: Money{}}
		}
		if d.Mode == "receive" {
			b.receive[d.Currency] += d.RemainingCents
		} else {
			b.owe[d.Currency] += d.RemainingCents
		}
		out[d.PartnerID] = b
	}
	return out, nil
}

// openDeals returns the deals that still have money to settle.
func (s *Store) openDeals(ctx context.Context) ([]Deal, error) {
	deals, err := s.ListDeals(ctx, DealFilter{})
	if err != nil {
		return nil, err
	}
	out := []Deal{}
	for _, d := range deals {
		if d.RemainingCents > 0 {
			out = append(out, d)
		}
	}
	return out, nil
}
