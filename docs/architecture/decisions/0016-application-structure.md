# ADR-0016 — Application structure and backend stack

Accepted 26 December 2026 · Amended 28 December 2026 · D1 · ARCH-01–03, ARCH-05–06, AG-05, MVP-02

## Applications

Keep one repository and one Go module with pinned dependencies. Build four application executables plus the [standalone calculation utility](0029-analytical-tools.md) for the analytical workspace. Organize the applications following the [participant boundaries](0010-trust-model.md) and [infrastructure access rules](0015-security-verification.md).

| Executable | Responsibility |
|---|---|
| Local launcher | Provision and manage campaign infrastructure with operator credentials. |
| Adjudicator | Own authoritative world state, sequence authoritative operations and coordinate hourly decisions and mechanical resolution in one modular application. |
| Commander | Run the autonomous decision cycle in each command's Sprite. Army and corps commanders use the same executable with role-specific instructions and tools. |
| GHQ | Manage player interaction, staff scheduling, approvals and delegation for the shared GHQ participant. Manage the untrusted [analytical workspace](0014-staff-script-isolation.md) remotely. |

Each participant schedules its own agent work. Build purpose-specific commander and staff workflows. Reuse infrastructure such as gameplay clients and provider adapters where requirements coincide. Keep prompts and scenario resources separate from application code and under version control.

## Shared code and deployment

Keep authoritative simulation types private to the adjudicator. Construct separate participant-facing records explicitly. Share gameplay contracts and deterministic calculations under [ADR-0013](0013-mechanical-validation.md). Callers supply every calculation input, including any time or random values. Calculation libraries cannot consult storage, networks or implicit campaign state.

Prefer the Go standard library and add focused dependencies where useful. Script builds and tests, version applications and the gameplay protocol, and detect incompatible deployments. Deploy compiled Linux binaries directly to Sprites with only the resources each role needs.

Distribute the launcher through Docker Compose under [ADR-0026](0026-campaign-provisioning.md). Keep native development builds usable with configurable paths, credentials and listening addresses.

## Rationale and follow-up

Separate binaries keep administrative and simulation code out of participant deployments. One toolchain reduces build work and lets estimates and adjudication use the same calculations. Explicit disclosure records keep new world fields private by default.

D2–D4 cover state, randomness, protocols and persistence. PRE-01 still gates foundational mechanical models. [ADR-0026](0026-campaign-provisioning.md) and [ADR-0028](0028-campaign-lifecycle.md) cover provisioning and wakefulness. [ADR-0031](0031-local-development.md) selects Docker Compose for development. [ADR-0030](0030-analytical-recovery.md) covers analytical execution and recovery. [ADR-0036](0036-openai-connector.md) covers inference integration. [ADR-0048](0048-player-frontend.md) adds the frontend build to GHQ packaging.
