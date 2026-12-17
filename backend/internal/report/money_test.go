package report

import (
	"bytes"
	"testing"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
)

func TestPurpose(t *testing.T) {
	d := newDoc("ro")
	charge, period := int64(7), "2026-12-01"
	names := map[int64]string{7: "API"}
	cases := []struct {
		p    store.Payment
		want string
	}{
		{store.Payment{Kind: "advance"}, "Avans"},
		{store.Payment{Kind: "payment", Note: "factura 12"}, "Plată — factura 12"},
		{store.Payment{Kind: "payment", ChargeID: &charge, Period: &period, Note: "API · 2026-12"}, "API · decembrie 2026"},
	}
	for _, c := range cases {
		if got := d.purpose(c.p, names); got != c.want {
			t.Errorf("purpose(%+v) = %q, want %q", c.p, got, c.want)
		}
	}
}

func TestDocuments(t *testing.T) {
	client := "Ана Попеску"
	m := ProjectMoney{
		Project:  store.Project{ID: 1, Name: "Магазин / Magazin ăîșț", ClientName: &client, Currency: "EUR", PriceCents: 100000, BilledCents: 100000, PaidCents: 40000, RemainingCents: 60000},
		Payments: []store.Payment{{Kind: "advance", AmountCents: 40000, PaidOn: "2026-12-01"}},
	}
	var buf bytes.Buffer
	if err := ProjectPDF(&buf, "ru", "2026-12-17", m); err != nil || !bytes.HasPrefix(buf.Bytes(), []byte("%PDF")) {
		t.Fatalf("project pdf: %v", err)
	}
	buf.Reset()
	if err := CompanyPDF(&buf, "en", "2026-12-17", Period{From: "2026-12-01", To: "2026-12-31"}, []ProjectMoney{m, m}); err != nil || buf.Len() == 0 {
		t.Fatalf("company pdf: %v", err)
	}
}
