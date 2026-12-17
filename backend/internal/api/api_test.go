package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/api"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/auth"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/config"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/db"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/telegram"
)

// newServer starts the API on a clean database. It needs TEST_DATABASE_URL,
// pointing at a database the test may wipe.
func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public;`); err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	st := store.New(pool)
	hash, _ := auth.HashPassword("secret-pass")
	if _, err := st.CreateUser(ctx, store.NewUser{Name: "Ion", Email: "ion@example.com", PasswordHash: hash, IsDeveloper: true}); err != nil {
		t.Fatal(err)
	}
	loc, _ := time.LoadLocation("Europe/Chisinau")
	cfg := config.Config{Location: loc, DayCapacityMinutes: 480, MaxUploadBytes: 1 << 20, PublicURL: "http://test"}
	log := slog.New(slog.NewTextHandler(testWriter{t}, nil))
	n := telegram.NewNotifier("", st, log, loc, cfg.PublicURL, 11)
	srv := httptest.NewServer(api.New(cfg, st, n, log, nil).Handler())
	t.Cleanup(srv.Close)
	return srv
}

type client struct {
	t    *testing.T
	base string
	http *http.Client
}

func newClient(t *testing.T, base string) *client {
	jar, _ := cookiejar.New(nil)
	return &client{t: t, base: base, http: &http.Client{Jar: jar}}
}

func (c *client) do(method, path string, body any, want int, out any) {
	c.t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, c.base+path, r)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Requested-With", "bnb")
	resp, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != want {
		c.t.Fatalf("%s %s: status %d, want %d: %s", method, path, resp.StatusCode, want, data)
	}
	if out != nil {
		if err := json.Unmarshal(data, out); err != nil {
			c.t.Fatalf("%s %s: decode: %v: %s", method, path, err, data)
		}
	}
}

func TestFullFlow(t *testing.T) {
	srv := newServer(t)
	c := newClient(t, srv.URL)

	c.do("GET", "/api/auth/me", nil, 401, nil)
	c.do("POST", "/api/auth/login", map[string]string{"email": "ion@example.com", "password": "wrong-pass"}, 401, nil)
	c.do("POST", "/api/auth/login", map[string]string{"email": "ION@example.com", "password": "secret-pass"}, 200, nil)

	var cl, partner store.Client
	c.do("POST", "/api/clients", map[string]any{"name": "Dev Studio", "kind": "partner"}, 201, &partner)
	if partner.Kind != "partner" {
		t.Fatalf("partner kind = %q", partner.Kind)
	}
	c.do("POST", "/api/clients", map[string]any{"name": "x", "kind": "boss"}, 400, nil)
	c.do("POST", "/api/clients", map[string]any{"name": "ACME", "country": "MD", "telegram_allowed": true}, 201, &cl)

	var p store.Project
	c.do("POST", "/api/projects", map[string]any{"name": "ACME site", "client_id": cl.ID, "price_cents": 100000, "kinds": []string{"site", "app", "site"},
		"deadline": "2027-01-31", "payment_due": "2020-01-01"}, 201, &p)
	if p.Stage != "tz" || p.RemainingCents != 100000 || strings.Join(p.Kinds, ",") != "site,app" || cl.Kind != "client" {
		t.Fatalf("unexpected project %+v", p)
	}
	c.do("POST", "/api/projects", map[string]any{"name": "x", "stage": "nope"}, 400, nil)
	c.do("POST", "/api/projects", map[string]any{"name": "x", "kinds": []string{}}, 400, nil)
	c.do("PATCH", fmt_("/api/projects/%d", p.ID), map[string]any{"stage": "maintenance"}, 200, nil)
	c.do("PATCH", fmt_("/api/projects/%d", p.ID), map[string]any{"stage": "tz"}, 200, nil)
	c.do("PATCH", fmt_("/api/projects/%d", p.ID), map[string]any{"kinds": []string{"bogus"}}, 400, nil)
	c.do("POST", fmt_("/api/projects/%d/payments", p.ID), map[string]any{"kind": "advance", "amount_cents": 40000}, 201, nil)

	today := time.Now().In(mustLoc()).Format(time.DateOnly)
	yesterday := time.Now().In(mustLoc()).AddDate(0, 0, -1).Format(time.DateOnly)
	var t1, t2 store.Task
	c.do("POST", "/api/tasks", map[string]any{"project_id": p.ID, "title": "Design", "estimate_minutes": 300, "planned_date": today}, 201, &t1)
	c.do("POST", "/api/tasks", map[string]any{"project_id": p.ID, "title": "Layout", "estimate_minutes": 240, "planned_date": yesterday}, 201, &t2)
	if !t2.Late || t1.Late {
		t.Fatalf("late flags wrong: t1=%v t2=%v", t1.Late, t2.Late)
	}
	c.do("PATCH", fmt_("/api/tasks/%d", t1.ID), map[string]any{"status": "done"}, 200, &t1)
	if t1.DoneAt == nil {
		t.Fatal("done_at not set")
	}
	// Clearing a nullable field with null.
	c.do("PATCH", fmt_("/api/tasks/%d", t2.ID), map[string]any{"planned_date": nil}, 200, &t2)
	if t2.PlannedDate != nil || t2.Late {
		t.Fatalf("planned_date not cleared: %+v", t2)
	}

	var plan api.Planning
	c.do("GET", "/api/planning?from="+today+"&to="+today, nil, 200, &plan)
	if len(plan.Days) != 1 || plan.Days[0].Minutes != 300 || len(plan.Backlog) != 1 {
		t.Fatalf("planning wrong: %+v", plan)
	}

	// Client account: invite, set password, log in, propose, ask.
	c.do("POST", fmt_("/api/clients/%d/invite", cl.ID), nil, 400, nil) // no e-mail yet
	c.do("PATCH", fmt_("/api/clients/%d", cl.ID), map[string]any{"email": "ion@example.com"}, 200, nil)
	c.do("POST", fmt_("/api/clients/%d/invite", cl.ID), nil, 400, nil) // an admin's e-mail
	c.do("PATCH", fmt_("/api/clients/%d", cl.ID), map[string]any{"email": "boss@acme.test"}, 200, nil)
	var inv struct{ URL string }
	c.do("POST", fmt_("/api/clients/%d/invite", cl.ID), nil, 200, &inv)
	token := inv.URL[strings.LastIndex(inv.URL, "/")+1:]
	pub := newClient(t, srv.URL)
	pub.do("GET", "/api/account/me", nil, 401, nil)
	pub.do("GET", "/api/account/invite/"+token, nil, 200, nil)
	pub.do("POST", "/api/account/invite/"+token, map[string]any{"password": "short"}, 400, nil)
	pub.do("POST", "/api/account/invite/"+token, map[string]any{"password": "client-pass-1"}, 200, nil)
	pub.do("GET", "/api/account/invite/"+token, nil, 404, nil) // used up
	pub.do("GET", "/api/projects", nil, 401, nil)              // an account is not an admin
	pub.do("POST", "/api/account/logout", nil, 204, nil)
	pub.do("POST", "/api/auth/login", map[string]string{"email": "BOSS@acme.test", "password": "nope-nope"}, 401, nil)
	var login struct{ Account bool }
	pub.do("POST", "/api/auth/login", map[string]string{"email": "BOSS@acme.test", "password": "client-pass-1"}, 200, &login)
	if !login.Account {
		t.Fatal("account login not flagged")
	}
	var ov api.AccountOverview
	pub.do("GET", "/api/account/overview", nil, 200, &ov)
	if len(ov.Projects) != 1 || ov.Projects[0].Progress != 55 || !ov.Projects[0].Own || ov.Projects[0].RemainingCents != 60000 {
		t.Fatalf("overview wrong: %+v", ov)
	}
	pub.do("POST", fmt_("/api/account/projects/%d/tasks", p.ID), map[string]any{"title": "Add a blog"}, 201, nil)
	pub.do("POST", fmt_("/api/account/projects/%d/messages", p.ID), map[string]any{"body": "When is it ready?"}, 201, nil)
	pub.do("GET", fmt_("/api/account/projects/%d", p.ID+999), nil, 404, nil)

	var inbox api.Inbox
	c.do("GET", "/api/inbox", nil, 200, &inbox)
	if len(inbox.Proposals) != 1 || len(inbox.Questions) != 1 || *inbox.Proposals[0].ProposedBy != "ACME" {
		t.Fatalf("inbox wrong: %+v", inbox)
	}
	c.do("PATCH", fmt_("/api/tasks/%d", inbox.Proposals[0].ID), map[string]any{"status": "todo", "estimate_minutes": 60, "planned_date": today}, 200, nil)
	c.do("POST", fmt_("/api/projects/%d/messages", p.ID), map[string]any{"body": "Next week"}, 201, nil)
	c.do("GET", "/api/inbox", nil, 200, &inbox)
	if len(inbox.Proposals) != 0 || len(inbox.Questions) != 0 {
		t.Fatalf("inbox not cleared: %+v", inbox)
	}
	var apd api.AccountProjectDetail
	pub.do("GET", fmt_("/api/account/projects/%d", p.ID), nil, 200, &apd)
	if len(apd.Tasks) != 3 || len(apd.Messages) != 2 || len(apd.Payments) != 1 {
		t.Fatalf("account project: %d tasks, %d messages, %d payments", len(apd.Tasks), len(apd.Messages), len(apd.Payments))
	}

	// View-only accounts cannot propose; a disabled account is logged out.
	c.do("PATCH", fmt_("/api/clients/%d/account", cl.ID), map[string]any{"access": "view"}, 200, nil)
	pub.do("POST", fmt_("/api/account/projects/%d/tasks", p.ID), map[string]any{"title": "x"}, 403, nil)
	pub.do("PATCH", "/api/account/me", map[string]any{"phone": "+373 600"}, 200, nil)
	var prof api.ClientProfile
	c.do("GET", fmt_("/api/clients/%d/profile", cl.ID), nil, 200, &prof)
	if !prof.Client.AccountActive || prof.Client.Phone != "+373 600" || len(prof.Projects) != 1 || len(prof.Payments) != 1 {
		t.Fatalf("profile wrong: %+v", prof)
	}

	// Project without a deadline, paid only monthly (e.g. API access): three months billed, one paid.
	var m store.Project
	start := time.Now().In(mustLoc()).AddDate(0, -2, 0).Format("2006-01") + "-01"
	c.do("POST", "/api/projects", map[string]any{"name": "Support", "client_id": cl.ID}, 201, &m)
	c.do("POST", fmt_("/api/projects/%d/charges", m.ID), map[string]any{"name": "API", "amount_cents": 20000,
		"start_date": start, "billing_day": 1}, 201, nil)
	c.do("POST", fmt_("/api/projects/%d/charges", m.ID), map[string]any{"name": "x", "amount_cents": 1,
		"start_date": start, "billing_day": 40}, 400, nil)
	var md api.ProjectDetail
	c.do("GET", fmt_("/api/projects/%d", m.ID), nil, 200, &md)
	if len(md.Months) != 4 || md.Months[0].Paid {
		t.Fatalf("months: %+v", md.Months)
	}
	chargeID := md.Months[0].ChargeID
	c.do("POST", fmt_("/api/charges/%d/pay", chargeID), map[string]any{"period": md.Months[1].Period}, 201, nil)
	c.do("POST", fmt_("/api/charges/%d/pay", chargeID), map[string]any{"period": md.Months[1].Period}, 400, nil)
	c.do("POST", fmt_("/api/charges/%d/pay", chargeID), map[string]any{"period": "2001-01-01"}, 400, nil)
	c.do("GET", fmt_("/api/projects/%d", m.ID), nil, 200, &md)
	m = md.Project
	if !md.Months[1].Paid || md.Months[0].Paid || md.Months[1].PaymentID == nil {
		t.Fatalf("month not marked paid: %+v", md.Months)
	}
	if m.Deadline != nil || len(md.Charges) != 1 || m.BilledCents != 60000 || m.RemainingCents != 40000 || !m.Overdue || m.MonthlyCents != 20000 {
		t.Fatalf("monthly billing wrong: %+v", m)
	}

	var rep store.Report
	c.do("GET", "/api/reports?from="+yesterday+"&to="+today, nil, 200, &rep)
	if len(rep.DoneTasks) != 1 || len(rep.Debts) != 2 || rep.Debts[0].RemainingCents != 60000 || !rep.Debts[0].Overdue {
		t.Fatalf("report wrong: %+v", rep)
	}

	// Partners: a referral partner brings a client, a product partner holds a share.
	if partner.PartnerType == nil || *partner.PartnerType != "referral" {
		t.Fatalf("partner type default: %+v", partner)
	}
	var owner store.Client
	c.do("POST", "/api/clients", map[string]any{"name": "Co-owner", "kind": "partner", "partner_type": "product"}, 201, &owner)
	c.do("POST", "/api/clients", map[string]any{"name": "x", "kind": "partner", "partner_type": "boss"}, 400, nil)
	// What the form sends for a plain client.
	var plain store.Client
	c.do("POST", "/api/clients", map[string]any{"name": "Plain", "kind": "client", "partner_type": nil, "referred_by": nil,
		"company": "", "country": "", "email": "", "phone": "", "notes": "", "telegram_allowed": false}, 201, &plain)
	c.do("PATCH", fmt_("/api/clients/%d", plain.ID), map[string]any{"name": "Plain", "kind": "client", "partner_type": nil, "referred_by": nil}, 200, nil)
	c.do("PATCH", fmt_("/api/clients/%d", cl.ID), map[string]any{"referred_by": partner.ID}, 200, &cl)
	if cl.ReferredByName == nil || *cl.ReferredByName != "Dev Studio" {
		t.Fatalf("referred_by not saved: %+v", cl)
	}
	c.do("PATCH", fmt_("/api/clients/%d", cl.ID), map[string]any{"referred_by": cl.ID}, 400, nil)
	c.do("PATCH", fmt_("/api/clients/%d", partner.ID), map[string]any{"referred_by": cl.ID}, 400, nil) // not a partner
	var commission, share store.Deal
	c.do("POST", fmt_("/api/projects/%d/deals", p.ID), map[string]any{"partner_id": partner.ID, "mode": "percent", "percent": 10}, 201, &commission)
	if commission.DueCents != 4000 || commission.RemainingCents != 4000 { // 10% of the 400 paid so far
		t.Fatalf("commission wrong: %+v", commission)
	}
	c.do("POST", fmt_("/api/projects/%d/deals", p.ID), map[string]any{"partner_id": cl.ID, "mode": "owe", "amount_cents": 5}, 400, nil)
	c.do("POST", fmt_("/api/projects/%d/deals", p.ID), map[string]any{"partner_id": owner.ID, "mode": "receive"}, 400, nil)
	c.do("POST", fmt_("/api/projects/%d/deals", p.ID), map[string]any{"partner_id": owner.ID, "mode": "receive", "amount_cents": 15000}, 201, &share)
	c.do("POST", fmt_("/api/deals/%d/payments", share.ID), map[string]any{"amount_cents": 5000}, 201, nil)
	c.do("POST", fmt_("/api/deals/%d/payments", commission.ID), map[string]any{"amount_cents": 0}, 400, nil)
	c.do("PATCH", fmt_("/api/projects/%d", p.ID), map[string]any{"own_product": true}, 200, nil)
	var pd api.ProjectDetail
	c.do("GET", fmt_("/api/projects/%d", p.ID), nil, 200, &pd)
	if !pd.Project.OwnProduct || len(pd.Deals) != 2 {
		t.Fatalf("project deals: %+v", pd.Deals)
	}
	c.do("GET", fmt_("/api/clients/%d", owner.ID), nil, 200, &owner)
	if owner.Receive["EUR"] != 10000 || len(owner.Owe) != 0 {
		t.Fatalf("owner balance: %+v", owner)
	}
	c.do("PATCH", fmt_("/api/deals/%d", share.ID), map[string]any{"mode": "percent", "percent": 50}, 200, &share)
	if share.AmountCents != 0 || share.DueCents != 20000 || share.RemainingCents != 15000 {
		t.Fatalf("deal update: %+v", share)
	}
	var deals []store.Deal
	c.do("GET", fmt_("/api/clients/%d/deals", partner.ID), nil, 200, &deals)
	if len(deals) != 1 || deals[0].ProjectName != "ACME site" {
		t.Fatalf("partner deals: %+v", deals)
	}
	c.do("GET", "/api/reports?from="+yesterday+"&to="+today, nil, 200, &rep)
	if len(rep.PartnerDeals) != 2 {
		t.Fatalf("report partner deals: %+v", rep.PartnerDeals)
	}
	// The referral partner's own account: the brought client's project, read-only and without its money.
	c.do("PATCH", fmt_("/api/clients/%d", partner.ID), map[string]any{"email": "dev@studio.test"}, 200, nil)
	c.do("POST", fmt_("/api/clients/%d/invite", partner.ID), nil, 200, &inv)
	pa := newClient(t, srv.URL)
	pa.do("POST", "/api/account/invite/"+inv.URL[strings.LastIndex(inv.URL, "/")+1:], map[string]any{"password": "partner-pass"}, 200, nil)
	pa.do("GET", "/api/account/overview", nil, 200, &ov)
	if len(ov.Projects) != 2 || ov.Projects[0].Own || ov.Projects[0].PaidCents != 0 || len(ov.Deals) != 1 || len(ov.Referrals) != 1 {
		t.Fatalf("partner overview: %+v", ov)
	}
	pa.do("GET", fmt_("/api/account/projects/%d", p.ID), nil, 200, &apd)
	if len(apd.Payments) != 0 || len(apd.Messages) != 0 || len(apd.Deals) != 1 {
		t.Fatalf("partner project: %+v", apd)
	}
	pa.do("POST", fmt_("/api/account/projects/%d/messages", p.ID), map[string]any{"body": "hi"}, 404, nil)
	pa.do("POST", fmt_("/api/account/projects/%d/tasks", p.ID), map[string]any{"title": "x"}, 404, nil)

	c.do("PATCH", fmt_("/api/clients/%d", owner.ID), map[string]any{"kind": "client"}, 200, &owner)
	if owner.PartnerType != nil {
		t.Fatalf("client kept partner type: %+v", owner)
	}

	// The account sees partner-free data only; turning it off ends the session.
	c.do("PATCH", fmt_("/api/clients/%d/account", cl.ID), map[string]any{"active": false}, 200, nil)
	pub.do("GET", "/api/account/me", nil, 401, nil)

	c.do("DELETE", fmt_("/api/projects/%d", p.ID), nil, 204, nil)
	c.do("POST", "/api/auth/logout", nil, 204, nil)
	c.do("GET", "/api/auth/me", nil, 401, nil)
}

// adminClient starts a fresh server and logs the admin in.
func adminClient(t *testing.T) (*httptest.Server, *client) {
	t.Helper()
	srv := newServer(t)
	c := newClient(t, srv.URL)
	c.do("POST", "/api/auth/login", map[string]string{"email": "ion@example.com", "password": "secret-pass"}, 200, nil)
	return srv, c
}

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

func TestNotifyPrefs(t *testing.T) {
	_, c := adminClient(t)
	// Notification preferences.
	var me store.User
	c.do("GET", "/api/auth/me", nil, 200, &me)
	if !me.NotifyOwn || len(me.NotifyCategories) != len(telegram.Categories) {
		t.Fatalf("notify defaults: %+v", me)
	}
	c.do("PATCH", "/api/auth/me", map[string]any{"notify_categories": []string{"money", "tasks", "money"}, "notify_own": false}, 200, &me)
	if strings.Join(me.NotifyCategories, ",") != "money,tasks" || me.NotifyOwn {
		t.Fatalf("notify prefs: %+v", me)
	}
	c.do("PATCH", "/api/auth/me", map[string]any{"notify_categories": []string{"gossip"}}, 400, nil)
}

func TestFilesAndCSRF(t *testing.T) {
	srv, c := adminClient(t)
	var p store.Project
	c.do("POST", "/api/projects", map[string]any{"name": "Docs"}, 201, &p)

	// File upload and download.
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("project_id", fmt_("%d", p.ID))
	_ = mw.WriteField("kind", "contract")
	fw, _ := mw.CreateFormFile("file", "contract.pdf")
	_, _ = fw.Write([]byte("%PDF-1.4 test"))
	_ = mw.Close()
	req, _ := http.NewRequest("POST", srv.URL+"/api/files", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("X-Requested-With", "bnb")
	resp, err := c.http.Do(req)
	if err != nil || resp.StatusCode != 201 {
		t.Fatalf("upload failed: %v %v", err, resp.StatusCode)
	}
	var up struct{ ID int64 }
	_ = json.NewDecoder(resp.Body).Decode(&up)
	resp.Body.Close()
	resp, _ = c.http.Get(srv.URL + fmt_("/api/files/%d", up.ID))
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(body) != "%PDF-1.4 test" || !strings.Contains(resp.Header.Get("Content-Disposition"), "contract.pdf") {
		t.Fatalf("download wrong: %q %q", body, resp.Header.Get("Content-Disposition"))
	}

	// Requests without the CSRF header are refused.
	req, _ = http.NewRequest("DELETE", srv.URL+fmt_("/api/projects/%d", p.ID), nil)
	resp, _ = c.http.Do(req)
	if resp.StatusCode != 403 {
		t.Fatalf("csrf check missing: %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestLoginLimitIgnoresForwardedFor(t *testing.T) {
	srv := newServer(t)
	body := `{"email":"ion@example.com","password":"wrong-pass"}`
	last := 0
	for i := range 11 {
		req, _ := http.NewRequest("POST", srv.URL+"/api/auth/login", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Requested-With", "bnb")
		req.Header.Set("X-Forwarded-For", fmt_("10.0.0.%d", i)) // a different fake address each time
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		last = resp.StatusCode
	}
	if last != http.StatusTooManyRequests {
		t.Fatalf("11th attempt with a faked address: got %d, want 429", last)
	}
}

func TestProjectLate(t *testing.T) {
	_, c := adminClient(t)
	yesterday := time.Now().In(mustLoc()).AddDate(0, 0, -1).Format(time.DateOnly)
	var p store.Project
	c.do("POST", "/api/projects", map[string]any{"name": "Late one", "deadline": yesterday}, 201, &p)
	if !p.Late {
		t.Fatalf("project past its deadline not late: %+v", p)
	}
	c.do("PATCH", fmt_("/api/projects/%d", p.ID), map[string]any{"stage": "handover"}, 200, &p)
	if p.Late {
		t.Fatalf("handed-over project still late: %+v", p)
	}
	c.do("PATCH", fmt_("/api/projects/%d", p.ID), map[string]any{"stage": "testing", "status": "paused"}, 200, &p)
	if p.Late {
		t.Fatalf("paused project late: %+v", p)
	}
}

func TestTaskPrice(t *testing.T) {
	srv, c := adminClient(t)
	var p store.Project
	c.do("POST", "/api/projects", map[string]any{"name": "Shop", "price_cents": 100000, "payment_due": "2026-01-01"}, 201, &p)
	c.do("POST", fmt_("/api/projects/%d/payments", p.ID), map[string]any{"kind": "payment", "amount_cents": 100000}, 201, nil)
	var task store.Task
	c.do("POST", "/api/tasks", map[string]any{"project_id": p.ID, "title": "Blog", "price_cents": -5}, 400, nil)
	c.do("POST", "/api/tasks", map[string]any{"project_id": p.ID, "title": "Blog", "price_cents": 20000}, 201, &task)
	if task.PriceCents != 20000 || task.Currency != "EUR" {
		t.Fatalf("task price: %+v", task)
	}
	c.do("GET", fmt_("/api/projects/%d", p.ID), nil, 200, &p)
	var d api.ProjectDetail
	c.do("GET", fmt_("/api/projects/%d", p.ID), nil, 200, &d)
	if d.Project.ExtrasCents != 20000 || d.Project.ExtrasBilled != 0 || d.Project.RemainingCents != 0 {
		t.Fatalf("not billed before done: %+v", d.Project)
	}
	c.do("PATCH", fmt_("/api/tasks/%d", task.ID), map[string]any{"status": "done"}, 200, nil)
	c.do("GET", fmt_("/api/projects/%d", p.ID), nil, 200, &d)
	if d.Project.ExtrasBilled != 20000 || d.Project.BilledCents != 120000 || d.Project.RemainingCents != 20000 {
		t.Fatalf("billed once done: %+v", d.Project)
	}
	// The money documents, for the project and the company.
	for _, path := range []string{fmt_("/api/projects/%d/money.pdf?lang=ru", p.ID), "/api/reports/money.pdf?from=2026-01-01&to=2030-12-31"} {
		resp, err := c.http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 || !bytes.HasPrefix(body, []byte("%PDF")) || resp.Header.Get("Content-Type") != "application/pdf" {
			t.Fatalf("%s: %d %q", path, resp.StatusCode, body[:min(len(body), 80)])
		}
	}
	c.do("GET", "/api/reports/money.pdf?from=nope", nil, 400, nil)
	c.do("PATCH", fmt_("/api/tasks/%d", task.ID), map[string]any{"price_cents": 0}, 200, nil)
	c.do("GET", fmt_("/api/projects/%d", p.ID), nil, 200, &d)
	if d.Project.RemainingCents != 0 || d.Project.ExtrasCents != 0 {
		t.Fatalf("price removed: %+v", d.Project)
	}
}

func mustLoc() *time.Location {
	l, _ := time.LoadLocation("Europe/Chisinau")
	return l
}
