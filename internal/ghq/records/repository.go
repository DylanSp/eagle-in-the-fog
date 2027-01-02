// Package records persists private GHQ administrative records for trusted Go callers.
package records

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"unicode/utf8"

	"github.com/DylanSp/eagle-in-the-fog/internal/participant/storage"
)

var (
	ErrStore           = errors.New("ghq records: migrated GHQ store required")
	ErrStorage         = errors.New("ghq records: storage operation failed")
	ErrCommitUncertain = errors.New("ghq records: commit outcome uncertain")
	ErrInvalid         = errors.New("ghq records: invalid input")
	ErrUnauthorized    = errors.New("ghq records: actor is not permitted")
	ErrNotFound        = errors.New("ghq records: record not found")
	ErrRequestReuse    = errors.New("ghq records: request ID already used with different input")
	ErrConflict        = errors.New("ghq records: revision conflict")
	ErrActive          = errors.New("ghq records: an active conversation already exists")
	ErrPending         = errors.New("ghq records: a player message is already pending")
	ErrInactive        = errors.New("ghq records: conversation is ended")
	ErrObsolete        = errors.New("ghq records: request is no longer pending")
	ErrWarning         = errors.New("ghq records: explicit warning override required")
	ErrApproved        = errors.New("ghq records: draft revision already approved")
)

type Repository struct {
	store *storage.Store
}

// New verifies the expected GHQ role and migration. The caller owns the store lifecycle.
func New(ctx context.Context, store *storage.Store) (*Repository, error) {
	if store == nil {
		return nil, ErrStore
	}
	var ready bool
	err := store.WithTx(ctx, func(tx *sql.Tx) error {
		return tx.QueryRowContext(ctx, `SELECT EXISTS (
			SELECT 1 FROM participant_storage_role, ghq_schema_migrations
			WHERE singleton = 1 AND role = 'ghq' AND version = 2
		)`).Scan(&ready)
	})
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, ErrStore
	}
	if !ready {
		return nil, ErrStore
	}
	return &Repository{store: store}, nil
}

// Actor identifies the authenticated principal supplied by the trusted caller.
type Actor struct {
	Campaign string
	ID       string
	Role     Role
}

type Role string

const (
	Player Role = "player"
	Staff  Role = "staff"
)

// Request must carry the same ID and semantic input on retry.
type Request struct {
	Actor Actor
	ID    string
}

func (a Actor) valid() bool {
	return nonemptyText(a.Campaign) && nonemptyText(a.ID) && (a.Role == Player || a.Role == Staff)
}

func nonemptyText(value string) bool {
	return value != "" && utf8.ValidString(value)
}

func newID() string {
	var random [16]byte
	rand.Read(random[:])
	return hex.EncodeToString(random[:])
}

func (r *Repository) transaction(ctx context.Context, work func(*sql.Tx) error) error {
	err := r.store.WithTx(ctx, work)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, storage.ErrCommit):
		return ErrCommitUncertain
	case errors.Is(err, context.Canceled):
		return context.Canceled
	case errors.Is(err, context.DeadlineExceeded):
		return context.DeadlineExceeded
	case errors.Is(err, sql.ErrNoRows):
		return ErrNotFound
	default:
		return ErrStorage
	}
}

type scanner interface {
	Scan(...any) error
}

func read[T any](ctx context.Context, r *Repository, scan func(scanner) (T, error), query string, args ...any) (T, error) {
	var value T
	err := r.transaction(ctx, func(tx *sql.Tx) error {
		var err error
		value, err = scan(tx.QueryRowContext(ctx, query, args...))
		return err
	})
	if err != nil {
		var zero T
		return zero, err
	}
	return value, nil
}

func list[T any](ctx context.Context, r *Repository, scan func(scanner) (T, error), query string, args ...any) ([]T, error) {
	var values []T
	err := r.transaction(ctx, func(tx *sql.Tx) error {
		var err error
		values, err = collect(ctx, tx, scan, query, args...)
		return err
	})
	if err != nil {
		return nil, err
	}
	return values, nil
}

func collect[T any](ctx context.Context, tx *sql.Tx, scan func(scanner) (T, error), query string, args ...any) ([]T, error) {
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var values []T
	for rows.Next() {
		value, err := scan(rows)
		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, rows.Err()
}

func staffMutation[T any](ctx context.Context, r *Repository, actor Actor, work func(*sql.Tx) (outcome[T], error)) (T, error) {
	var result outcome[T]
	if actor.Role != Staff {
		return result.Value, ErrUnauthorized
	}
	if !actor.valid() {
		return result.Value, ErrInvalid
	}
	err := r.transaction(ctx, func(tx *sql.Tx) error {
		var err error
		result, err = work(tx)
		return err
	})
	if err != nil {
		var zero T
		return zero, err
	}
	return result.Value, result.Err()
}
