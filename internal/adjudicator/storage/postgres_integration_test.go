//go:build integration

package storage

import (
	"context"
	"crypto/rand"
	"crypto/x509"
	"errors"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

const fixtureSQL = `
CREATE TABLE fixture (id integer PRIMARY KEY, label text NOT NULL UNIQUE);
CREATE TABLE fixture_child (
    parent integer NOT NULL REFERENCES fixture(id) DEFERRABLE INITIALLY DEFERRED
);
`

func TestPostgreSQLIntegration(t *testing.T) {
	settings := testSettings(t)
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	admin, err := Open(ctx, settings)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	conn, err := admin.OpenDedicated(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { closeTestConnection(t, conn) })
	var limitedRole bool
	err = conn.QueryRow(ctx, `SELECT rolcreatedb AND NOT (rolsuper OR rolcreaterole OR rolreplication OR rolbypassrls)
		FROM pg_catalog.pg_roles WHERE rolname = current_user`).Scan(&limitedRole)
	if err != nil || !limitedRole {
		t.Fatal("integration credentials must designate a restricted CREATEDB role")
	}

	// Allocate both databases before the subtests run in parallel so that
	// the administrative pgx session is never used concurrently.
	for _, label := range []string{"first-command", "second-command"} {
		database := "eagle_dev02_" + strings.ToLower(rand.Text())
		quoted := pgx.Identifier{database}.Sanitize()
		if _, err := conn.Exec(ctx, "CREATE DATABASE "+quoted+" TEMPLATE template0"); err != nil {
			t.Fatal("create disposable integration database failed")
		}
		t.Cleanup(func() {
			cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if _, err := conn.Exec(cleanup, "DROP DATABASE "+quoted); err != nil {
				t.Error("drop disposable integration database failed")
			}
		})
		databaseSettings := settings
		databaseSettings.Database = database
		t.Run(label, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()
			store, err := Open(ctx, databaseSettings)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(store.Close)
			testMigrations(t, ctx, store)
			testTransactions(t, ctx, store, label)
		})
	}
}

func testSettings(t *testing.T) Settings {
	t.Helper()
	dsn := os.Getenv("EAGLE_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Fatal("EAGLE_TEST_POSTGRES_DSN is required for an explicitly designated disposable local PostgreSQL service")
	}
	u, err := url.Parse(dsn)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.User == nil || u.Fragment != "" {
		t.Fatal("integration DSN must be a PostgreSQL URL")
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		t.Fatal("invalid integration DSN query")
	}
	for key, values := range query {
		if (key != "sslmode" && key != "sslrootcert") || len(values) != 1 {
			t.Fatal("integration DSN allows only sslmode and sslrootcert options")
		}
	}
	address, addressErr := netip.ParseAddr(u.Hostname())
	port, portErr := strconv.ParseUint(u.Port(), 10, 16)
	password, _ := u.User.Password()
	database := strings.TrimPrefix(u.Path, "/")
	if addressErr != nil || !address.IsLoopback() || address.Zone() != "" || portErr != nil || port == 0 ||
		database == "" || strings.Contains(database, "/") || u.User.Username() == "" || password == "" ||
		query.Get("sslmode") != "verify-full" {
		t.Fatal("integration DSN needs a literal loopback address, explicit port, database, credentials and sslmode=verify-full")
	}
	settings := Settings{Host: u.Hostname(), Port: uint16(port), Database: database, User: u.User.Username(), Password: password}
	if path := query.Get("sslrootcert"); path != "" && path != "system" {
		pem, err := os.ReadFile(path)
		settings.Roots = x509.NewCertPool()
		if err != nil || !settings.Roots.AppendCertsFromPEM(pem) {
			t.Fatal("could not load integration service CA")
		}
	}
	return settings
}

func testMigrations(t *testing.T, ctx context.Context, store *Store) {
	t.Helper()
	// Two sessions race to initialize the same disposable database.
	result := make(chan error, 1)
	go func() { result <- store.Migrate(ctx) }()
	otherErr := store.Migrate(ctx)
	firstErr := <-result
	if firstErr != nil || otherErr != nil {
		t.Fatalf("concurrent migration: %v, %v", firstErr, otherErr)
	}
	if err := store.Migrate(ctx); err != nil {
		t.Fatal(err)
	}

	bad := []string{bootstrapSQL, fixtureSQL, `
		CREATE TABLE partial (id integer);
		CREATE TABLE "sentinel-migration-secret" (syntax error !!!);
	`}
	if err := store.migrate(ctx, bad); err == nil {
		t.Fatal("expected failed migration")
	} else {
		assertSafe(t, err, "sentinel-migration-secret")
	}
	if pgCount(t, ctx, store, "SELECT max(version) FROM adjudicator_schema_migrations") != 1 ||
		pgCount(t, ctx, store, "SELECT count(*) FROM pg_catalog.pg_tables WHERE schemaname = 'public' AND tablename IN ('fixture', 'partial')") != 0 {
		t.Fatal("failed migration left a partial schema or advanced a version")
	}

	current := []string{bootstrapSQL, fixtureSQL}
	if err := store.migrate(ctx, current); err != nil {
		t.Fatal(err)
	}
	if err := store.Migrate(ctx); !errors.Is(err, ErrNewerSchema) {
		t.Fatalf("older application got %v", err)
	}
	pgExec(t, ctx, store, "DELETE FROM adjudicator_schema_migrations WHERE version = 1")
	if err := store.migrate(ctx, current); !errors.Is(err, ErrMigrationHistory) {
		t.Fatalf("migration gap returned %v", err)
	}
	pgExec(t, ctx, store, "INSERT INTO adjudicator_schema_migrations VALUES (1, repeat('a', 64))")
	if err := store.migrate(ctx, current); !errors.Is(err, ErrMigrationHistory) {
		t.Fatalf("checksum mismatch returned %v", err)
	}
	pgExec(t, ctx, store, "UPDATE adjudicator_schema_migrations SET checksum = $1 WHERE version = 1", checksum(bootstrapSQL))
	if err := store.migrate(ctx, current); err != nil {
		t.Fatal(err)
	}
}

