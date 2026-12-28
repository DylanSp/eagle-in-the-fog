package storage

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

//go:embed migrations/001_history.sql
var bootstrapSQL string

var (
	ErrMigrationHistory = errors.New("postgresql: inconsistent migration history")
	ErrNewerSchema      = errors.New("postgresql: schema version is newer than this application")
)

// Migrate applies pending migrations as one transaction.
func (s *Store) Migrate(ctx context.Context) error {
	return s.migrate(ctx, []string{bootstrapSQL})
}

func (s *Store) migrate(ctx context.Context, migrations []string) error {
	// Read each catalog statement from a fresh snapshot after acquiring
	// the migration lock, even if the server defaults to stronger isolation.
	return s.withTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		// Reserve this database-local transaction lock for migrations only.
		// It is released by commit or rollback.
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1, $2)", int32(0x4541474c), int32(1)); err != nil {
			return safeError("postgresql: lock migrations", err)
		}

		var exists bool
		err := tx.QueryRow(ctx, "SELECT to_regclass('public.adjudicator_schema_migrations') IS NOT NULL").Scan(&exists)
		if err != nil {
			return safeError("postgresql: inspect migration history", err)
		}
		if exists {
			current, err := checkHistory(ctx, tx, migrations)
			if err != nil {
				return err
			}
			return applyMigrations(ctx, tx, migrations, current)
		}
		return applyMigrations(ctx, tx, migrations, 0)
	})
}

func checkHistory(ctx context.Context, tx pgx.Tx, migrations []string) (int, error) {
	rows, err := tx.Query(ctx, "SELECT version, checksum FROM public.adjudicator_schema_migrations ORDER BY version")
	if err != nil {
		return 0, safeError("postgresql: read migration history", err)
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
		return 0, safeError("postgresql: read migration history", err)
	}
	if current == 0 {
		return 0, ErrMigrationHistory
	}
	return current, nil
}

func applyMigrations(ctx context.Context, tx pgx.Tx, migrations []string, current int) error {
	for index, script := range migrations[current:] {
		version := current + index + 1
		// A migration can contain several SQL statements.
		if _, err := tx.Exec(ctx, script, pgx.QueryExecModeSimpleProtocol); err != nil {
			return safeError(fmt.Sprintf("postgresql: apply migration %d", version), err)
		}
		if _, err := tx.Exec(ctx, "INSERT INTO public.adjudicator_schema_migrations(version, checksum) VALUES ($1, $2)", version, checksum(script)); err != nil {
			return safeError(fmt.Sprintf("postgresql: record migration %d", version), err)
		}
	}
	return nil
}

func checksum(script string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(script)))
}
