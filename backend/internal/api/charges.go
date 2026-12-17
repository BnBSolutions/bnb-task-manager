package api

// Monthly charges on a project (API, hosting...) and marking one month as paid.

import (
	"fmt"
	"net/http"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/telegram"
)

func validateCharge(in store.ChargeInput, creating bool) error {
	if creating && (!in.AmountCents.Set || !in.StartDate.Set) {
		return invalid("charge_incomplete", "amount and start date are required")
	}
	if in.AmountCents.Set && (in.AmountCents.Value == nil || *in.AmountCents.Value <= 0) {
		return invalid("bad_amount", "amount must be positive")
	}
	if in.BillingDay.Set && (in.BillingDay.Value == nil || *in.BillingDay.Value < 1 || *in.BillingDay.Value > 28) {
		return invalid("bad_billing_day", "billing day must be 1-28")
	}
	if in.StartDate.Set && in.StartDate.Value == nil {
		return invalid("bad_date", "start date is required")
	}
	return firstErr(
		checkRequired("name", in.Name, creating),
		checkDate("start_date", in.StartDate),
		checkDate("end_date", in.EndDate),
	)
}

func (s *Server) handleCreateCharge(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in store.ChargeInput
	if err := decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := validateCharge(in, true); err != nil {
		s.fail(w, r, err)
		return
	}
	cid, err := s.store.CreateCharge(r.Context(), id, in)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if pn, err := s.store.ProjectName(r.Context(), id); err == nil {
		s.notify.Activity(u, telegram.CatMoney, "charge_added", pn.ProjectName, *in.Name.Value, money(*in.AmountCents.Value, pn.Currency))
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"id": cid})
}

func (s *Server) handleUpdateCharge(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in store.ChargeInput
	if err := decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := validateCharge(in, false); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.store.UpdateCharge(r.Context(), id, in); err != nil {
		s.fail(w, r, err)
		return
	}
	if c, err := s.store.ChargeByID(r.Context(), id); err == nil {
		if pn, err := s.store.ProjectName(r.Context(), c.ProjectID); err == nil {
			if in.EndDate.Set && in.EndDate.Value != nil && !in.Name.Set && !in.AmountCents.Set {
				s.notify.Activity(u, telegram.CatMoney, "charge_stopped", c.Name, pn.ProjectName, telegram.Date(*in.EndDate.Value))
			} else {
				s.notify.Activity(u, telegram.CatMoney, "charge_edited", c.Name, pn.ProjectName)
			}
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleDeleteCharge(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	c, err := s.store.ChargeByID(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.store.DeleteCharge(r.Context(), id); err != nil {
		s.fail(w, r, err)
		return
	}
	if pn, err := s.store.ProjectName(r.Context(), c.ProjectID); err == nil {
		s.notify.Activity(u, telegram.CatMoney, "charge_deleted", c.Name, pn.ProjectName)
	}
	w.WriteHeader(http.StatusNoContent)
}

// handlePayChargeMonth records the payment of one month of a monthly charge.
func (s *Server) handlePayChargeMonth(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		Period string `json:"period"`
		PaidOn string `json:"paid_on"`
	}
	if err := decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	c, err := s.store.ChargeByID(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	today := s.today()
	months, err := s.store.ChargeMonths(r.Context(), today, c.ProjectID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var month *store.ChargeMonth
	for i := range months {
		if months[i].ChargeID == id && months[i].Period == in.Period {
			month = &months[i]
		}
	}
	if month == nil {
		s.fail(w, r, invalid("bad_period", "not a billing month of this charge"))
		return
	}
	if month.PaymentID != nil {
		s.fail(w, r, invalid("already_paid", "this month is already marked paid"))
		return
	}
	if in.PaidOn == "" {
		in.PaidOn = today
	}
	if err := checkDate("paid_on", store.Of(in.PaidOn)); err != nil {
		s.fail(w, r, err)
		return
	}
	period := in.Period
	p, err := s.store.CreatePayment(r.Context(), store.Payment{
		ProjectID: c.ProjectID, Kind: "payment", AmountCents: c.AmountCents, PaidOn: in.PaidOn,
		Note: fmt.Sprintf("%s · %s", c.Name, in.Period[:7]), ChargeID: &id, Period: &period,
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if pn, err := s.store.ProjectName(r.Context(), c.ProjectID); err == nil {
		month := in.Period[5:7] + "." + in.Period[:4]
		s.notify.Activity(u, telegram.CatMoney, "month_paid", pn.ProjectName, c.Name, month, money(c.AmountCents, pn.Currency))
	}
	writeJSON(w, http.StatusCreated, p)
}
