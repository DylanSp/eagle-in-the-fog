# Participant storage

DEV-02 implements the SQLite storage primitives for ADR-0024. Each autonomous command and GHQ owns a distinct private file. Keep these files outside the analytical workspace. Pass paths from trusted runtime configuration. The driver is modernc.org/sqlite v1.64.0 with modernc.org/libc v1.80.1 and builds without CGO.

- `Open(ctx, path, Commander | GHQ) (*Store, error)` checks connectivity and the existing database role. Use a private directory with mode `0700`. New files are created with mode `0600`. Each physical connection enables foreign keys and limits SQLite lock waits to 250 ms. Each store opens at most one connection. Give I/O contexts deadlines to bound waiting for that connection.
- Call `store.Migrate(ctx) error` successfully before dependent work. It serializes startup with an immediate SQLite transaction, applies common migrations before GHQ extensions and records the file's role. Other processes opening the same file must supply that role.
- `store.WithTx(ctx, func(*sql.Tx) error) error` uses an immediate transaction and invokes the callback once after beginning. Use the supplied transaction for all statements and close any rows. Return an error to roll back. A panic propagates after cleanup. Check `errors.Is(err, ErrCommit)` for a commit-stage error. Finish work before `store.Close() error`.
- Storage errors use fixed messages and support `errors.Is` checks without printing file paths, SQL or callback and driver causes. Keep transaction callbacks short and local to storage. Run inference and external requests outside them.

Each stream starts at 1. Add the next zero-padded SQL file in `migrations/common/` or `migrations/ghq/` and append its embedded contents to the matching ordered list in `Migrate`. Never edit a released migration. The histories track versions and migration checksums independently. Any failure rolls back pending changes across both streams, including metadata. Commander files contain only the common stream. Shipped migrations create metadata only. DEV-07 can add GHQ-specific tables through this extension stream and should enforce record and revision rules in its own repository methods.

`go test ./internal/participant/storage` uses temporary private files and checks durability, isolation, lock contention, foreign keys, migration history, rollback and recovery. Tests remove their temporary directories.
