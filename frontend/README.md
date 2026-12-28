# GHQ browser development

DEV-03 establishes the application and packaging foundation from ADR-0048
and the player-side boundary from ADR-0049. DEV-05 adds the fictional Valmont
and Bellere command workspace from ADR-0051 through ADR-0053. All fixture data
lives in `src/fixtures.ts`. Fixture controls run locally and use explicit steps
instead of wall-clock delays. Reloading resets the demonstration.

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

## Fictional workflow

1. Locate Bellere Bridge with the map search or use the arrow and zoom keys
   while the map has focus. Compare Moreau and Petit's reports and attach
   either original to a message.
2. Send a staff message and use **Complete fixture reply** to see the checked
   example, including its assessment cutoff, references and illustration.
   **Replace conversation** clears conversation illustrations and retains
   any staff draft. End a pending consultation and use **Deliver late fixture
   reply** to exercise rejection of that completion.
3. Open **Review staff draft** or compose directly under **Correspondence**.
   Inspect the exact recipient, contents and terms. A warning requires an
   explicit override for the reviewed text. Editing a revisable approval
   returns the dispatch to draft.
4. Use **Advance one hour**, **Process fixture hour** and **Finish fixture
   hour**. At 10:00 the urgent banner pauses play with a decision due. Dismiss
   the banner and record the fixture decision before resuming explicitly.
   At 12:00 acknowledge fixture recovery, then progress to completion at
   14:00. The background survey expires at 10:00 independently of staff work.

React renders the SVG map. D3 Selection and D3 Zoom (both 3.0.0) attach to
its stable viewport, with type declarations at 3.0.11 and 3.0.8 respectively.
Search and keyboard navigation use the same D3 behavior as mouse gestures.

Future player projections will need permitted geography, surveyed routes and
distances, current HQ disclosures, attributed intelligence with distinct
described and receipt times, and illustration lifetimes. The desk also needs
safe structured reference targets, transcript and assessment cutoffs, exact
dispatch terms and rights, received evidence, assignment instructions and
deadlines, and the permitted campaign phase and decisions. The fixture
records are local presentation inputs. The existing Vite proxy and packaged
asset routes stay in use.
