package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const examplesSQL = `
CREATE TABLE fixture (id INTEGER PRIMARY KEY, label TEXT NOT NULL UNIQUE);
CREATE TABLE fixture_child (
    parent INTEGER NOT NULL REFERENCES fixture(id) DEFERRABLE INITIALLY DEFERRED
);
`

func privateDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	return dir
}

func openStore(t *testing.T, path string, role Role) *Store {
	t.Helper()
	store, err := Open(t.Context(), path, role)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Error(err)
		}
	})
	return store
}

func openFixture(t *testing.T) *Store {
	t.Helper()
	store := openStore(t, filepath.Join(privateDir(t), "commander.db"), Commander)
	if err := store.migrate(t.Context(), []string{commonBootstrapSQL, examplesSQL}, nil); err != nil {
		t.Fatal(err)
	}
	return store
}

func TestPrivateFilesAndRoleIsolation(t *testing.T) {
	ctx := t.Context()
	commanderPath := filepath.Join(privateDir(t), "command?mode=memory#%25.db")
	ghqPath := filepath.Join(privateDir(t), "ghq.db")
	commander := openStore(t, commanderPath, Commander)
	ghq := openStore(t, ghqPath, GHQ)
	common := []string{commonBootstrapSQL, examplesSQL}
	ghqMigrations := []string{ghqBootstrapSQL, ghqRecordsSQL, "CREATE TABLE ghq_fixture (id INTEGER REFERENCES fixture(id))"}
	for _, tc := range []struct {
		store *Store
		label string
		ghq   int
	}{
		{commander, "first command", 0},
		{ghq, "player command", 1},
	} {
		if err := tc.store.Migrate(ctx); err != nil {
			t.Fatal(err)
		}
		if err := tc.store.migrate(ctx, common, ghqMigrations); err != nil {
			t.Fatal(err)
		}
		if err := tc.store.migrate(ctx, common, ghqMigrations); err != nil {
			t.Fatal(err)
		}
		exec(t, tc.store, "INSERT INTO fixture VALUES (1, ?)", tc.label)
		if count := number(t, tc.store, "SELECT count(*) FROM sqlite_schema WHERE name = 'ghq_fixture'"); count != tc.ghq {
			t.Fatalf("GHQ table count = %d, want %d", count, tc.ghq)
		}
	}
	if err := commander.Close(); err != nil {
		t.Fatal(err)
	}
	reopened := openStore(t, commanderPath, Commander)
	if err := reopened.migrate(ctx, common, nil); err != nil {
		t.Fatal(err)
	}
	if number(t, reopened, "SELECT count(*) FROM fixture WHERE label = 'first command'") != 1 ||
		number(t, ghq, "SELECT count(*) FROM fixture WHERE label = 'player command'") != 1 {
		t.Fatal("command data did not remain distinct across close and reopen")
	}
	if _, err := Open(ctx, commanderPath, GHQ); !errors.Is(err, ErrRoleMismatch) {
		t.Fatalf("wrong role returned %v, want ErrRoleMismatch", err)
	}
	info, err := os.Stat(commanderPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		t.Fatal("database file is accessible to other users")
	}
}

