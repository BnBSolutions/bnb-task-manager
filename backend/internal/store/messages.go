package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// Message is a comment on a task, or a question or answer on a project.
type Message struct {
	ID             int64     `json:"id"`
	ProjectID      int64     `json:"project_id"`
	ProjectName    string    `json:"project_name"`
	TaskID         *int64    `json:"task_id"`
	TaskTitle      *string   `json:"task_title"`
	AuthorUserID   *int64    `json:"author_user_id"`
	AuthorShareID  *int64    `json:"author_share_id"`
	AuthorClientID *int64    `json:"author_client_id"`
	AuthorName     string    `json:"author_name"`
	FromClient     bool      `json:"from_client"`
	Body           string    `json:"body"`
	IsQuestion     bool      `json:"is_question"`
	Resolved       bool      `json:"resolved"`
	CreatedAt      time.Time `json:"created_at"`
}

const messageSelect = `SELECT m.id, m.project_id, p.name, m.task_id, t.title, m.author_user_id, m.author_share_id, m.author_client_id,
	COALESCE(u.name, ac.name, NULLIF(c.name, ''), NULLIF(s.label, ''), ''),
	m.author_share_id IS NOT NULL OR m.author_client_id IS NOT NULL,
	m.body, m.is_question, m.resolved, m.created_at
FROM messages m
JOIN projects p ON p.id = m.project_id
LEFT JOIN tasks t ON t.id = m.task_id
LEFT JOIN users u ON u.id = m.author_user_id
LEFT JOIN share_links s ON s.id = m.author_share_id
LEFT JOIN clients c ON c.id = s.client_id
LEFT JOIN clients ac ON ac.id = m.author_client_id`

func collectMessages(rows pgx.Rows, err error) ([]Message, error) {
	if err != nil {
		return nil, mapErr(err)
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Message, error) {
		var m Message
		err := r.Scan(&m.ID, &m.ProjectID, &m.ProjectName, &m.TaskID, &m.TaskTitle, &m.AuthorUserID, &m.AuthorShareID,
			&m.AuthorClientID, &m.AuthorName, &m.FromClient, &m.Body, &m.IsQuestion, &m.Resolved, &m.CreatedAt)
		return m, err
	})
}

// ProjectMessages returns the project-level conversation (not task comments).
func (s *Store) ProjectMessages(ctx context.Context, projectID int64) ([]Message, error) {
	return collectMessages(s.pool.Query(ctx, messageSelect+` WHERE m.project_id = $1 AND m.task_id IS NULL ORDER BY m.created_at`, projectID))
}

// TaskMessages returns the comments of a task.
func (s *Store) TaskMessages(ctx context.Context, taskID int64) ([]Message, error) {
	return collectMessages(s.pool.Query(ctx, messageSelect+` WHERE m.task_id = $1 ORDER BY m.created_at`, taskID))
}

// OpenQuestions returns client questions nobody has marked answered.
func (s *Store) OpenQuestions(ctx context.Context) ([]Message, error) {
	return collectMessages(s.pool.Query(ctx, messageSelect+` WHERE m.is_question AND NOT m.resolved ORDER BY m.created_at`))
}

// CreateMessage inserts a message and returns it.
func (s *Store) CreateMessage(ctx context.Context, m Message) (Message, error) {
	var id int64
	err := s.pool.QueryRow(ctx, `INSERT INTO messages (project_id, task_id, author_user_id, author_share_id, body, is_question, author_client_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
		m.ProjectID, m.TaskID, m.AuthorUserID, m.AuthorShareID, m.Body, m.IsQuestion, m.AuthorClientID).Scan(&id)
	if err != nil {
		return Message{}, mapErr(err)
	}
	return s.MessageByID(ctx, id)
}

// MessageByID loads a message.
func (s *Store) MessageByID(ctx context.Context, id int64) (Message, error) {
	msgs, err := collectMessages(s.pool.Query(ctx, messageSelect+` WHERE m.id = $1`, id))
	if err != nil {
		return Message{}, err
	}
	if len(msgs) == 0 {
		return Message{}, ErrNotFound
	}
	return msgs[0], nil
}

// SetMessageResolved marks a question answered or open.
func (s *Store) SetMessageResolved(ctx context.Context, id int64, resolved bool) error {
	return execOne(ctx, s.pool, `UPDATE messages SET resolved = $2 WHERE id = $1`, id, resolved)
}

// ResolveProjectQuestions marks every open question of a project answered.
func (s *Store) ResolveProjectQuestions(ctx context.Context, projectID int64) error {
	_, err := s.pool.Exec(ctx, `UPDATE messages SET resolved = true WHERE project_id = $1 AND is_question AND NOT resolved`, projectID)
	return err
}

// DeleteMessage removes a message.
func (s *Store) DeleteMessage(ctx context.Context, id int64) error {
	return execOne(ctx, s.pool, `DELETE FROM messages WHERE id = $1`, id)
}
