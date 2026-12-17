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

	var cl store.Client
	c.do("POST", "/api/clients", map[string]any{"name": "ACME", "country": "MD", "telegram_allowed": true}, 201, &cl)

	var p store.Project
	c.do("POST", "/api/projects", map[string]any{"name": "ACME site", "client_id": cl.ID, "price_cents": 100000,
		"deadline": "2027-01-31", "payment_due": "2020-01-01"}, 201, &p)
	if p.Stage != "tz" || p.RemainingCents != 100000 {
		t.Fatalf("unexpected project %+v", p)
	}
	c.do("POST", "/api/projects", map[string]any{"name": "x", "stage": "nope"}, 400, nil)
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

	// Client link: proposal and question.
	var shares []store.ShareLink
	c.do("POST", fmt_("/api/projects/%d/shares", p.ID), map[string]any{"access": "propose"}, 201, &shares)
	pub := newClient(t, srv.URL)
	var portal api.Portal
	pub.do("GET", "/api/portal/"+shares[0].Token, nil, 200, &portal)
	if portal.Progress != 55 || portal.ProjectName != "ACME site" { // 300 of 540 minutes done
		t.Fatalf("portal wrong: %+v", portal)
	}
	pub.do("POST", "/api/portal/"+shares[0].Token+"/tasks", map[string]any{"title": "Add a blog"}, 201, nil)
	pub.do("POST", "/api/portal/"+shares[0].Token+"/messages", map[string]any{"body": "When is it ready?"}, 201, nil)
	pub.do("GET", "/api/portal/not-a-real-token-123456789", nil, 404, nil)
	pub.do("GET", "/api/projects", nil, 401, nil)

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

	// View-only links cannot propose.
	c.do("POST", fmt_("/api/projects/%d/shares", p.ID), map[string]any{"access": "view"}, 201, &shares)
	pub.do("POST", "/api/portal/"+shares[0].Token+"/tasks", map[string]any{"title": "x"}, 403, nil)

	var rep store.Report
	c.do("GET", "/api/reports?from="+yesterday+"&to="+today, nil, 200, &rep)
	if len(rep.DoneTasks) != 1 || len(rep.Debts) != 1 || rep.Debts[0].RemainingCents != 60000 || !rep.Debts[0].Overdue {
		t.Fatalf("report wrong: %+v", rep)
	}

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

	c.do("DELETE", fmt_("/api/projects/%d", p.ID), nil, 204, nil)
	c.do("POST", "/api/auth/logout", nil, 204, nil)
	c.do("GET", "/api/auth/me", nil, 401, nil)
}

func mustLoc() *time.Location {
	l, _ := time.LoadLocation("Europe/Chisinau")
	return l
}
