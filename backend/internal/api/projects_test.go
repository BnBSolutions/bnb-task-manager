package api_test

import (
	"testing"
	"time"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
)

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
