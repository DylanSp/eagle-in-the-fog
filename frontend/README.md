# GHQ browser development

DEV-03 implements the application and packaging foundation from ADR-0048 and
the player-side boundary from ADR-0049. The Bellere bulletin and field notes
are disposable local examples. The app renders the bulletin as plain text and
preserves the draft in React state during view changes.

## Commands

The checked toolchain was Node 26.10.0, npm 11.19.1 and Go 1.27.4 on Linux
amd64. Exact JavaScript versions and transitive locks are recorded in
`package.json` and `package-lock.json`.

From the repository root:

```sh
npm --prefix frontend ci
make -j3 build
make test
make clean
```

`make build` and `make build-go` build the packaged GHQ through the same
`bin/ghq` target. `go build ./...`, `go test ./...`, `make test-go` and
`make race` remain usable without frontend assets or Node. To create a
Go-only GHQ executable, run `go build -o bin/ghq ./cmd/ghq`.

| Script | Effect |
|---|---|
| `npm run dev` | Start Vite for local frontend development. See configuration below. |
| `npm run typecheck` | Check strict TypeScript separately from Vite. |
| `npm test` | Run component and proxy tests once with Vitest. |
| `npm run build` | Replace `internal/ghq/web/dist/` with the production distribution. |

Run these scripts inside `frontend/` or use `npm --prefix frontend`.

## Development proxy

```sh
EAGLE_DEV_GHQ_TARGET=http://127.0.0.1:8080 EAGLE_DEV_PORT=5173 npm --prefix frontend run dev
```

Vite listens on `127.0.0.1` and fails if its selected port is occupied.
`EAGLE_DEV_PORT` defaults to 5173. Set `EAGLE_DEV_GHQ_TARGET` to an HTTP
origin with a numeric loopback address (`127.0.0.1` or `[::1]`) and an explicit
port. Vite forwards only paths beginning with `/api/` and preserves their
path and query. These server settings are separate from the browser's
`EAGLE_BROWSER_PUBLIC_` variable prefix. Keep credentials out of the frontend
tree and browser-prefixed variables.

The fixture shell uses local data and renders even when the GHQ target is
offline. The proxy test uses an in-process HTTP stub on an ephemeral port.
Run persistent development servers through the Sprite service workflow and
keep them local to the development environment.

## Packaging

`frontend/tasks.mk` builds the assets before compiling `bin/ghq` with
`-tags=webassets`. The tag requires the generated index and assets at compile
time. The embedded handler serves the index at `/` and Vite's hashed JS and
CSS at `/assets/` using GET and HEAD. The untagged handler returns 404.
There is no production Node runtime. GHQ's separate API mux owns `/api` and
`/api/`, with versioned player endpoints under `/api/v1/`.

DEV-05 can replace `src/App.tsx` while preserving the build and the packaging
adapter. Keep transient input state above independently switching views.
When adding local fonts or images to the production bundle, extend the
static route's asset allowlist, MIME handling and tests with the new types.
