package api_test

import (
	"bytes"
	"io"
	"testing"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/api"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
)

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
