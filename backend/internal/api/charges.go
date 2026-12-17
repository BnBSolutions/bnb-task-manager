package api

import (
	"net/http"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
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

func (s *Server) handleCreateCharge(w http.ResponseWriter, r *http.Request, _ store.User) {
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
	writeJSON(w, http.StatusCreated, map[string]int64{"id": cid})
}

func (s *Server) handleUpdateCharge(w http.ResponseWriter, r *http.Request, _ store.User) {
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
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleDeleteCharge(w http.ResponseWriter, r *http.Request, _ store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.store.DeleteCharge(r.Context(), id); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
