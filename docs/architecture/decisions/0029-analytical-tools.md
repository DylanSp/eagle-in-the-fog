# ADR-0029 — Analytical tools and dataset exports

Accepted 27 December 2026 · D6b · AG-05, STAFF-01, ARCH-03, ARCH-05–06

## Workspace

Under [ADR-0008](0008-agent-tools.md) and [ADR-0014](0014-staff-script-isolation.md), the trusted GHQ harness exposes file listing, reading, writing, deletion, Python execution and dataset export only for eligible staff assignments. Start with directories for scripts, datasets, results and scratch work. Staff may organize and reuse files across assignments within the campaign. Treat the entire workspace and all results as untrusted.

## Data exchange

Preload permitted static geography, road networks and public rule parameters. Export dynamic data on explicit request from a predefined catalogue. Allow substantial exports, including GHQ's entire permitted intelligence picture. Preserve uncertainty and distinguish reported positions from estimates.

GHQ checks invocation permissions, takes a consistent snapshot of permitted local records and serializes the requested datasets as JSON. Transfer them directly to the analytical Sprite and return file paths, a summary and information cutoff to staff. This avoids passing large datasets through the model. Never expose arbitrary SQL or direct database access.

Exports remain fixed until explicitly refreshed. GHQ retains trusted provenance and original cutoffs independently. That metadata describes the export and cannot certify files subsequently modified in the workspace.

## Calculations and follow-up

Ship a small Go command-line utility with JSON input and output and a thin Python wrapper. Reuse [explicit-input calculations](0013-mechanical-validation.md) to avoid duplicating formulas. Expose only implemented, useful calculations incrementally. No full campaign simulation or general analytical SDK.

Verify the scoped file-transfer mechanism during implementation. PRE-01 informs the calculation inventory. See [ADR-0030](0030-analytical-recovery.md) for limits and recovery.
