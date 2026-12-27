# ADR-0018 — Scenarios and campaign initialization

Accepted 27 December 2026 · D2c · ARCH-01, ARCH-07, GEO-02, REC-10, VIC-02, MVP-02

## Decision

Keep each scenario in a self-contained, version-controlled directory. Use JSON for structured data and Markdown for briefings. Include geography, forces, deployments, intelligence, objectives, duration and victory thresholds locally. Exclude external scenario references and inheritance. Support hand-authored scenarios and programmatic test fixtures.

Use one common ruleset implemented in Go. Centralize mechanical parameters such as movement speeds and fatigue thresholds as Go constants where appropriate. Scenarios cannot override them.

Strictly validate all inputs before initialization, including rejection of unknown JSON fields. Establish campaign identity and seed. Preserve immutable resolved inputs, applicable versions and the initial world. Generate per-command initial disclosures under [ADR-0012](0012-participant-knowledge.md). Coordinate participant readiness before opening the first window. The [launcher](0016-application-structure.md) handles provisioning.

## Rationale and follow-up

Local inputs simplify distribution and preserve existing campaigns when source files change. Common mechanics keep scenario differences explicit. PRE-01 informs detailed schemas and rule values. Victory threshold values and draw criteria remain open. See [ADR-0019](0019-mechanical-replay.md) for replay.
