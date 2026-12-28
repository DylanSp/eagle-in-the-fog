# DEV-03 · Browser build and embedded GHQ assets

**Objective** — Deliver a minimal interactive React shell, development proxy and reproducible single-binary production packaging for DEV-05. Start from integrated DEV-01. Apply the [shared contracts and handoff](README.md), ADR-0048–49, ADR-0015–16, ADR-0027 and ADR-0032. ADR-0051–52 guide later workspace work.

## Deliverables and sole write scope

Own frontend/ including tasks.mk, its package manifests, tests and development notes, internal/ghq/web/ and cmd/ghq/assets.go. No Go dependencies or edits to command startup, root files or DEV-04 routing.

- Use npm, React DOM, strict TypeScript, Vite, CSS Modules and CSS variables. Pin mutually compatible stable direct versions including types, Vitest, React Testing Library and a DOM test environment. Commit package-lock.json. Document the tested runtime and npm scripts dev, typecheck, test (single run) and build. Type-check separately from Vite transpilation.
- Render a small keyboard-operable fictional example with editable text and an independent view toggle. Keep input across view changes. Provide a testable failure and retry state using injected local data. Treat untrusted strings as text. No live data requirement.
- Configure Vite on loopback with a selectable strict port. Proxy only /api/ to an explicit local GHQ target, retaining path and query. Fail clearly on bad configuration. Never expose service credentials to client code. Test with a disposable loopback stub. No dependency on a DEV-04 listener.
- Build local hashed assets into ignored internal/ghq/web/dist/ with stale output removed. In the web package use a production build tag `webassets` for go:embed and a complementary untagged 404 fallback. Expose `web.Handler() http.Handler` in both. Delegate playerAssets to it. Embed only the distribution. No source maps, external assets or development server in release.
- Extend [Make targets](README.md#build-and-wiring-agreement) through frontend/tasks.mk. Build assets before every packaged GHQ compilation, including parallel make. Append -tags=webassets to GHQ_BUILD_FLAGS for that binary and packaged tests only. Ensure a missing build fails closed. Include typecheck, frontend tests and tagged asset tests in make test, building assets as needed. Clean dist via make clean.

## Acceptance and handoff

1. From clean generated state run npm ci in frontend, then make build, make test and make clean from root. Repeat with parallel build. Verify plain go test ./... still works without dist. Verify tagged compilation fails with dist absent.
2. Test rendering, keyboard interaction, preservation of edits, failure/retry and literal hostile markup. Verify proxy forwarding and that non-API paths stay local.
3. With Go httptest exercise the packaged adapter for GET and HEAD /, referenced JS and CSS with correct MIME types, missing assets, traversal, directories, unsupported methods and /api/ misses. Serve only the index and intended assets. No directory listing, arbitrary files or HTML fallback for API errors. Verify packaged serving independent of working directory and Node.
4. Include scripts, exact versions, proxy settings, build tag, asset paths, test evidence and DEV-05 extension points in the [common handoff](README.md).

Exclude map, D3, workspace panels, campaign controls, routing libraries, sessions, synchronization and API types. Defer type generation tooling until dedicated Go player contracts exist. No invented gameplay DTOs or authentication bypass.
