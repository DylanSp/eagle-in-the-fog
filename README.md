# Eagle in the Fog

A Napoleonic operational wargame for Fly.io Hack-mas 2026, inspired by _Flight of the Eagle_ and _Cataphracts_.

One player commands an army with advice from a persistent AI chief of staff. Autonomous commanders interpret orders and act on incomplete information. Orders and reports take time to travel. A simulation engine owns game state and resolves actions mechanically.

## Important Documentation

- [Game design](docs/design/game-design-document.md) covers agreed gameplay and scope.
- [Open decisions](docs/design/open-decisions-register.md) tracks unresolved and deferred work.
- [Architecture](docs/architecture/) records technical decisions.
- [AGENTS.md](AGENTS.md) gives repository instructions to LLM agents.

## Development

Use Go 1.27.4 and GNU Make. The foundation was verified on Linux amd64.
Race detection also requires a supported Go platform and a C compiler.
For a packaged GHQ build or the full test suite, first run
`npm --prefix frontend ci`. See the [frontend guide](frontend/README.md)
for the tested Node and npm versions, proxy configuration and build details.
For Go-only checks, run `go build ./...` and `make test-go` without Node or
generated assets.

| Command | Result |
|---|---|
| `make` or `make build` | Build `bin/launcher`, `bin/adjudicator`, `bin/commander`, `bin/ghq` and `bin/calc` |
| `make test` | Run Go tests and any registered frontend tests |
| `make race` | Run Go tests with the race detector |
| `make clean` | Remove generated targets owned by the build |

Each binary exits successfully and silently with no arguments. Keep local
credentials in `.env`, `.env.local` or `.secrets/` if needed by later work.
`compose.dev.yaml` currently provides local PostgreSQL for adjudicator storage tests.
The future operator `compose.yaml` will run the launcher for remote campaigns.
Scenario-specific Compose generation remains open under
[ADR-0031](docs/architecture/decisions/0031-local-development.md).

### Local PostgreSQL

Install Docker with Compose and OpenSSL 3. From the repository root:

```sh
scripts/dev-postgres.sh prepare
docker compose -f compose.dev.yaml up -d --wait
scripts/dev-postgres.sh test -race
```

Compose publishes PostgreSQL at `127.0.0.1:55432` and retains its data in a
project-scoped volume. The preparation script creates a certificate for that
loopback address and two random passwords in the ignored
`.secrets/dev-postgres/` directory. Re-running preparation reuses those files.
Keep them with the volume. The tests connect with certificate verification
and a non-superuser role that can create disposable databases.

Set `EAGLE_DEV_POSTGRES_PORT` for both Compose and the test script when the
default port is occupied. For concurrent checkouts, use distinct ports and
pass a different `-p` project name to each Compose command.
Run `docker compose -f compose.dev.yaml down` to remove the container and
network while keeping the volume.

### Repository layout

| Path | Responsibility |
|---|---|
| `cmd/launcher` | Operator provisioning and campaign lifecycle |
| `cmd/adjudicator` | Authoritative campaign operations |
| `cmd/commander` | Autonomous commander workflow |
| `cmd/ghq` | Player interface and staff workflow |
| `cmd/calc` | Standalone analytical calculations |
| `internal/adjudicator/` | Adjudicator services, with private world code under `internal/adjudicator/internal/` |
| `internal/participant/` | Private participant services |
| `internal/ghq/` | Player services |
| `frontend/`, `prompts/`, `scenarios/` | Browser source, prompts and scenario resources in separate trees |

Keep operator dependencies in the launcher. Construct participant-facing
records explicitly at the adjudicator boundary. Shared calculations take
every input explicitly and are independent of I/O and campaign state.
See [ADR-0016](docs/architecture/decisions/0016-application-structure.md).

### Foundation task contracts

Each command has `run(args []string, stdout, stderr io.Writer) error`.
GHQ adds `assets http.Handler` as the final parameter, supplied by
`playerAssets() http.Handler` in `cmd/ghq/assets.go`. Reserve `/api/` for GHQ
JSON and `/api/v1/` for player routes. Route API requests independently of
browser assets and keep private gameplay transport separate.

Root `build`, `test` and `clean` are phony aggregates with `build-go`,
`test-go` and `clean-go` prerequisites. `bin/ghq` rebuilds on every request
and uses `GHQ_BUILD_FLAGS`. The root Makefile optionally
includes `frontend/tasks.mk` after the native target definitions so the
fragment can extend aggregates, add `bin/ghq` prerequisites and append flags.
Keep dependency lockfiles tracked.

See the [shared contracts](docs/planning/tasks/README.md) and briefs for
[DEV-01](docs/planning/tasks/DEV-01.md), [DEV-02](docs/planning/tasks/DEV-02.md),
[DEV-03](docs/planning/tasks/DEV-03.md) and [DEV-04](docs/planning/tasks/DEV-04.md).
