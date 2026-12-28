# DEV-01 · Repository and executable foundation

**Objective** — Provide a clean build and test baseline from which three sessions can work independently. No predecessor. Read the [shared contracts and handoff](README.md) and ADR-0016, ADR-0031 and ADR-0032. Apply ADR-0010, ADR-0015 and ADR-0029 to binary boundaries.

## Deliverables and sole write scope

- Root go.mod, go.sum if needed, Makefile, .gitignore and a concise development section in the project README. Use the agreed module, Go 1.27.4 baseline and standard library. Document prerequisites, native build, test, race, cleanup, output paths and future Compose distinction. Link the briefs.
- Create cmd/{launcher,adjudicator,commander,ghq,calc} with main.go, run.go and smoke tests, plus the agreed GHQ assets.go. Build matching binary names. Use a thin main that maps errors to a nonzero exit. With no arguments return successfully without side effects. Keep smoke tests valid after DEV-04.
- Document internal/ layout and ownership without placeholder libraries. Reserve internal/adjudicator/ for authority with a nested internal/ for private world code, internal/participant/ for private participant services, internal/ghq/ for player services. Keep shared calculations explicit-input and independent of I/O. Reserve frontend/, prompts/ and scenarios/ as separate resources.
- Implement [build and wiring](README.md#build-and-wiring-agreement). Define build, test and clean as phony aggregates depending on Go-specific targets. Set the default goal explicitly. Expose bin/ghq as an always-rebuilt target with an initially empty GHQ_BUILD_FLAGS variable in its go build recipe. Allow the fragment to append flags and add prerequisites before compilation. Ignore bin/, frontend/node_modules/, generated asset output at internal/ghq/web/dist/ and worktree-local secrets. Keep lockfiles tracked.

## Boundaries

No drivers, frontend setup, runtime configuration framework, real calculations, Python wrapper, networking, containers, CI system or deployment. Keep operator dependencies out of participant binaries. Leave scenario-specific Compose generation open under ADR-0031.

## Acceptance and handoff

1. From a clean checkout without credentials run make, make clean, make build, make test, make race where supported, go vet ./... and gofmt checks. Verify repeatable success, five executable outputs, no tracked changes or stray unignored artifacts and a clean rebuild.
2. Exercise each no-argument entry in tests and smoke-run the binaries. Verify GHQ placeholder returns 404 with httptest. Confirm no application connects, binds, writes state or requires a live service. Check binary import boundaries with go list -deps.
3. Follow the [common handoff](README.md). Include exact run signatures, binary target names, fragment inclusion order and a path ownership list for the primary to confirm before delegation. Flag any toolchain incompatibility.
