# Foundation task contracts

Planning only · 28 December 2026 · ODR v0.33 · ADRs through 0053

Read this page with the assigned brief, [AGENTS.md](../../../AGENTS.md), the [strategy](../development-strategy.md), [plan](../implementation-plan.md) and the cited [decisions](../../architecture/decisions/). The following are local engineering choices for these increments. Escalate conflicts before changing an interface or crossing ownership. No open gameplay decision needs resolution to assign these tasks.

## Assignment and ownership transfer

1. After authorization, the primary session assigns [DEV-01](DEV-01.md) on a dedicated branch and worktree. Review and merge it first. Record the integrated SHA and verify independent worktrees and concurrent sessions before parallel assignment.
2. Branch [DEV-02](DEV-02.md), [DEV-03](DEV-03.md) and [DEV-04](DEV-04.md) from that same SHA in separate worktrees. Supply branch, path and unique resource suffix per assignment. Use separate local output, databases, ports and any Compose projects and volumes. Serialize if isolation is uncertain.
3. DEV-02 takes sole ownership of go.mod and go.sum. DEV-03 owns npm manifests and its Make fragment. DEV-04 uses the standard library. The primary retains the root Makefile, root ignores, README, authoritative docs and cross-task integration after DEV-01. Report needed changes with a proposed diff. Never edit another worktree.
4. For each merge the primary reviews scope and ADR compliance and runs the combined deterministic checks below on the proposed tree. Repeat from clean generated state after all three. Review before DEV-05–07.

## Build and wiring agreement

- Module `github.com/DylanSp/eagle-in-the-fog`. Baseline observed here is Go 1.27.4 on linux/amd64, Node 26.10.0 and npm 11.19.1. Record actual versions used. Pin direct dependencies exactly and commit lock data. Coordinate tooling changes. No global installs.
- Root `make build` writes five binaries to ignored `bin/`. `make test` runs Go tests plus registered frontend tests. `make race` runs Go race tests where supported. `make clean` removes owned build outputs only. DEV-01 includes optional `frontend/tasks.mk` from root. DEV-03 adds prerequisites to recipe-free aggregate targets via that fragment. Keep Go-only builds and tests usable without Node or generated assets.
- DEV-01 creates `cmd/ghq/assets.go` defining `func playerAssets() http.Handler` (initially a 404 handler). DEV-03 replaces just this adapter and supplies the asset package. DEV-01's GHQ main passes the handler to `run` in `cmd/ghq/run.go`. DEV-04 owns run.go after integration of DEV-01. Keep the handler testable in-process. No running server required. Reserve `/api/` for GHQ JSON, with player routes under `/api/v1/`. Never fall through to the SPA there. Keep private gameplay transport separate.
- DEV-01 gives each command a `run` stub returning an error (nil for successful smoke execution), with arguments and stdout/stderr injectable, plus the GHQ handler parameter. Freeze exact signatures at handoff. DEV-04 may edit all five main.go and run.go files. Storage opens explicitly in tests only. No cross-branch imports of unmerged packages.
- Combined checks use clean, build, test and race in order, plus DEV-02's explicit PostgreSQL suite against an approved isolated local target and DEV-03's packaged GHQ test. Run npm ci in frontend before building once DEV-03 lands. Record blocked checks separately. Never count skipped integration checks as evidence.

## Limits and handoff for every brief

No implementation is authorized by these briefs alone. Follow the [investigation plan](../feasibility-investigations.md). No provisioning, deployment, paid or live inference, generated script execution or supervised investigations. Keep any inference simulated. INV-07 compatibility remains open. Report gaps and continue independent checks. No campaign Compose stack here. INV-08 is separate and supervised. PRE-01–03 gate foundational models. Exclude world state, scenarios, actions, observations, resolution, timing, prompts and tool inventories. Keep fixtures disposable and controls test-only.

Commit small tested changes on the assigned branch. Return branch, base and commit SHAs, changed paths, contract or dependency changes, exact commands and results, skipped checks with reasons, assumptions, remaining risks and requested coordinator actions. Remove only resources created for the run. Include no credentials. The primary updates authoritative documentation and records unresolved exceptions.
