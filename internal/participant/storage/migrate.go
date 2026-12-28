package storage

import (
	"context"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
)

//go:embed migrations/common/001_history.sql
var commonBootstrapSQL string

//go:embed migrations/ghq/001_history.sql
var ghqBootstrapSQL string

//go:embed migrations/ghq/002_records.sql
var ghqRecordsSQL string

var (
	ErrMigrationHistory = errors.New("sqlite: inconsistent migration history")
	ErrNewerSchema      = errors.New("sqlite: schema version is newer than this application")
	ErrRoleMismatch     = errors.New("sqlite: database belongs to a different participant role")
)

const (
	commonHistory = "participant_schema_migrations"
	ghqHistory    = "ghq_schema_migrations"

	participantRoleQuery = "SELECT role FROM participant_storage_role WHERE singleton = 1"
)

// Migrate applies the common stream, followed by GHQ extensions where
// applicable, in one immediate transaction.
func (s *Store) Migrate(ctx context.Context) error {
	return s.migrate(ctx, []string{commonBootstrapSQL}, []string{ghqBootstrapSQL, ghqRecordsSQL})
}

func (s *Store) migrate(ctx context.Context, common, ghq []string) error {
	return s.withTx(ctx, func(tx *sql.Tx) error {
		hasCommon, err := historyExists(ctx, tx, commonHistory)
		if err != nil {
			return err
		}
		hasGHQ, err := historyExists(ctx, tx, ghqHistory)
		if err != nil {
			return err
		}
		if !hasCommon && hasGHQ {
			return ErrMigrationHistory
		}
		if hasCommon {
			if err := checkRole(tx.QueryRowContext(ctx, participantRoleQuery), s.role); err != nil {
				return err
			}
			if hasGHQ != (s.role == GHQ) {
				return ErrMigrationHistory
			}
		}

		if err := migrateStream(ctx, tx, commonHistory, hasCommon, common); err != nil {
			return err
		}
		if !hasCommon {
			if _, err := tx.ExecContext(ctx, "INSERT INTO participant_storage_role(singleton, role) VALUES (1, ?)", s.role); err != nil {
				return safeError("sqlite: record participant role", err)
			}
		}
		if s.role == GHQ {
			return migrateStream(ctx, tx, ghqHistory, hasGHQ, ghq)
		}
		return nil
	})
}

func checkRole(row *sql.Row, expected Role) error {
	var stored Role
	if err := row.Scan(&stored); err != nil {
		return safeError(ErrMigrationHistory.Error(), errors.Join(ErrMigrationHistory, err))
	}
	if stored != expected {
		return ErrRoleMismatch
	}
	return nil
}

func historyExists(ctx context.Context, tx *sql.Tx, table string) (bool, error) {
	var exists bool
	err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM main.sqlite_schema WHERE type = 'table' AND name = ?)", table).Scan(&exists)
	return exists, safeError("sqlite: inspect migration history", err)
}

// table is one of the package's two fixed history table names.
func migrateStream(ctx context.Context, tx *sql.Tx, table string, exists bool, migrations []string) error {
	current := 0
	if exists {
		var err error
		current, err = checkHistory(ctx, tx, table, migrations)
		if err != nil {
			return err
		}
	}
	for index, script := range migrations[current:] {
		version := current + index + 1
		if _, err := tx.ExecContext(ctx, script); err != nil {
			return safeError(fmt.Sprintf("sqlite: apply %s version %d", table, version), err)
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO "+table+"(version, checksum) VALUES (?, ?)", version, checksum(script)); err != nil {
			return safeError(fmt.Sprintf("sqlite: record %s version %d", table, version), err)
		}
	}
	return nil
}

func checkHistory(ctx context.Context, tx *sql.Tx, table string, migrations []string) (int, error) {
	rows, err := tx.QueryContext(ctx, "SELECT version, checksum FROM "+table+" ORDER BY version")
	if err != nil {
		return 0, safeError("sqlite: read migration history", err)
	}
	defer rows.Close()
	current := 0
	for rows.Next() {
		var version int
		var hash string
		if err := rows.Scan(&version, &hash); err != nil {
			return 0, safeError(ErrMigrationHistory.Error(), errors.Join(ErrMigrationHistory, err))
		}
		if version > len(migrations) {
			return 0, ErrNewerSchema
		}
		if version != current+1 || hash != checksum(migrations[version-1]) {
			return 0, ErrMigrationHistory
		}
		current = version
	}
	if err := rows.Err(); err != nil {
		return 0, safeError("sqlite: read migration history", err)
	}
	if current == 0 {
		return 0, ErrMigrationHistory
	}
	return current, nil
}

func checksum(script string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(script)))
}
