package telegram

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
)

// schedule wakes every minute and, once the morning hour has come, sends the
// day's summary, late-task notices and overdue-payment notices exactly once.
func (n *Notifier) schedule(ctx context.Context) {
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	for {
		n.runDaily(ctx, time.Now().In(n.loc))
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (n *Notifier) runDaily(ctx context.Context, now time.Time) {
	if now.Hour() < n.morningH {
		return
	}
	today := now.Format(time.DateOnly)
	first, err := n.store.MarkNotified(ctx, "morning:"+today)
	if err != nil {
		n.log.Error("mark morning summary", "err", err)
		return
	}
	if !first {
		return
	}
	n.sendMorning(ctx, today)
	n.sendLate(ctx, today)
	n.sendOverdue(ctx, today)
}

func (n *Notifier) sendMorning(ctx context.Context, today string) {
	tasks, err := n.store.ListTasks(ctx, today, store.TaskFilter{From: today, To: today, Statuses: []string{"todo", "in_progress"}})
	if err != nil {
		n.log.Error("morning summary tasks", "err", err)
		return
	}
	late, err := n.store.ListTasks(ctx, today, store.TaskFilter{LateOnly: true})
	if err != nil {
		n.log.Error("morning summary late", "err", err)
		return
	}
	minutes := 0
	for _, t := range tasks {
		minutes += t.EstimateMinutes
	}
	n.fanOut(ctx, n.admins(ctx, 0, CatReminders), func(l string) string {
		var b strings.Builder
		fmt.Fprintf(&b, text(l, "morning_head"), today, len(tasks), FormatMinutes(minutes))
		b.WriteString("\n")
		if len(tasks) == 0 {
			b.WriteString("\n" + text(l, "morning_none"))
		}
		for _, t := range tasks {
			fmt.Fprintf(&b, "\n• %s — %s", esc(t.ProjectName), esc(t.Title))
			if t.EstimateMinutes > 0 {
				fmt.Fprintf(&b, " (%s)", FormatMinutes(t.EstimateMinutes))
			}
			if t.AssigneeName != nil {
				fmt.Fprintf(&b, " · %s", esc(*t.AssigneeName))
			}
		}
		if len(late) > 0 {
			b.WriteString("\n\n" + fmt.Sprintf(text(l, "morning_late"), len(late)))
		}
		return b.String()
	})
}

func (n *Notifier) sendLate(ctx context.Context, today string) {
	late, err := n.store.ListTasks(ctx, today, store.TaskFilter{LateOnly: true})
	if err != nil {
		n.log.Error("late tasks", "err", err)
		return
	}
	admins := n.admins(ctx, 0, CatReminders)
	for _, t := range late {
		day := ""
		if t.PlannedDate != nil {
			day = *t.PlannedDate
		} else if t.Deadline != nil {
			day = *t.Deadline
		}
		if first, err := n.store.MarkNotified(ctx, fmt.Sprintf("late:%d:%s", t.ID, day)); err != nil || !first {
			continue
		}
		n.fanOut(ctx, admins, func(l string) string {
			return fmt.Sprintf(text(l, "late"), esc(t.ProjectName), esc(t.Title), day)
		})
	}
}

func (n *Notifier) sendOverdue(ctx context.Context, today string) {
	debts, err := n.store.OverdueDebts(ctx, today)
	if err != nil {
		n.log.Error("overdue debts", "err", err)
		return
	}
	admins := n.admins(ctx, 0, CatReminders)
	for _, d := range debts {
		due := ""
		if d.PaymentDue != nil {
			due = *d.PaymentDue
		}
		// Remind once a week while the debt stays open.
		week := weekKey(today)
		if first, err := n.store.MarkNotified(ctx, fmt.Sprintf("overdue:%d:%s", d.ProjectID, week)); err != nil || !first {
			continue
		}
		client := ""
		if d.ClientName != nil {
			client = *d.ClientName
		}
		n.fanOut(ctx, admins, func(l string) string {
			return fmt.Sprintf(text(l, "overdue"), esc(client), esc(d.ProjectName), FormatMoney(d.RemainingCents, d.Currency), due)
		})
	}
}

func weekKey(day string) string {
	t, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return day
	}
	y, w := t.ISOWeek()
	return fmt.Sprintf("%d-W%02d", y, w)
}

// FormatMinutes renders a duration as "5h 30m".
func FormatMinutes(m int) string {
	h, rest := m/60, m%60
	switch {
	case h == 0:
		return fmt.Sprintf("%dm", rest)
	case rest == 0:
		return fmt.Sprintf("%dh", h)
	default:
		return fmt.Sprintf("%dh %dm", h, rest)
	}
}

// FormatMoney renders cents as "1 250.50 EUR".
func FormatMoney(cents int64, currency string) string {
	whole, frac := cents/100, cents%100
	s := fmt.Sprintf("%d", whole)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
	}
	if frac != 0 {
		fmt.Fprintf(&b, ".%02d", frac)
	}
	return b.String() + " " + currency
}
