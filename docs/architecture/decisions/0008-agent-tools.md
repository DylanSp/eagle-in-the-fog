# ADR-0008 — Built-in tools, staff scripting and playtest feedback

Accepted 26 December 2026 · Amended 28 December 2026 · B6 · AG-05, STAFF-01, ARCH-05, MVP-02, MVP-04

## Decision

Provide built-in tools for routine work so economical models can perform it reliably. Expose a manageable selection for each role and task. Cover geography, travel estimates, intelligence and correspondence retrieval, command administration, operational calculations and authorized mechanical actions. Distinguish known facts from estimates based on permitted reports. A travel estimate must never reveal an unobserved formation or actual courier progress.

Autonomous commanders may maintain private records, notes and plans. They use the supplied tools exclusively and cannot write or execute scripts. This bounds development scope and compute across the commander fleet.

Only the chief of staff may create and run supplementary analytical scripts for player-assigned work ([ADR-0004](0004-staff-execution.md)). Expose curated script and file tools. No agent receives a general shell or dependency installation tool.

**Analytical Sprite exception (D6a).** Assume arbitrary code execution exclusively inside the campaign's dedicated analytical Sprite. Generated scripts may invoke local utilities, install locally available packages or modify the entire workspace. Accept loss of scripts and results. No other Sprite or launcher may run agent-generated code or grant agents general-purpose system access.

Enforce isolation and execution bounds outside the untrusted workspace. Supply only permitted inputs. Deny outbound connectivity, connectors, credentials, protected records and mechanical authority. Full hypothetical campaign simulation remains excluded.

## Playtesting

Give commanders and staff the shared `submit_feedback` tool under [ADR-0047](0047-agent-diagnostics.md) to report missing capabilities and tool defects. Feedback must not block decisions, affect simulation time or expose developer diagnostics to participants.

Review generated scripts and reports alongside repeated tool calls, failures, invalid actions and costly reasoning sequences. Use recurring problems to improve the built-in tools or their instructions. Keep review data separate from participant knowledge. Never distribute private scripts between commanders.

## Still open

PRE-01 informs the mechanical tool inventory. Specify detailed tool interfaces and feedback categories. [ADR-0014](0014-staff-script-isolation.md) sets the workspace boundary and runtime preference. [ADR-0029](0029-analytical-tools.md) and [ADR-0030](0030-analytical-recovery.md) define tools and provisional limits. Runtime packaging and deployed verification remain open.
