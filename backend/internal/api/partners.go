package api

import (
	"context"
	"net/http"
	"strings"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/telegram"
)

var (
	partnerTypes = []string{"product", "referral"}
	dealModes    = []string{"receive", "owe", "percent"}
	recurrences  = []string{"once", "monthly"}
)

// validateClient checks the client fields; id is 0 when creating.
func (s *Server) validateClient(ctx context.Context, in store.ClientInput, id int64) error {
	if err := firstErr(
		checkRequired("name", in.Name, id == 0),
		checkEnum("kind", in.Kind, clientKinds),
	); err != nil {
		return err
	}
	// null partner_type is fine: the form sends it for clients.
	if in.PartnerType.Value != nil {
		if err := checkEnum("partner_type", in.PartnerType, partnerTypes); err != nil {
			return err
		}
	}
	if in.ReferredBy.Set && in.ReferredBy.Value != nil {
		ref := *in.ReferredBy.Value
		if ref == id {
			return invalid("bad_referred_by", "a client cannot refer itself")
		}
		p, err := s.store.ClientByID(ctx, ref)
		if err != nil || p.Kind != "partner" {
			return invalid("bad_referred_by", "referred_by must be a partner")
		}
	}
	return nil
}

// validateDeal checks a deal; current is the stored deal when editing.
func validateDeal(in *store.DealInput, current *store.Deal) error {
	if current == nil && (!in.PartnerID.Set || in.PartnerID.Value == nil || !in.Mode.Set) {
		return invalid("deal_incomplete", "partner and mode are required")
	}
	if err := firstErr(checkEnum("mode", in.Mode, dealModes), checkEnum("recurrence", in.Recurrence, recurrences)); err != nil {
		return err
	}
	for _, m := range []*store.Opt[string]{&in.StartMonth, &in.EndMonth} {
		if m.Set && m.Value != nil {
			v, ok := store.MonthStart(*m.Value)
			if !ok {
				return invalid("bad_month", "months are YYYY-MM")
			}
			m.Value = &v
		}
	}
	if in.Currency.Set && in.Currency.Value != nil {
		*in.Currency.Value = strings.ToUpper(strings.TrimSpace(*in.Currency.Value))
		if !currencyRe.MatchString(*in.Currency.Value) {
			return invalid("bad_currency", "currency must be a 3-letter code")
		}
	}
	if in.AmountCents.Set && (in.AmountCents.Value == nil || *in.AmountCents.Value < 0) {
		return invalid("bad_amount", "amount cannot be negative")
	}
	if in.Percent.Set && (in.Percent.Value == nil || *in.Percent.Value < 0 || *in.Percent.Value > 100) {
		return invalid("bad_percent", "percent must be between 0 and 100")
	}

	// The deal as it will be, to check the fields together.
	var d store.Deal
	if current != nil {
		d = *current
	} else {
		d.Recurrence = "once"
		if in.ProjectID.Value != nil {
			d.ProjectID = in.ProjectID.Value
		}
	}
	if in.Mode.Set {
		d.Mode = *in.Mode.Value
	}
	if in.Recurrence.Set {
		d.Recurrence = *in.Recurrence.Value
	}
	if in.StartMonth.Set {
		d.StartMonth = in.StartMonth.Value
	}
	if in.EndMonth.Set {
		d.EndMonth = in.EndMonth.Value
	}
	if in.Mode.Set {
		if d.Mode == "percent" && (in.Percent.Value == nil || *in.Percent.Value <= 0) {
			return invalid("bad_percent", "percent is required")
		}
		if d.Mode != "percent" && (in.AmountCents.Value == nil || *in.AmountCents.Value <= 0) {
			return invalid("bad_amount", "amount is required")
		}
	}
	if d.Mode == "percent" && d.ProjectID == nil {
		return invalid("percent_needs_project", "a percentage needs a project")
	}
	if d.Recurrence == "monthly" {
		if d.Mode == "percent" {
			return invalid("bad_recurrence", "a percentage cannot be monthly")
		}
		if d.StartMonth == nil {
			return invalid("start_month_required", "a monthly deal needs its first month")
		}
		if d.EndMonth != nil && *d.EndMonth < *d.StartMonth {
			return invalid("bad_month", "the last month is before the first")
		}
	}
	if current == nil && d.ProjectID == nil && in.Currency.Value == nil {
		return invalid("bad_currency", "a deal without a project needs a currency")
	}
	return nil
}

