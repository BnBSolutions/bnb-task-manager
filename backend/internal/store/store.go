// Package store holds every database query of the application.
package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	// ErrNotFound is returned when a row does not exist.
	ErrNotFound = errors.New("not found")
	// ErrConflict is returned when a unique constraint is violated.
	ErrConflict = errors.New("already exists")
	// ErrInvalid is returned when a referenced row does not exist or a check fails.
	ErrInvalid = errors.New("invalid data")
)

// Store wraps the connection pool.
type Store struct {
	pool *pgxpool.Pool
	// Today returns the local date (YYYY-MM-DD); the server sets it to its time zone.
	Today func() string
}

// New creates a Store.
func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, Today: func() string { return time.Now().UTC().Format(time.DateOnly) }}
}

// Pool exposes the pool for health checks.
func (s *Store) Pool() *pgxpool.Pool { return s.pool }

// Opt is a JSON field that remembers whether it was sent at all, so a PATCH
// can tell "leave unchanged" (absent) from "clear" (null).
type Opt[T any] struct {
	Set   bool
	Value *T
}

// UnmarshalJSON implements json.Unmarshaler.
func (o *Opt[T]) UnmarshalJSON(b []byte) error {
	o.Set = true
	if string(b) == "null" {
		o.Value = nil
		return nil
	}
	var v T
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	o.Value = &v
	return nil
}

// Of returns a set Opt holding v.
func Of[T any](v T) Opt[T] { return Opt[T]{Set: true, Value: &v} }

// updater collects "column = $n" fragments for a dynamic UPDATE.
type updater struct {
	sets []string
	args []any
}

func (u *updater) add(column string, value any) {
	u.args = append(u.args, value)
	u.sets = append(u.sets, fmt.Sprintf("%s = $%d", column, len(u.args)))
}

func addOpt[T any](u *updater, column string, o Opt[T]) {
	if o.Set {
		u.add(column, o.Value)
	}
}

// addReq adds a non-nullable column; a null value is ignored.
func addReq[T any](u *updater, column string, o Opt[T]) {
	if o.Set && o.Value != nil {
		u.add(column, *o.Value)
	}
}

func (u *updater) empty() bool { return len(u.sets) == 0 }

// exec runs "UPDATE table SET ... WHERE id = $n" and reports ErrNotFound.
func (u *updater) exec(ctx context.Context, q querier, table string, id int64, extra ...string) error {
	if u.empty() && len(extra) == 0 {
		return nil
	}
	sets := append(append([]string{}, u.sets...), extra...)
	args := append(append([]any{}, u.args...), id)
	sql := fmt.Sprintf("UPDATE %s SET %s WHERE id = $%d", table, strings.Join(sets, ", "), len(args))
	tag, err := q.Exec(ctx, sql, args...)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

type querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// mapErr turns driver errors into the package's sentinel errors.
func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return ErrConflict
		case "23503", "23514", "22007", "22008", "22P02":
			return fmt.Errorf("%w: %s", ErrInvalid, pgErr.Message)
		}
	}
	return err
}

func execOne(ctx context.Context, q querier, sql string, args ...any) error {
	tag, err := q.Exec(ctx, sql, args...)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// dateCol formats a DATE column as YYYY-MM-DD text so it scans into *string.
func dateCol(col string) string { return fmt.Sprintf("to_char(%s, 'YYYY-MM-DD')", col) }

// prefixed puts a table alias in front of every column of a comma list.
func prefixed(prefix, cols string) string {
	parts := strings.Split(cols, ",")
	for i, p := range parts {
		parts[i] = prefix + strings.TrimSpace(p)
	}
	return strings.Join(parts, ", ")
}
