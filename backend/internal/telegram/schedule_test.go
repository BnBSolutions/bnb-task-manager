package telegram

import (
	"testing"
	"time"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
)

func TestTextsComplete(t *testing.T) {
	for key := range texts["ro"] {
		for _, lang := range []string{"ru", "en"} {
			if _, ok := texts[lang][key]; !ok {
				t.Errorf("missing %s text %q", lang, key)
			}
		}
	}
}

func TestDeadlineNotice(t *testing.T) {
	now := time.Date(2026, 12, 17, 11, 0, 0, 0, time.UTC)
	day := func(s string) *string { return &s }
	cases := []struct {
		name string
		p    store.Project
		want string
	}{
		{"no deadline", store.Project{ID: 1, Status: "active", Stage: "production"}, ""},
		{"late", store.Project{ID: 1, Status: "active", Stage: "testing", Deadline: day("2026-12-10"), Late: true}, "project_late"},
		{"in 3 days", store.Project{ID: 1, Status: "active", Stage: "production", Deadline: day("2026-12-20")}, "project_soon"},
		{"today", store.Project{ID: 1, Status: "active", Stage: "production", Deadline: day("2026-12-17")}, "project_soon"},
		{"in 4 days", store.Project{ID: 1, Status: "active", Stage: "production", Deadline: day("2026-12-21")}, ""},
		{"handed over", store.Project{ID: 1, Status: "active", Stage: "handover", Deadline: day("2026-12-18")}, ""},
		{"paused", store.Project{ID: 1, Status: "paused", Stage: "production", Deadline: day("2026-12-18")}, ""},
	}
	for _, c := range cases {
		if _, got := deadlineNotice(c.p, now); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
	// The late notice repeats weekly, not daily.
	late := store.Project{ID: 7, Status: "active", Deadline: day("2026-12-01"), Late: true}
	a, _ := deadlineNotice(late, now)
	b, _ := deadlineNotice(late, now.AddDate(0, 0, 1))
	c, _ := deadlineNotice(late, now.AddDate(0, 0, 7))
	if a != b || a == c {
		t.Errorf("late keys: %q %q %q", a, b, c)
	}
}
