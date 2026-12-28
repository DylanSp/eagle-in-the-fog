# Development strategy

28 December 2026 · F3b.2, F3c · PRE-05, MVP-01–04

Use the [implementation plan](implementation-plan.md) for sequencing and the [investigation plan](feasibility-investigations.md) for supervised work. Accepted [ADRs](../architecture/decisions/) govern behavior. Escalate conflicts and unresolved design questions before relying on a new interpretation.

## Development environment

Run most autonomous development in one development Sprite. Keep the primary session on main. Verify worktree isolation and concurrent agent operation before relying on parallel execution. Start with two or three implementation agents, each in a separate Git worktree on a dedicated task branch from an integrated baseline.

Worktrees share host resources. Separate test databases, ports, Compose project names and volumes. Coordinate changes to global tooling. Check Compose support early under INV-07. Use the [local development configuration](../architecture/decisions/0031-local-development.md) within the development Sprite where supported. If blocked, continue independent tests and flag the need for a compatible integration environment.

The [production launcher](../architecture/decisions/0026-campaign-provisioning.md) runs on the operator's machine. Test that path separately under INV-04 even if launcher tests also run in the development Sprite. Deployed campaigns use their own Sprites.

## Delegation and integration

1. The primary session owns delegation, main, shared contracts, authoritative documentation and integration. Agree on contracts before assigning dependent work. Give shared build files and dependency manifests a single owner at a time.
2. Prepare a task brief under `docs/planning/tasks/` shortly before assignment. Include the task ID, goal, relevant decision IDs, dependencies, file ownership, contracts, exclusions, unresolved questions, acceptance criteria, tests and handoff expectations.
3. Each agent implements, tests and commits small changes on its branch. Report commits, tests and results, gaps, assumptions and blockers. Flag out-of-scope changes to the coordinator.
4. Before merging, the primary session reviews the diff against the brief and ADRs and runs the combined deterministic regression suite with the proposed changes. Integrate frequently. Reserve human review for consequential decisions, exceptions and supervised investigations.
5. Before release, verify deployed permissions, infrastructure, recovery and complete player workflows against the agreed scope. Record outstanding gaps explicitly.

No autonomous provisioning or deployment. Every real-model testing exercise requires explicit human authorization, including after INV-08. Use simulated inference by default. Keep ordinary regression tests independent of Fly credentials and paid inference.

## Verification by increment

Follow [ADR-0032](../architecture/decisions/0032-deterministic-testing.md). Keep early UI and harness examples replaceable. Once the scenario schema exists, use fictional playable scenarios with normal validation and keep test controls outside gameplay.

| Start | Coverage |
|---|---|
| DEV-01–02 | Go unit tests and race detection where supported. Exercise migrations, transaction rollback and isolated database state. |
| DEV-03–05 | Vitest and React Testing Library for rendering, interactions, preserved workspace state and failure handling. |
| DEV-06–07 | Simulate tool calls, malformed responses, permission failures and retries. Verify durable records, revisions and authorization. |
| VS-01 | Playwright with Chromium for consultation, draft review, approval, refresh, reconnection and control takeover. |
| VS-02 | Exercise hourly barriers, replay, restart, isolation and deployed integration. Verify each infrastructure capability as it becomes available. |
| VS-03 onward | Add rule-level edge cases and interactions with each subsystem. Refine expected outcomes after PRE-01. |

Use lightweight automation. Defer extensive CI infrastructure and numerical coverage targets.

### Reusable cases

| Fixture | Expected evidence |
|---|---|
| Contradictory reports and interrupted consultation | Preserve both sources, distinguish estimates, retain pending conversation and intervention rights. |
| Dispatch race and lost acknowledgment | Respect cutoffs, withdrawal rights and revocation. Reconcile without duplicate execution. |
| Hidden formation | Compare permitted disclosures, validation, estimates, metadata and model inputs in paired worlds under [ADR-0015](../architecture/decisions/0015-security-verification.md). |
| March, report and missing courier | Exercise delayed communication and movement. No automatic delivery or failure disclosure. |
| Crossing columns and reinforced battle | Verify occupancy, staggered arrival, authority transfer and hidden reserves. |
| Campaign endurance | Check supply, fatigue, midnight and pre-battle accounting without double counting. |
| Interrupted campaign | Preserve decisions through restart and coordinated restoration. Separately verify hourly checksums under [ADR-0019](../architecture/decisions/0019-mechanical-replay.md). |

## Real-model evaluation and iteration

Follow [ADR-0046](../architecture/decisions/0046-agent-evaluation.md). Automate objective checks and present representative failures to the human reviewer. Assess staff usefulness, subordinate interpretation and initiative, coherent opposition, meaningful uncertainty and responsiveness. Keep subjective judgments separate from deterministic assertions.

Use operator-only diagnostics to measure typical and slow hours excluding pauses and pacing waits, reply latency, maintenance backlog, wake and communication overhead, retries, failed cycles, fallbacks and expenditure by task and model. Use development Maximum playback to measure throughput. Retain [pacing goals](../architecture/decisions/0043-reasoning-budgets.md) and [spending safeguards](../architecture/decisions/0045-inference-expenditure.md).

Prioritize fixes in this order.

1. Disclosure, authorization and security failures.
2. Incorrect mechanics, lost actions and unrecoverable state.
3. Agent failures and fundamental operational errors.
4. Player comprehension, staff usefulness and pacing.
5. Mechanical refinement, balance and visual polish.
