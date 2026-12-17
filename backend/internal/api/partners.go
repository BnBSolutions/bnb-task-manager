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

func validateDeal(in store.DealInput, creating bool) error {
	if creating && (!in.PartnerID.Set || in.PartnerID.Value == nil || !in.Mode.Set) {
		return invalid("deal_incomplete", "partner and mode are required")
	}
	if err := checkEnum("mode", in.Mode, dealModes); err != nil {
		return err
	}
	if in.AmountCents.Set && (in.AmountCents.Value == nil || *in.AmountCents.Value < 0) {
		return invalid("bad_amount", "amount cannot be negative")
	}
	if in.Percent.Set && (in.Percent.Value == nil || *in.Percent.Value < 0 || *in.Percent.Value > 100) {
		return invalid("bad_percent", "percent must be between 0 and 100")
	}
	if in.Mode.Set {
		mode := *in.Mode.Value
		if mode == "percent" && (in.Percent.Value == nil || *in.Percent.Value <= 0) {
			return invalid("bad_percent", "percent is required")
		}
		if mode != "percent" && (in.AmountCents.Value == nil || *in.AmountCents.Value <= 0) {
			return invalid("bad_amount", "amount is required")
		}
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

func (s *Server) handleCreateDeal(w http.ResponseWriter, r *http.Request, u store.User) {
	projectID, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in store.DealInput
	if err := decode(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := validateDeal(in, true); err != nil {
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
	id, err := s.store.CreateDeal(r.Context(), projectID, in)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	d, err := s.store.DealByID(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.notify.Activity(u, telegram.CatMoney, "deal_added", d.ProjectName, d.PartnerName, dealTerms(d))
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
	in.PartnerID = store.Opt[int64]{} // a deal stays with its partner
	if err := validateDeal(in, false); err != nil {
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
	s.notify.Activity(u, telegram.CatMoney, "deal_edited", d.PartnerName, d.ProjectName, dealTerms(d))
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
	s.notify.Activity(u, telegram.CatMoney, "deal_deleted", d.PartnerName, d.ProjectName)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleCreateDealPayment(w http.ResponseWriter, r *http.Request, u store.User) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in struct {
		AmountCents int64  `json:"amount_cents"`
		PaidOn      string `json:"paid_on"`
		Note        string `json:"note"`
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
	p, err := s.store.CreateDealPayment(r.Context(), store.DealPayment{
		DealID: id, AmountCents: in.AmountCents, PaidOn: in.PaidOn, Note: strings.TrimSpace(in.Note),
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	key := "deal_paid"
	if d.Mode == "receive" {
		key = "deal_received"
	}
	s.notify.Activity(u, telegram.CatMoney, key, d.PartnerName, d.ProjectName, money(p.AmountCents, d.Currency))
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
	s.notify.Activity(u, telegram.CatMoney, "deal_pay_deleted", x.Name, x.ProjectName, money(x.AmountCents, x.Currency))
	w.WriteHeader(http.StatusNoContent)
}
