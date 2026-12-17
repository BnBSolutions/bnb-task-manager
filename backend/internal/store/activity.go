package store

import "context"

// Subject names the thing a notification is about, read before it changes or goes away.
type Subject struct {
	ProjectID   int64
	ProjectName string
	Name        string // payment note, file name, partner name ...
	Kind        string // payment kind, file kind ...
	AmountCents int64
	Currency    string
}

// PaymentSubject describes a client payment.
func (s *Store) PaymentSubject(ctx context.Context, id int64) (Subject, error) {
	var x Subject
	err := s.pool.QueryRow(ctx, `SELECT p.id, p.name, pm.note, pm.kind, pm.amount_cents, p.currency
		FROM payments pm JOIN projects p ON p.id = pm.project_id WHERE pm.id = $1`, id).
		Scan(&x.ProjectID, &x.ProjectName, &x.Name, &x.Kind, &x.AmountCents, &x.Currency)
	return x, mapErr(err)
}

// ShareSubject describes a client link.
func (s *Store) ShareSubject(ctx context.Context, id int64) (Subject, error) {
	var x Subject
	err := s.pool.QueryRow(ctx, `SELECT p.id, p.name, s.access FROM share_links s JOIN projects p ON p.id = s.project_id
		WHERE s.id = $1`, id).Scan(&x.ProjectID, &x.ProjectName, &x.Kind)
	return x, mapErr(err)
}

// FileSubject describes an uploaded file.
func (s *Store) FileSubject(ctx context.Context, id int64) (Subject, error) {
	var x Subject
	err := s.pool.QueryRow(ctx, `SELECT p.id, p.name, f.name, f.kind FROM files f JOIN projects p ON p.id = f.project_id
		WHERE f.id = $1`, id).Scan(&x.ProjectID, &x.ProjectName, &x.Name, &x.Kind)
	return x, mapErr(err)
}

// DealPaymentSubject describes a partner settlement.
func (s *Store) DealPaymentSubject(ctx context.Context, id int64) (Subject, error) {
	var x Subject
	err := s.pool.QueryRow(ctx, `SELECT COALESCE(p.id, 0), COALESCE(p.name, ''), c.name, d.mode, pp.amount_cents,
		COALESCE(p.currency, d.currency, 'EUR')
		FROM partner_payments pp JOIN project_partners d ON d.id = pp.deal_id
		LEFT JOIN projects p ON p.id = d.project_id JOIN clients c ON c.id = d.partner_id WHERE pp.id = $1`, id).
		Scan(&x.ProjectID, &x.ProjectName, &x.Name, &x.Kind, &x.AmountCents, &x.Currency)
	return x, mapErr(err)
}

// ProjectName returns a project's name and currency.
func (s *Store) ProjectName(ctx context.Context, id int64) (Subject, error) {
	x := Subject{ProjectID: id}
	err := s.pool.QueryRow(ctx, `SELECT name, currency FROM projects WHERE id = $1`, id).Scan(&x.ProjectName, &x.Currency)
	return x, mapErr(err)
}
