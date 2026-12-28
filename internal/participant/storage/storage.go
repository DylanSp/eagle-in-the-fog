package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

type Role string

const (
	Commander Role = "commander"
	GHQ       Role = "ghq"
)

type Store struct {
	db   *sql.DB
	role Role
}

var ErrCommit = errors.New("sqlite: commit failed")

// Open verifies a private on-disk database. The parent directory must already
// exist. Assign each command a distinct path outside agent workspaces.
func Open(ctx context.Context, path string, role Role) (*Store, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if role != Commander && role != GHQ {
		return nil, errors.New("sqlite: invalid participant role")
	}
	if path == "" || filepath.Base(path) == "." {
		return nil, errors.New("sqlite: invalid database path")
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, safeError("sqlite: resolve database path", err)
	}
	if err := prepareFile(path); err != nil {
		return nil, err
	}

	// SQLite interprets query parameters in a file URI. Escape the path first.
	file := url.URL{Scheme: "file", Path: filepath.ToSlash(path)}
	options := url.Values{
		"mode":    {"rw"},
		"_pragma": {"foreign_keys(1)", "busy_timeout(250)"},
		"_txlock": {"immediate"},
	}
	file.RawQuery = options.Encode()
	db, err := sql.Open("sqlite", file.String())
	if err != nil {
		return nil, safeError("sqlite: initialize connection", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, safeError("sqlite: connect", err)
	}
	store := &Store{db: db, role: role}
	if err := store.checkExistingRole(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return store, nil
}

func (s *Store) checkExistingRole(ctx context.Context) error {
	var exists bool
	err := s.db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM main.sqlite_schema WHERE type = 'table' AND name = ?)", commonHistory).Scan(&exists)
	if err != nil || !exists {
		return safeError("sqlite: inspect participant role", err)
	}
	return checkRole(s.db.QueryRowContext(ctx, participantRoleQuery), s.role)
}

func prepareFile(path string) error {
	dir, err := os.Lstat(filepath.Dir(path))
	if err != nil || !dir.IsDir() || dir.Mode().Perm()&0o077 != 0 {
		return errors.New("sqlite: database directory must be private")
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	switch {
	case err == nil:
		return safeError("sqlite: close new database file", file.Close())
	case !errors.Is(err, os.ErrExist):
		return safeError("sqlite: create database file", err)
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o077 != 0 {
		return errors.New("sqlite: database file must be private and regular")
	}
	return nil
}

func (s *Store) Close() error {
	return safeError("sqlite: close database", s.db.Close())
}

// WithTx runs work once. The callback owns its statements and rows and must
// leave commit and rollback to WithTx.
func (s *Store) WithTx(ctx context.Context, work func(*sql.Tx) error) (err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return safeError("sqlite: begin transaction", err)
	}
	defer func() {
		if rollback := tx.Rollback(); rollback != nil && !errors.Is(rollback, sql.ErrTxDone) {
			err = errors.Join(err, errors.New("sqlite: rollback failed"))
		}
	}()
	if err := work(tx); err != nil {
		switch err {
		case ErrMigrationHistory, ErrNewerSchema, ErrRoleMismatch:
			return err
		}
		if _, safe := err.(operationError); safe {
			return err
		}
		return safeError("sqlite: transaction callback failed", err)
	}
	if err := tx.Commit(); err != nil {
		// database/sql can report ErrTxDone if its rollback won the race
		// with Commit after cancellation. Preserve the context error.
		if ctx.Err() != nil && errors.Is(err, sql.ErrTxDone) {
			err = ctx.Err()
		}
		return errors.Join(ErrCommit, safeError("sqlite: transaction did not commit", err))
	}
	return nil
}

type operationError struct {
	message string
	cause   error
}

func (e operationError) Error() string { return e.message }
func (e operationError) Is(target error) bool {
	return errors.Is(e.cause, target)
}

func (e operationError) Format(out fmt.State, verb rune) {
	if verb == 'q' {
		fmt.Fprintf(out, "%q", e.message)
		return
	}
	fmt.Fprint(out, e.message)
}

func safeError(message string, cause error) error {
	if cause == nil {
		return nil
	}
	return operationError{message: message, cause: cause}
}
