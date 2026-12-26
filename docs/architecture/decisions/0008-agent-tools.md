# ADR-0008 — Built-in tools, staff scripting and playtest feedback

Accepted 26 December 2026 · Amended 26 December 2026 · B6 · AG-05, STAFF-01, ARCH-05, MVP-02, MVP-04

## Decision

Provide built-in tools for routine work so economical models can perform it reliably. Expose a manageable selection for each role and task. Cover geography, travel estimates, intelligence and correspondence retrieval, command administration, operational calculations and authorized mechanical actions. Distinguish known facts from estimates based on permitted reports. A travel estimate must never reveal an unobserved formation or actual courier progress.

Autonomous commanders may maintain private records, notes and plans. They use the supplied tools exclusively and cannot write or execute scripts. This bounds development scope and compute across the commander fleet.

Only the chief of staff may create and run supplementary analytical scripts for player-assigned work ([ADR-0004](0004-staff-execution.md)). Retain reusable scripts and results privately within the campaign. Use a minimal curated environment with bounded execution and permitted input data. No agent may install dependencies or use an unrestricted shell. Scripts cannot exercise executive authority, access credentials or alter protected records. Full hypothetical campaign simulation remains excluded.

## Playtesting

Give commanders and staff tools to report missing capabilities and defects in supplied tools. Feedback must not block decisions, affect simulation time or expose developer diagnostics to participants.

Review generated scripts and reports alongside repeated tool calls, failures, invalid actions and costly reasoning sequences. Use recurring problems to improve the built-in tools or their instructions. Keep review data separate from participant knowledge. Never distribute private scripts between commanders.

## Still open

PRE-01 informs the mechanical tool inventory. Define the tool interfaces, feedback format and instrumentation during specification. [ADR-0014](0014-staff-script-isolation.md) sets the workspace boundary and runtime preference. Runtime selection, exact resource limits and enforcement of isolation, including network restrictions, remain open under ARCH-05 and ARCH-10.
