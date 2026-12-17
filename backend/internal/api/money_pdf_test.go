package api

import "testing"

func TestSlug(t *testing.T) {
	cases := map[string]string{"Aplicație + site AutoShop": "aplicatie-site-autoshop", "Магазин": "proiect", " BNB CRM (SaaS) ": "bnb-crm-saas"}
	for in, want := range cases {
		if got := slug(in); got != want {
			t.Errorf("slug(%q) = %q, want %q", in, got, want)
		}
	}
}