func testTransactions(t *testing.T, ctx context.Context, store *Store, label string) {
	t.Helper()
	if pgCount(t, ctx, store, "SELECT count(*) FROM fixture") != 0 {
		t.Fatal("disposable databases share fixture data")
	}
	pgExec(t, ctx, store, "INSERT INTO fixture VALUES (1, $1)", label)
	conn, err := store.OpenDedicated(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { closeTestConnection(t, conn) })
	var actual string
	// Session scoping requires a distinct backend from the pool and verified TLS.
	if err := conn.QueryRow(ctx, "SELECT label FROM fixture WHERE id = 1").Scan(&actual); err != nil || actual != label {
		t.Fatal("dedicated session did not see the expected isolated data")
	}
	if conn.PgConn().PID() == uint32(pgCount(t, ctx, store, "SELECT pg_backend_pid()")) ||
		!pgxTLS(t, ctx, conn) {
		t.Fatal("dedicated session must use a separate encrypted connection")
	}

	rejected := errors.New("sentinel-callback")
	calls := 0
	err = store.WithTx(ctx, func(tx pgx.Tx) error {
		calls++
		if _, err := tx.Exec(ctx, "INSERT INTO fixture VALUES (2, 'first'), (3, 'second')"); err != nil {
			return err
		}
		return rejected
	})
	if !errors.Is(err, rejected) || calls != 1 {
		t.Fatal("callback failure was not propagated once")
	}
	assertSafe(t, err, "sentinel-callback")

	func() {
		defer func() {
			if recover() != rejected {
				t.Error("panic was not propagated")
			}
		}()
		err := store.WithTx(ctx, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, "INSERT INTO fixture VALUES (4, 'panic')"); err != nil {
				t.Error("insert before panic failed")
			}
			panic(rejected)
		})
		t.Errorf("transaction returned %v instead of panicking", err)
	}()

	cancelCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	err = store.WithTx(cancelCtx, func(tx pgx.Tx) error {
		_, err := tx.Exec(cancelCtx, "INSERT INTO fixture VALUES (5, 'cancel')")
		cancel()
		return err
	})
	if !errors.Is(err, context.Canceled) || !errors.Is(err, ErrCommit) {
		t.Fatalf("got %v, want canceled commit", err)
	}

	err = store.WithTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "INSERT INTO fixture VALUES (6, 'constraint')"); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, "INSERT INTO fixture_child VALUES (999)")
		return err
	})
	if !errors.Is(err, ErrCommit) {
		t.Fatalf("got %v, want deferred FK commit failure", err)
	}
	if pgCount(t, ctx, store, "SELECT count(*) FROM fixture") != 1 ||
		pgCount(t, ctx, store, "SELECT count(*) FROM fixture_child") != 0 {
		t.Fatal("failed transaction left partial rows")
	}
	pgExec(t, ctx, store, "INSERT INTO fixture VALUES (2, 'reuse')")
}

func pgxTLS(t *testing.T, ctx context.Context, conn *pgx.Conn) bool {
	t.Helper()
	var enabled bool
	if err := conn.QueryRow(ctx, "SELECT ssl FROM pg_catalog.pg_stat_ssl WHERE pid = pg_backend_pid()").Scan(&enabled); err != nil {
		t.Fatal("query dedicated session TLS status failed")
	}
	return enabled
}

func closeTestConnection(t *testing.T, conn *pgx.Conn) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := conn.Close(ctx); err != nil {
		t.Error("close dedicated test session failed")
	}
}

func pgExec(t *testing.T, ctx context.Context, store *Store, sql string, args ...any) {
	t.Helper()
	err := store.WithTx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, sql, args...)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func pgCount(t *testing.T, ctx context.Context, store *Store, sql string) int {
	t.Helper()
	var number int
	err := store.WithTx(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, sql).Scan(&number)
	})
	if err != nil {
		t.Fatal(err)
	}
	return number
}
