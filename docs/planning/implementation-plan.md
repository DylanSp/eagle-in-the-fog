# Implementation plan

28 December 2026 · F3b.1, F3b.3, F4 · PRE-01–06, MVP-01–04

DEV-01–04 have merged. The remaining tasks and slices are planned. Use the [Hack-mas delivery plan](hackathon-delivery.md) for scope, acceptance and provisional checkpoints. Reassess estimates after INV-08 and the rules review. This plan does not start implementation.

## Work alongside the rules review

Use the [DEV-01–07 task briefs and shared contracts](tasks/README.md) for assignment. After Discussion F, prioritize DEV-01–04 alongside supervised [INV-08 and PRE-01](feasibility-investigations.md). Integrate DEV-01 first. Then run DEV-02, DEV-03 and DEV-04 in parallel with explicit file ownership. Review each prerequisite before assigning its second-wave task under the [development strategy](development-strategy.md). DEV-05–07 can run concurrently in separate worktrees alongside supervised INV-08 and PRE-01. Neither investigation gates these briefs.

| ID | Depends on | Deliverable and initial verification | Decisions |
|---|---|---|---|
| [DEV-01](tasks/DEV-01.md) | — | Go module, application entry points, repository layout, documented build, test and development conventions. Check clean builds and test commands. | ADR-0016, 0031–32 |
| [DEV-02](tasks/DEV-02.md) | DEV-01 | PostgreSQL and SQLite connections, migrations, transactions and isolated test databases. Verify rollback and isolation. | ADR-0023–24, INV-07 |
| [DEV-03](tasks/DEV-03.md) | DEV-01 | React, strict TypeScript, Vite, CSS Modules, development proxy and GHQ embedding. Verify component tests and production asset serving. | ADR-0048–49 |
| [DEV-04](tasks/DEV-04.md) | DEV-01 | Configuration, structured logs, versions, HTTP and error conventions. Verify separation of diagnostics and player data. | ADR-0015–16, 0047 |
| [DEV-05](tasks/DEV-05.md) | DEV-03 | Campaign controls, SVG viewport, staff and correspondence panels using fictional fixtures. Check state preservation across activities. | ADR-0048, 0051–53 |
| [DEV-06](tasks/DEV-06.md) | DEV-01, DEV-04 | Simulated inference provider, bounded task execution, prompt loading and tool registration. Test permission checks and failure paths. | ADR-0034, 0037, 0042–43 |
| [DEV-07](tasks/DEV-07.md) | DEV-02 | GHQ transcript, draft, assignment and approval persistence. Verify revision conflicts, recovery and authorization records. | ADR-0006–07, 0024, 0039, 0050 |

Starting conventions are Go `cmd/` and `internal/`, a separate `frontend/`, Makefile, npm, pgx and pure-Go modernc.org/sqlite. Verify driver suitability and versions when preparing briefs. Pin selected dependencies. See the development strategy for test tooling.

Keep fixture data replaceable. Exclude authoritative world models, final scenarios, mechanical actions and observations, actual resolution and timing, final prompts and tool inventories, live inference and deployment from these packages. Leave uncertain gameplay behavior open.

## Specification dependencies

1. Complete supervised INV-08 before the human-led PRE-01 review. Cover adaptation boundaries and foundational dependencies under PRE-02–03. Produce the mechanics matrix and other [required review outputs](../design/open-decisions-register.md).
2. Use PRE-04 to classify retained, adapted, simplified and deferred rules. Define foundational state, geography, time, authority and action and observation contracts in `docs/rules/`. Revisit estimates, cut lines and tests.
3. As those contracts stabilize, specify shared knowledge, tools, commander and staff workflows and prompts in `docs/agents/`. Add focused technical contracts under `docs/architecture/` where the ADRs need detail.
4. Specify individual subsystems just ahead of implementation. Integrate across simulation, agents, player experience and infrastructure. Account for later requirements in the foundation even when detailed mechanics come later.

## Provisional vertical slices

These are integration targets. Work can overlap once dependencies are satisfied. The review may move basic traffic, contact or other prerequisites earlier. Define valid outcomes for all reachable cases in each playable scenario.

| Slice | Demonstrable outcome | Evaluation focus |
|---|---|---|
| VS-01 · Interactive GHQ | Inspect contradictory fictional reports, consult staff, inspect evidence and map assessments, edit and approve a draft into the durable queue. Stop at the submission boundary. | Start with simulated replies. Evaluate real staff once representative tools exist and the exercise is authorized. |
| VS-02 · Running campaign | Initialize a scenario, synchronize deterministic participants, pause, recover and replay. Verify a deployed Sprite campaign early, even with little world activity. | Persistence, barriers, concurrent work, failures, wake overhead and private connectivity. |
| VS-03 · Operational command | Consult staff, dispatch by courier, advance time, have a subordinate interpret the order and march, receive a delayed report and update GHQ intelligence. Include extended formations, HQ movement and observations. | First playable operational loop. Review initiative, reporting and coordination. |
| VS-04 · Uncertainty and endurance | Integrate reconnaissance, traffic, fatigue, morale, supply and reporting obligations. | Decisions under incomplete information and logistical constraints. |
| VS-05 · Combat | Integrate contact, deployment, reinforcement, sector combat, disengagement and direct tactical control. | Tactical judgment, authority changes and simultaneous campaign activity. |
| VS-06 · Complete campaign | Evaluate victory, integrate the selected historical showcase, balance and rehearse the demonstration. | Whole-campaign experience and demonstration reliability. |

## Hackathon integration priorities

1. Verify the connector, complete the rules review and integrate independent foundations. Select the PRE-06 showcase during review.
2. Establish the VS-01 staff workflow and VS-02 deployed campaign, then exercise the VS-03 command loop.
3. Prioritize consumption, resupply and shortage effects from VS-04 and mechanical combat resolution from VS-05 before optional refinements. Target basic fatigue as time allows. Preserve dependencies identified under PRE-04.
4. Rehearse and record a real command decision as soon as the submission criteria are met. Full tactical controls and VS-06 campaign completion can follow. Track missing capabilities against the [delivery checklist](hackathon-delivery.md).