func (s *Server) handleListClientDeals(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out, err := s.store.ListDeals(r.Context(), store.DealFilter{PartnerID: id})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// handleCreateDeal adds a deal on a project (POST /api/projects/{id}/deals)
// or on its own, with an optional project_id (POST /api/deals).
func (s *Server) handleCreateDeal(w http.ResponseWriter, r *http.Request, u store.User) {
	var in store.DealInput
	if err := decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if r.PathValue("id") != "" {
		projectID, err := pathID(r)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		in.ProjectID = store.Of(projectID)
	}
	if in.ProjectID.Value != nil {
		in.Currency = store.Opt[string]{} // the project's currency applies
	}
	if err := validateDeal(&in, nil); err != nil {
		s.fail(w, r, err)
		return
	}
	partner, err := s.store.ClientByID(r.Context(), *in.PartnerID.Value)
	if err != nil || partner.Kind != "partner" {
		s.fail(w, r, invalid("bad_partner", "partner_id must be a partner"))
		return
	}
	if in.Note.Value != nil {
		*in.Note.Value = strings.TrimSpace(*in.Note.Value)
	}
	id, err := s.store.CreateDeal(r.Context(), in)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	d, err := s.store.DealByID(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.notify.Activity(u, telegram.CatMoney, "deal_added", dealProject(d), d.PartnerName, dealTerms(d))
	writeJSON(w, http.StatusCreated, d)
}

func (s *Server) handleUpdateDeal(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in store.DealInput
	if err := decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	in.PartnerID = store.Opt[int64]{} // a deal stays with its partner and project
	in.ProjectID = store.Opt[int64]{}
	in.Currency = store.Opt[string]{}
	current, err := s.store.DealByID(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := validateDeal(&in, &current); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.store.UpdateDeal(r.Context(), id, in); err != nil {
		s.fail(w, r, err)
		return
	}
	d, err := s.store.DealByID(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.notify.Activity(u, telegram.CatMoney, "deal_edited", d.PartnerName, dealProject(d), dealTerms(d))
	writeJSON(w, http.StatusOK, d)
}

func (s *Server) handleDeleteDeal(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	d, err := s.store.DealByID(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.store.DeleteDeal(r.Context(), id); err != nil {
		s.fail(w, r, err)
		return
	}
	s.notify.Activity(u, telegram.CatMoney, "deal_deleted", d.PartnerName, dealProject(d))
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleCreateDealPayment(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		AmountCents int64   `json:"amount_cents"`
		PaidOn      string  `json:"paid_on"`
		Period      *string `json:"period"` // the month it pays, on a monthly deal
		Note        string  `json:"note"`
	}
	if err := decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.AmountCents <= 0 {
		s.fail(w, r, invalid("bad_amount", "amount must be positive"))
		return
	}
	if in.PaidOn == "" {
		in.PaidOn = s.today()
	}
	if err := checkDate("paid_on", store.Opt[string]{Set: true, Value: &in.PaidOn}); err != nil {
		s.fail(w, r, err)
		return
	}
	d, err := s.store.DealByID(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if in.Period != nil {
		m, ok := store.MonthStart(*in.Period)
		if !ok || d.Recurrence != "monthly" {
			s.fail(w, r, invalid("bad_period", "period is a month of a monthly deal"))
			return
		}
		in.Period = &m
	}
	p, err := s.store.CreateDealPayment(r.Context(), store.DealPayment{
		DealID: id, AmountCents: in.AmountCents, PaidOn: in.PaidOn, Period: in.Period, Note: strings.TrimSpace(in.Note),
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	key := "deal_paid"
	if d.Mode == "receive" {
		key = "deal_received"
	}
	s.notify.Activity(u, telegram.CatMoney, key, d.PartnerName, dealProject(d), money(p.AmountCents, d.Currency))
	writeJSON(w, http.StatusCreated, p)
}

func (s *Server) handleDeleteDealPayment(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	x, err := s.store.DealPaymentSubject(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.store.DeleteDealPayment(r.Context(), id); err != nil {
		s.fail(w, r, err)
		return
	}
	var project any = x.ProjectName
	if x.ProjectID == 0 {
		project = telegram.Word("no_project")
	}
	s.notify.Activity(u, telegram.CatMoney, "deal_pay_deleted", x.Name, project, money(x.AmountCents, x.Currency))
	w.WriteHeader(http.StatusNoContent)
}
