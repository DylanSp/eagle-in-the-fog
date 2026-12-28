# Adjudicator storage

DEV-02 implements the storage primitives for ADR-0023. ADR-0015, ADR-0016 and ADR-0027 restrict this package and its credentials to the adjudicator. The Go driver is pgx/v5 v5.14.1.

- `Open(ctx, Settings{Host, Port, Database, User, Password, Roots}) (*Store, error)` opens and verifies a small pool. Supply an explicit host, port, database, user and password through trusted adjudicator configuration. Supply a root pool for a private CA or leave it nil for system roots. The driver verifies server identity using TLS 1.2 or newer with a single configured TCP host.
- Call `store.Migrate(ctx) error` before starting dependent work. `store.WithTx(ctx, func(pgx.Tx) error) error` runs the callback once after beginning a transaction. Use the supplied transaction for all statements and close any rows. Return a callback error to roll back. A panic propagates after cleanup. Commit-stage errors match `ErrCommit` via `errors.Is` and are never retried automatically. An eventual request handler must reconcile uncertain commits through durable request identity.
- `store.OpenDedicated(ctx) (*pgx.Conn, error)` opens an independent physical session suitable for future advisory ownership locking. Callers must close the session themselves. Keep direct pgx errors and connection configuration private. Close dedicated sessions and finish transactions before `store.Close()` and stop using the store after closing.
- Storage errors expose fixed operational messages and preserve `errors.Is` classification. They omit raw callback or driver causes from formatted output. Avoid logging credentials, connection data and raw errors from use of the native session.

Add migrations as zero-padded SQL files under `migrations/` and append their embedded scripts in numeric order in `Migrate`. Never edit a released migration. The PostgreSQL history records consecutive versions and checksums. The database-local transaction advisory lock with keys `0x4541474c, 1` serializes startup migration. Pending schema changes and history advance together. Migration scripts use the default `public` schema and must be transactional. The database role needs schema DDL and history DML permissions. The checked-in migration creates metadata only. Campaign schema and the future dedicated ownership lock lifecycle are separate.

## Verification

Ordinary `go test ./...` exercises explicit settings, TLS policy and error redaction without a database. Use the repository's [local PostgreSQL Compose setup](../../../README.md#local-postgresql) to start the test service and run the tagged suite. To use another disposable local service, supply a restricted non-superuser role with CREATEDB and enable TLS. Set `EAGLE_TEST_POSTGRES_DSN` to a PostgreSQL URL with a literal loopback address, explicit port, maintenance database, username, password and `sslmode=verify-full`. The test CA must verify the loopback IP. An optional `sslrootcert` points to its PEM file, with system roots used otherwise. Keep the value out of shell history and logs.

```sh
go test -tags=integration -count=1 ./internal/adjudicator/storage/...
```

The suite creates two randomly named databases per run, exercises them concurrently, closes their sessions and pools and drops only the databases it created. The command fails if no DSN is configured. The Compose setup covers the storage suite. Full campaign Compose compatibility remains open under INV-07.
