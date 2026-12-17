package store

// Files stored as bytea, linked to a project and optionally a task.

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// File is an uploaded document: a contract, a TZ (specification) or an attachment.
type File struct {
	ID         int64     `json:"id"`
	ProjectID  int64     `json:"project_id"`
	TaskID     *int64    `json:"task_id"`
	Kind       string    `json:"kind"`
	Name       string    `json:"name"`
	Mime       string    `json:"mime"`
	SizeBytes  int64     `json:"size_bytes"`
	UploadedBy *string   `json:"uploaded_by"`
	CreatedAt  time.Time `json:"created_at"`
}

const fileSelect = `SELECT f.id, f.project_id, f.task_id, f.kind, f.name, f.mime, f.size_bytes, u.name, f.created_at
	FROM files f LEFT JOIN users u ON u.id = f.uploaded_by`

func collectFiles(rows pgx.Rows, err error) ([]File, error) {
	if err != nil {
		return nil, mapErr(err)
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (File, error) {
		var f File
		err := r.Scan(&f.ID, &f.ProjectID, &f.TaskID, &f.Kind, &f.Name, &f.Mime, &f.SizeBytes, &f.UploadedBy, &f.CreatedAt)
		return f, err
	})
}

// ProjectFiles lists every file of a project, task attachments included.
func (s *Store) ProjectFiles(ctx context.Context, projectID int64) ([]File, error) {
	return collectFiles(s.pool.Query(ctx, fileSelect+` WHERE f.project_id = $1 ORDER BY f.created_at DESC`, projectID))
}

// TaskFiles lists the attachments of a task.
func (s *Store) TaskFiles(ctx context.Context, taskID int64) ([]File, error) {
	return collectFiles(s.pool.Query(ctx, fileSelect+` WHERE f.task_id = $1 ORDER BY f.created_at DESC`, taskID))
}

// CreateFile stores a file with its bytes.
func (s *Store) CreateFile(ctx context.Context, f File, data []byte, uploadedBy int64) (int64, error) {
	var id int64
	err := s.pool.QueryRow(ctx, `INSERT INTO files (project_id, task_id, kind, name, mime, size_bytes, data, uploaded_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`,
		f.ProjectID, f.TaskID, f.Kind, f.Name, f.Mime, len(data), data, uploadedBy).Scan(&id)
	return id, mapErr(err)
}

// FileData returns a file's metadata and bytes.
func (s *Store) FileData(ctx context.Context, id int64) (File, []byte, error) {
	var f File
	var data []byte
	err := s.pool.QueryRow(ctx, `SELECT id, project_id, task_id, kind, name, mime, size_bytes, created_at, data
		FROM files WHERE id = $1`, id).Scan(&f.ID, &f.ProjectID, &f.TaskID, &f.Kind, &f.Name, &f.Mime, &f.SizeBytes, &f.CreatedAt, &data)
	return f, data, mapErr(err)
}

// DeleteFile removes a file.
func (s *Store) DeleteFile(ctx context.Context, id int64) error {
	return execOne(ctx, s.pool, `DELETE FROM files WHERE id = $1`, id)
}
