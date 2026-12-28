# DEV-02 · Isolated persistence foundations

**Objective** — Give adjudication and participant code separate, tested storage primitives. Start from integrated DEV-01. Follow the [shared contracts and handoff](README.md), ADR-0023–24, ADR-0015–16, ADR-0027 and ADR-0031–32. INV-07 affects local integration availability. INV-05 and supervised INV-03 remain separate.

## Deliverables and sole write scope

Own go.mod, go.sum, internal/adjudicator/storage/ and internal/participant/storage/ including package-local migrations, tests and usage notes. No command or Makefile changes. Pin these candidates verified against Go proxy manifests on 28 December. Compilation and behavior still require tests.

| Store | Driver and fit | Go minimum |
|---|---|---|
| Adjudicator | [pgx/v5 v5.14.1](https://proxy.golang.org/github.com/jackc/pgx/v5/@v/v5.14.1.mod) for native PostgreSQL transactions and dedicated sessions | 1.25.0 |
| Participant | [modernc.org/sqlite v1.64.0](https://proxy.golang.org/modernc.org/sqlite/@v/v1.64.0.mod) through database/sql for CGO-free builds. Keep the driver's matching libc dependency | 1.26.0 |

## Contracts

- Each package owns Open, Close, Migrate and WithTx operations. Pass context for I/O, explicit connection settings or private file path and participant schema role. Validate connectivity, close on partial failure and document lifecycle. No global connection, implicit environment selection or common SQL dialect abstraction. Never log DSNs. Require encrypted PostgreSQL connections with certificate verification.
- Adjudicator alone uses PostgreSQL. Preserve access to a dedicated session for future ownership locking. Each command gets its own SQLite file, GHQ included. Use a private directory, enable foreign keys on every connection and bound contention waits. A single connection per file is sufficient initially. Keep all callback work on its transaction.
- Embed ordered, immutable SQL migrations with independent version tracking for PostgreSQL, common SQLite and GHQ-only extensions. Apply common before extensions. Reject unsupported newer versions and inconsistent history. Serialize startup migration per store. Commit schema and version together. Bootstrap metadata only. Use test migrations for domain-free example tables.
- WithTx invokes a callback once, commits on success, rolls back on error or panic and propagates panic after cleanup. Surface commit failures distinctly without automatic retries. Keep transactions short. No inference or external calls inside them.

## Acceptance and handoff

1. Run make test, make race where supported and CGO_ENABLED=0 go build ./... . Test temporary SQLite files by default. Verify distinct command data, GHQ-only extension isolation, constraints, close/reopen durability and bounded concurrent access.
2. Provide an explicit integration command using `go test -tags=integration -count=1 ./internal/adjudicator/storage/...` and EAGLE_TEST_POSTGRES_DSN. Require an explicitly designated disposable local test service and restricted test credentials. Fail that command clearly if unavailable. Create unique test databases per run, close sessions and drop only databases created by that run. Exercise two concurrent isolated databases. Never fall back to a normal campaign DSN or provision a service. Report missing INV-07 prerequisites.
3. On both engines test fresh setup, repeated migration, upgrade, invalid history, injected migration failure with unchanged version and successful recovery, commit, callback error, panic, cancellation and subsequent reuse. Verify a failed multi-write leaves no partial rows. Check error output for secret leakage.
4. Provide [common handoff](README.md) plus package signatures, migration naming and ordering, driver pins, integration prerequisites and evidence of cleanup. Identify any unverified driver assumptions for DEV-07.

Exclude campaign schemas, authorization records, advisory lock lifecycle, optimistic campaign updates, request reconciliation, restart, backup and restore. Preserve those ADR requirements for later tasks.
