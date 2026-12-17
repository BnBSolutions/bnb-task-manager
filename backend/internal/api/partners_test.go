package api_test

import (
	"testing"
	"time"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
)

func TestMonthlyPartnerDeal(t *testing.T) {
	_, c := adminClient(t)
	var owner store.Client
	c.do("POST", "/api/clients", map[string]any{"name": "Co-owner", "kind": "partner", "partner_type": "product"}, 201, &owner)
	var p store.Project
	c.do("POST", "/api/projects", map[string]any{"name": "Shop"}, 201, &p)
	var share store.Deal
	c.do("POST", fmt_("/api/projects/%d/deals", p.ID), map[string]any{"partner_id": owner.ID, "mode": "receive", "amount_cents": 15000}, 201, &share)

	// A monthly amount from a partner, with no project: three months so far plus the next one.
	now := time.Now().In(mustLoc())
	first := time.Date(now.Year(), now.Month()-2, 1, 0, 0, 0, 0, time.UTC).Format("2006-01")
	c.do("POST", "/api/deals", map[string]any{"partner_id": owner.ID, "mode": "receive", "recurrence": "monthly", "amount_cents": 10000, "start_month": first}, 400, nil) // no currency
	c.do("POST", "/api/deals", map[string]any{"partner_id": owner.ID, "mode": "percent", "percent": 5, "currency": "USD"}, 400, nil)                                      // percent needs a project
	c.do("POST", "/api/deals", map[string]any{"partner_id": owner.ID, "mode": "receive", "recurrence": "monthly", "amount_cents": 10000, "currency": "usd"}, 400, nil)    // no start
	var monthly store.Deal
	c.do("POST", "/api/deals", map[string]any{"partner_id": owner.ID, "mode": "receive", "recurrence": "monthly", "amount_cents": 10000,
		"currency": "usd", "start_month": first + "-17", "note": "abonament"}, 201, &monthly)
	if monthly.ProjectID != nil || monthly.Currency != "USD" || *monthly.StartMonth != first+"-01" || monthly.DueCents != 30000 ||
		len(monthly.Months) != 4 || !monthly.Months[0].Upcoming || monthly.Months[3].Paid {
		t.Fatalf("monthly deal: %+v", monthly)
	}
	// Pay the newest month by name, then 100 without a month: it covers the oldest.
	c.do("POST", fmt_("/api/deals/%d/payments", monthly.ID), map[string]any{"amount_cents": 10000, "period": monthly.Months[1].Period}, 201, nil)
	c.do("POST", fmt_("/api/deals/%d/payments", monthly.ID), map[string]any{"amount_cents": 10000, "period": monthly.Months[1].Period}, 409, nil)
	c.do("POST", fmt_("/api/deals/%d/payments", share.ID), map[string]any{"amount_cents": 10000, "period": first}, 400, nil)
	c.do("POST", fmt_("/api/deals/%d/payments", monthly.ID), map[string]any{"amount_cents": 10000}, 201, nil)
	monthly = store.Deal{}
	var ownerDeals []store.Deal
	c.do("GET", fmt_("/api/clients/%d/deals", owner.ID), nil, 200, &ownerDeals)
	for _, d := range ownerDeals {
		if d.Recurrence == "monthly" {
			monthly = d
		}
	}
	if monthly.PaidCents != 20000 || monthly.RemainingCents != 10000 || !monthly.Months[1].Paid || monthly.Months[1].PaymentID == nil ||
		monthly.Months[2].Paid || !monthly.Months[3].Paid {
		t.Fatalf("monthly payments: %+v", monthly)
	}
	c.do("PATCH", fmt_("/api/deals/%d", monthly.ID), map[string]any{"end_month": first}, 200, &monthly)
	if monthly.DueCents != 10000 || len(monthly.Months) != 1 || monthly.RemainingCents != 0 {
		t.Fatalf("monthly end: %+v", monthly)
	}
	c.do("PATCH", fmt_("/api/deals/%d", monthly.ID), map[string]any{"mode": "percent", "percent": 3}, 400, nil)
	c.do("DELETE", fmt_("/api/deals/%d", monthly.ID), nil, 204, nil)
}
