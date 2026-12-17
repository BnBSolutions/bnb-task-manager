package api

// Helpers that turn a change into Telegram activity notices (what changed on a task, deal terms in words).

import (
	"strings"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/format"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/telegram"
)

// taskChanged sends one notice per kind of change between two versions of a task.
func (s *Server) taskChanged(u store.User, before, t store.Task) {
	n, p, title := s.notify, t.ProjectName, t.Title
	// An approved client proposal becomes a real task: announce it like a new one.
	if before.Status == "proposed" {
		if t.Status != "proposed" && t.Status != "rejected" {
			n.TaskCreated(t.ProjectID, p, title, u)
		} else if t.Status == "rejected" {
			n.Activity(u, telegram.CatTasks, "task_status", p, title, telegram.Word(before.Status), telegram.Word(t.Status))
		}
		return
	}
	if before.Status != t.Status {
		if t.Status == "done" {
			n.Activity(u, telegram.CatTasks, "task_done", p, title)
		} else {
			n.Activity(u, telegram.CatTasks, "task_status", p, title, telegram.Word(before.Status), telegram.Word(t.Status))
		}
	}
	if val(before.PlannedDate) != val(t.PlannedDate) {
		n.Activity(u, telegram.CatPlanning, "task_moved", p, title, before.PlannedDate, t.PlannedDate)
	}
	if val(before.AssigneeName) != val(t.AssigneeName) {
		who := telegram.Word("nobody")
		if t.AssigneeName != nil {
			name := *t.AssigneeName
			who = func(string) string { return name }
		}
		n.Activity(u, telegram.CatTasks, "task_assigned", p, title, who)
	}
	if val(before.Deadline) != val(t.Deadline) {
		n.Activity(u, telegram.CatTasks, "task_deadline", p, title, before.Deadline, t.Deadline)
	}
	if before.Stage != t.Stage {
		n.Activity(u, telegram.CatTasks, "task_stage", p, title, telegram.Stage(before.Stage), telegram.Stage(t.Stage))
	}
	if before.PriceCents != t.PriceCents {
		n.Activity(u, telegram.CatMoney, "task_priced", p, title, money(t.PriceCents, t.Currency))
	}
	if before.Title != t.Title || before.Description != t.Description || before.EstimateMinutes != t.EstimateMinutes ||
		before.ProjectID != t.ProjectID {
		n.Activity(u, telegram.CatTasks, "task_edited", p, title)
	}
}

// dealTerms describes a deal in the reader's language: "40%", "we receive 300 EUR".
func dealTerms(d store.Deal) telegram.L {
	return func(l string) string {
		if d.Mode == "percent" {
			return format.Percent(d.Percent) + "%"
		}
		out := telegram.Word(d.Mode)(l) + " " + format.Money(d.AmountCents, d.Currency)
		if d.Recurrence == "monthly" {
			out += " " + telegram.Word("per_month")(l)
		}
		return out
	}
}

// dealProject names a deal's project, or says it has none.
func dealProject(d store.Deal) any {
	if d.ProjectID == nil {
		return telegram.Word("no_project")
	}
	return d.ProjectName
}

func money(cents int64, currency string) telegram.Money {
	return telegram.Money{Cents: cents, Currency: currency}
}

func val[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}

// projectChanged reports whether an edit changed anything besides stage and status.
func projectChanged(a, b store.Project) bool {
	return a.Name != b.Name || val(a.ClientID) != val(b.ClientID) || strings.Join(a.Kinds, ",") != strings.Join(b.Kinds, ",") ||
		a.OwnProduct != b.OwnProduct || a.Country != b.Country || a.Description != b.Description ||
		val(a.Deadline) != val(b.Deadline) || a.PriceCents != b.PriceCents || a.Currency != b.Currency ||
		val(a.PaymentDue) != val(b.PaymentDue)
}