func TestOpenRejectsUnsafeFilePaths(t *testing.T) {
	dir := privateDir(t)
	world := filepath.Join(dir, "world")
	if err := os.Mkdir(world, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(world, 0o755); err != nil {
		t.Fatal(err)
	}
	loose := filepath.Join(dir, "loose")
	if err := os.WriteFile(loose, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(loose, 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(loose, link); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{filepath.Join(world, "secret-db"), loose, link} {
		_, err := Open(t.Context(), path, Commander)
		if err == nil || strings.Contains(err.Error(), path) {
			t.Fatal("unsafe path was accepted or exposed in the error")
		}
	}
}

func TestMigrationRollbackAndRecovery(t *testing.T) {
	ctx := t.Context()
	store := openStore(t, filepath.Join(privateDir(t), "ghq.db"), GHQ)
	// Start with the historical metadata-only schema so this test can
	// replace the second migration with a deliberately faulty script.
	if err := store.migrate(ctx, []string{commonBootstrapSQL}, []string{ghqBootstrapSQL}); err != nil {
		t.Fatal(err)
	}
	common := []string{commonBootstrapSQL, examplesSQL}
	badGHQ := []string{ghqBootstrapSQL, `
		CREATE TABLE partial (id INTEGER);
		CREATE TABLE "sentinel-secret" (syntax error !!!);
	`}
	if err := store.migrate(ctx, common, badGHQ); err == nil || strings.Contains(err.Error(), "sentinel-secret") {
		t.Fatal("expected redacted migration failure")
	}
	if number(t, store, "SELECT max(version) FROM participant_schema_migrations") != 1 ||
		number(t, store, "SELECT max(version) FROM ghq_schema_migrations") != 1 ||
		number(t, store, "SELECT count(*) FROM sqlite_schema WHERE name IN ('fixture', 'partial')") != 0 {
		t.Fatal("failed GHQ migration left a partial schema or advanced a version")
	}
	fixedGHQ := []string{ghqBootstrapSQL, "CREATE TABLE ghq_fixture (id INTEGER REFERENCES fixture(id))"}
	if err := store.migrate(ctx, common, fixedGHQ); err != nil {
		t.Fatal(err)
	}
	if number(t, store, "SELECT max(version) FROM participant_schema_migrations") != 2 ||
		number(t, store, "SELECT max(version) FROM ghq_schema_migrations") != 2 {
		t.Fatal("recovery did not advance both streams")
	}
	if err := store.Migrate(ctx); !errors.Is(err, ErrNewerSchema) {
		t.Fatalf("older application got %v", err)
	}
}

func TestInvalidHistory(t *testing.T) {
	for name, mutation := range map[string]string{
		"gap":      "DELETE FROM participant_schema_migrations WHERE version = 1",
		"empty":    "DELETE FROM participant_schema_migrations",
		"checksum": "UPDATE participant_schema_migrations SET checksum = replace(hex(zeroblob(32)), '0', 'a') WHERE version = 2",
	} {
		t.Run(name, func(t *testing.T) {
			store := openFixture(t)
			exec(t, store, mutation)
			err := store.migrate(t.Context(), []string{commonBootstrapSQL, examplesSQL}, nil)
			if !errors.Is(err, ErrMigrationHistory) {
				t.Fatalf("got %v, want inconsistent history", err)
			}
		})
	}
}

func TestTransactionRollbackAndConnectionReuse(t *testing.T) {
	ctx := t.Context()
	store := openFixture(t)
	// Every replacement connection must enforce foreign keys.
	store.db.SetMaxIdleConns(0)
	exec(t, store, "INSERT INTO fixture VALUES (1, 'seed')")
	rejected := errors.New("sentinel-callback")
	var calls int
	err := store.WithTx(ctx, func(tx *sql.Tx) error {
		calls++
		if _, err := tx.ExecContext(ctx, "INSERT INTO fixture VALUES (2, 'first'), (3, 'second')"); err != nil {
			return err
		}
		return rejected
	})
	if !errors.Is(err, rejected) || calls != 1 || strings.Contains(fmt.Sprintf("%v %#v", err, err), "sentinel-callback") {
		t.Fatal("callback failure was not propagated safely once")
	}

	func() {
		defer func() {
			if recover() != rejected {
				t.Error("panic was not propagated")
			}
		}()
		err := store.WithTx(ctx, func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, "INSERT INTO fixture VALUES (4, 'panic')"); err != nil {
				t.Error(err)
			}
			panic(rejected)
		})
		t.Errorf("transaction returned %v instead of panicking", err)
	}()

	cancelCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	err = store.WithTx(cancelCtx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(cancelCtx, "INSERT INTO fixture VALUES (5, 'cancel')")
		cancel()
		return err
	})
	if !errors.Is(err, context.Canceled) || !errors.Is(err, ErrCommit) {
		t.Fatalf("got %v, want canceled commit", err)
	}

	err = store.WithTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "INSERT INTO fixture VALUES (6, 'constraint')"); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "INSERT INTO fixture_child VALUES (999)")
		return err
	})
	if !errors.Is(err, ErrCommit) {
		t.Fatalf("got %v, want deferred FK commit failure", err)
	}
	if number(t, store, "SELECT count(*) FROM fixture") != 1 ||
		number(t, store, "SELECT count(*) FROM fixture_child") != 0 {
		t.Fatal("failed transaction left partial rows")
	}
	exec(t, store, "INSERT INTO fixture VALUES (2, 'reuse')")
}

func TestIndependentConnectionsSerializeMigrationAndBoundLockWait(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(privateDir(t), "shared.db")
	first := openStore(t, path, Commander)
	other := openStore(t, path, Commander)
	result := make(chan error, 1)
	go func() { result <- first.Migrate(ctx) }()
	otherErr := other.Migrate(ctx)
	firstErr := <-result
	if otherErr != nil || firstErr != nil {
		t.Fatalf("concurrent migrate: %v, %v", otherErr, firstErr)
	}

	err := first.WithTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "UPDATE participant_schema_migrations SET version = version"); err != nil {
			return err
		}
		didRun := false
		// A larger context deadline guards the test independently of the SQLite busy timeout.
		waitCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		blocked := other.WithTx(waitCtx, func(*sql.Tx) error {
			didRun = true
			return nil
		})
		if blocked == nil || didRun || waitCtx.Err() != nil {
			t.Error("SQLite did not bound lock contention before the context deadline")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := other.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
}

func exec(t *testing.T, store *Store, query string, args ...any) {
	t.Helper()
	err := store.WithTx(t.Context(), func(tx *sql.Tx) error {
		_, err := tx.ExecContext(t.Context(), query, args...)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func number(t *testing.T, store *Store, query string) int {
	t.Helper()
	var result int
	err := store.WithTx(t.Context(), func(tx *sql.Tx) error {
		return tx.QueryRowContext(t.Context(), query).Scan(&result)
	})
	if err != nil {
		t.Fatal(err)
	}
	return result
}
