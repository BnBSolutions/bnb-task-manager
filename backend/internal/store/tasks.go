package store

// Tasks: listing with filters (day, project, late), create and update, day order.

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Task is one piece of work inside a project.
type Task struct {
	ID               int64      `json:"id"`
	ProjectID        int64      `json:"project_id"`
	ProjectName      string     `json:"project_name"`
	Title            string     `json:"title"`
	Description      string     `json:"description"`
	Stage            string     `json:"stage"`
	Status           string     `json:"status"`
	EstimateMinutes  int        `json:"estimate_minutes"`
	PriceCents       int64      `json:"price_cents"` // extra work billed on top of the project, once done
	Currency         string     `json:"currency"`    // the project's
	Deadline         *string    `json:"deadline"`
	PlannedDate      *string    `json:"planned_date"`
	AssigneeID       *int64     `json:"assignee_id"`
	AssigneeName     *string    `json:"assignee_name"`
	SortOrder        int        `json:"sort_order"`
	DoneAt           *time.Time `json:"done_at"`
	ProposedByClient *int64     `json:"proposed_by_client"`
	ProposedBy       *string    `json:"proposed_by"`
	CommentCount     int        `json:"comment_count"`
	FileCount        int        `json:"file_count"`
	Late             bool       `json:"late"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// taskSelect needs $1 = today's local date.
const taskSelect = `SELECT t.id, t.project_id, p.name, t.title, t.description, t.stage, t.status, t.estimate_minutes, t.price_cents, p.currency,
	to_char(t.deadline, 'YYYY-MM-DD'), to_char(t.planned_date, 'YYYY-MM-DD'), t.assignee_id, u.name, t.sort_order,
	t.done_at, t.proposed_by_client, COALESCE(pc.name, NULLIF(sc.name, ''), NULLIF(sl.label, '')),
	(SELECT count(*) FROM messages m WHERE m.task_id = t.id),
	(SELECT count(*) FROM files f WHERE f.task_id = t.id),
	COALESCE(t.status IN ('todo', 'in_progress') AND (t.planned_date < $1::date OR t.deadline < $1::date), false),
	t.created_at, t.updated_at
FROM tasks t
JOIN projects p ON p.id = t.project_id
LEFT JOIN users u ON u.id = t.assignee_id
LEFT JOIN share_links sl ON sl.id = t.proposed_by_share
LEFT JOIN clients sc ON sc.id = sl.client_id
LEFT JOIN clients pc ON pc.id = t.proposed_by_client`

func scanTask(row pgx.Row) (Task, error) {
	var t Task
	err := row.Scan(&t.ID, &t.ProjectID, &t.ProjectName, &t.Title, &t.Description, &t.Stage, &t.Status,
		&t.EstimateMinutes, &t.PriceCents, &t.Currency, &t.Deadline, &t.PlannedDate, &t.AssigneeID, &t.AssigneeName, &t.SortOrder,
		&t.DoneAt, &t.ProposedByClient, &t.ProposedBy, &t.CommentCount, &t.FileCount, &t.Late, &t.CreatedAt, &t.UpdatedAt)
	return t, mapErr(err)
}

// TaskFilter narrows ListTasks. Zero values mean "any".
type TaskFilter struct {
	ProjectID  int64
	AssigneeID int64
	From, To   string // planned_date range, inclusive
	Unplanned  bool   // only tasks without a planned day
	LateOnly   bool
	Statuses   []string
}

// ListTasks returns tasks matching the filter, ordered for display.
func (s *Store) ListTasks(ctx context.Context, today string, f TaskFilter) ([]Task, error) {
	where := []string{"true"}
	args := []any{today}
	arg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}
	if f.ProjectID != 0 {
		where = append(where, "t.project_id = "+arg(f.ProjectID))
	}
	if f.AssigneeID != 0 {
		where = append(where, "t.assignee_id = "+arg(f.AssigneeID))
	}
	if f.From != "" {
		where = append(where, "t.planned_date >= "+arg(f.From)+"::date")
	}
	if f.To != "" {
		where = append(where, "t.planned_date <= "+arg(f.To)+"::date")
	}
	if f.Unplanned {
		where = append(where, "t.planned_date IS NULL")
	}
	if f.LateOnly {
		where = append(where, "t.status IN ('todo', 'in_progress') AND COALESCE(t.planned_date < $1::date OR t.deadline < $1::date, false)")
	}
	if len(f.Statuses) > 0 {
		where = append(where, "t.status = ANY("+arg(f.Statuses)+")")
	}
	rows, err := s.pool.Query(ctx, taskSelect+" WHERE "+strings.Join(where, " AND ")+`
		ORDER BY t.planned_date NULLS LAST, t.sort_order, t.id`, args...)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()
	out := []Task{}
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// TaskByID loads one task.
func (s *Store) TaskByID(ctx context.Context, today string, id int64) (Task, error) {
	return scanTask(s.pool.QueryRow(ctx, taskSelect+` WHERE t.id = $2`, today, id))
}

// TaskInput holds the editable task fields.
type TaskInput struct {
	ProjectID       Opt[int64]  `json:"project_id"`
	Title           Opt[string] `json:"title"`
	Description     Opt[string] `json:"description"`
	Stage           Opt[string] `json:"stage"`
	Status          Opt[string] `json:"status"`
	EstimateMinutes Opt[int]    `json:"estimate_minutes"`
	PriceCents      Opt[int64]  `json:"price_cents"`
	Deadline        Opt[string] `json:"deadline"`
	PlannedDate     Opt[string] `json:"planned_date"`
	AssigneeID      Opt[int64]  `json:"assignee_id"`
	SortOrder       Opt[int]    `json:"sort_order"`
}

// NewTaskMeta says who created a task.
type NewTaskMeta struct {
	CreatedBy        *int64
	ProposedByClient *int64
}

// CreateTask inserts a task at the end of its day and returns its id.
func (s *Store) CreateTask(ctx context.Context, in TaskInput, meta NewTaskMeta) (int64, error) {
	stage, status := val(in.Stage), val(in.Status)
	if stage == "" {
		stage = "production"
	}
	if status == "" {
		status = "todo"
	}
	var id int64
	err := s.pool.QueryRow(ctx, `INSERT INTO tasks
		(project_id, title, description, stage, status, estimate_minutes, deadline, planned_date, assignee_id,
		 created_by, proposed_by_client, price_cents, done_at, sort_order)
		VALUES ($1, $2, $3, $4, $5::text, $6, $7::date, $8::date, $9, $10, $11, $12,
		        CASE WHEN $5::text = 'done' THEN now() END,
		        COALESCE((SELECT max(sort_order) + 1 FROM tasks WHERE planned_date IS NOT DISTINCT FROM $8::date), 0))
		RETURNING id`,
		val(in.ProjectID), val(in.Title), val(in.Description), stage, status, val(in.EstimateMinutes),
		in.Deadline.Value, in.PlannedDate.Value, in.AssigneeID.Value, meta.CreatedBy, meta.ProposedByClient, val(in.PriceCents)).Scan(&id)
	return id, mapErr(err)
}

// UpdateTask applies a patch and keeps done_at in step with the status.
func (s *Store) UpdateTask(ctx context.Context, id int64, in TaskInput) error {
	var u updater
	addReq(&u, "project_id", in.ProjectID)
	addReq(&u, "title", in.Title)
	addReq(&u, "description", in.Description)
	addReq(&u, "stage", in.Stage)
	addReq(&u, "estimate_minutes", in.EstimateMinutes)
	addReq(&u, "price_cents", in.PriceCents)
	addOpt(&u, "deadline", in.Deadline)
	addOpt(&u, "planned_date", in.PlannedDate)
	addOpt(&u, "assignee_id", in.AssigneeID)
	addReq(&u, "sort_order", in.SortOrder)
	extra := []string{"updated_at = now()"}
	if in.Status.Set && in.Status.Value != nil {
		u.add("status", *in.Status.Value)
		n := len(u.args)
		extra = append(extra, fmt.Sprintf(
			"done_at = CASE WHEN $%d::text = 'done' THEN COALESCE(done_at, now()) ELSE NULL END", n))
	}
	if u.empty() {
		return nil
	}
	return u.exec(ctx, s.pool, "tasks", id, extra...)
}

// ReorderDay sets the order of tasks inside one planned day.
func (s *Store) ReorderDay(ctx context.Context, ids []int64) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		for i, id := range ids {
			if _, err := tx.Exec(ctx, `UPDATE tasks SET sort_order = $1 WHERE id = $2`, i, id); err != nil {
				return err
			}
		}
		return nil
	})
}

// DeleteTask removes a task.
func (s *Store) DeleteTask(ctx context.Context, id int64) error {
	return execOne(ctx, s.pool, `DELETE FROM tasks WHERE id = $1`, id)
}

// DayLoad is how much work is planned on one day.
type DayLoad struct {
	Date    string `json:"date"`
	Minutes int    `json:"minutes"`
	Tasks   int    `json:"tasks"`
}

// DayLoads sums estimates of open and done tasks per planned day.
func (s *Store) DayLoads(ctx context.Context, from, to string, assigneeID int64) ([]DayLoad, error) {
	rows, err := s.pool.Query(ctx, `SELECT to_char(planned_date, 'YYYY-MM-DD'), COALESCE(sum(estimate_minutes), 0), count(*)
		FROM tasks WHERE planned_date BETWEEN $1::date AND $2::date
		  AND status IN ('todo', 'in_progress', 'done')
		  AND ($3 = 0 OR assignee_id = $3)
		GROUP BY planned_date ORDER BY planned_date`, from, to, assigneeID)
	if err != nil {
		return nil, mapErr(err)
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (DayLoad, error) {
		var d DayLoad
		err := r.Scan(&d.Date, &d.Minutes, &d.Tasks)
		return d, err
	})
}
