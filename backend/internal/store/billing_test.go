package store

import (
	"testing"
	"time"
)

func day(s string) time.Time {
	t, _ := time.Parse(time.DateOnly, s)
	return t
}

func ptr(s string) *string { return &s }

func TestMonthlyDates(t *testing.T) {
	got := MonthlyDates(day("2026-10-20"), 5, day("2026-12-17"))
	if len(got) != 2 || got[0].Format(time.DateOnly) != "2026-11-05" || got[1].Format(time.DateOnly) != "2026-12-05" {
		t.Fatalf("got %v", got)
	}
	if n := len(MonthlyDates(day("2026-12-01"), 1, day("2026-12-01"))); n != 1 {
		t.Fatalf("billing on the start day counts, got %d", n)
	}
}

func TestBillingMonthlyOnly(t *testing.T) {
	p := Project{PaidCents: 15000}
	p.applyBilling("2026-12-17", []MonthlyCharge{{AmountCents: 10000, BillingDay: 1, StartDate: "2026-10-01"}}, nil)
	// Oct, Nov, Dec billed = 300; 150 paid covers Oct and half of Nov.
	if p.BilledCents != 30000 || p.RemainingCents != 15000 || !p.Overdue || *p.NextDue != "2026-11-01" || p.MonthlyCents != 10000 {
		t.Fatalf("unexpected %+v", p)
	}
	p.PaidCents = 30000
	p.applyBilling("2026-12-17", []MonthlyCharge{{AmountCents: 10000, BillingDay: 1, StartDate: "2026-10-01"}}, nil)
	if p.RemainingCents != 0 || p.Overdue || *p.NextDue != "2027-01-01" {
		t.Fatalf("paid up: %+v", p)
	}
}

func TestBillingPriceAndCharges(t *testing.T) {
	// One-time price due in January plus an API fee since November, ended in December.
	p := Project{PriceCents: 100000, PaymentDue: ptr("2027-01-15"), PaidCents: 5000}
	charges := []MonthlyCharge{{AmountCents: 5000, BillingDay: 10, StartDate: "2026-11-01", EndDate: ptr("2026-12-31")}}
	p.applyBilling("2026-12-17", charges, nil)
	// Billed: price 1000 + Nov 10 + Dec 10 API fees (50 each) = 1100; paid 50 covers Nov.
	if p.BilledCents != 110000 || p.RemainingCents != 105000 || *p.NextDue != "2026-12-10" || !p.Overdue {
		t.Fatalf("unexpected %+v", p)
	}
}

func TestBillingFixed(t *testing.T) {
	p := Project{PriceCents: 50000, PaidCents: 20000, PaymentDue: ptr("2026-12-10")}
	p.applyBilling("2026-12-17", nil, nil)
	if p.RemainingCents != 30000 || !p.Overdue {
		t.Fatalf("unexpected %+v", p)
	}
	p = Project{PriceCents: 50000}
	p.applyBilling("2026-12-17", nil, nil)
	if p.Overdue || p.NextDue != nil {
		t.Fatalf("undated price is never late: %+v", p)
	}
}

func TestBillingTiedMonths(t *testing.T) {
	charges := []MonthlyCharge{{ID: 7, AmountCents: 10000, BillingDay: 1, StartDate: "2026-10-01"}}
	// December is marked paid; October and November are not.
	p := Project{PaidCents: 10000}
	months := p.applyBilling("2026-12-17", charges, []PeriodPayment{{ChargeID: 7, Period: "2026-12-01", Cents: 10000, PaymentID: 3}})
	if len(months) != 4 { // Oct, Nov, Dec + upcoming Jan
		t.Fatalf("months: %+v", months)
	}
	if months[0].Paid || months[1].Paid || !months[2].Paid || *months[2].PaymentID != 3 || !months[3].Upcoming || months[3].Paid {
		t.Fatalf("months: %+v", months)
	}
	if p.RemainingCents != 20000 || *p.NextDue != "2026-10-01" || !p.Overdue {
		t.Fatalf("project: %+v", p)
	}
	// Paying January in advance does not count as owed money.
	p = Project{PaidCents: 40000}
	months = p.applyBilling("2026-12-17", charges, []PeriodPayment{{ChargeID: 7, Period: "2027-01-01", Cents: 10000, PaymentID: 4}})
	if p.RemainingCents != 0 || p.Overdue || !months[3].Paid || p.NextDue != nil {
		t.Fatalf("advance: %+v %+v", p, months)
	}
}

func TestBillingExtras(t *testing.T) {
	// Price paid in full; one extra task done (owed since its done day), one not done yet.
	done := "2026-12-12"
	p := Project{PriceCents: 100000, PaymentDue: ptr("2026-11-01"), PaidCents: 100000, extras: []TaskExtra{
		{TaskID: 1, PriceCents: 20000, Status: "done", DoneOn: &done},
		{TaskID: 2, PriceCents: 5000, Status: "todo"},
	}}
	p.applyBilling("2026-12-17", nil, nil)
	if p.ExtrasCents != 25000 || p.ExtrasBilled != 20000 || p.BilledCents != 120000 || p.RemainingCents != 20000 ||
		*p.NextDue != done || !p.Overdue {
		t.Fatalf("unexpected %+v", p)
	}
	p.PaidCents = 120000
	p.applyBilling("2026-12-17", nil, nil)
	if p.RemainingCents != 0 || p.Overdue {
		t.Fatalf("paid up: %+v", p)
	}
}
