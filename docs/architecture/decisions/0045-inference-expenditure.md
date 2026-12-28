# ADR-0045 — Campaign inference expenditure and retention

Accepted 28 December 2026 · E5d · ARCH-06–08, ARCH-10, MVP-04

## Accounting

Each participant harness persists cumulative request and token counts by model in its private SQLite database. Report input, cached input and output through [participant status](0044-participant-monitoring.md). The launcher aggregates counter changes once across repeated polls and restarts. Use a version-controlled pricing table, charging cached input separately from uncached input. Provider billing remains authoritative.

Maintain one persistent launcher-local SQLite ledger across campaigns, outside [campaign backups](0025-campaign-backups.md). Track campaign identifiers, participant counter baselines, model totals, estimated costs, thresholds and spending authorizations. Keep expenditure out of the adjudicator and gameplay interfaces.

Restoring a backup preserves lifetime expenditure. Establish fresh baselines from restored participant counters so earlier usage is neither deducted nor counted twice. Catastrophic loss between polls can leave the estimate incomplete. After [confirmed deletion](0028-campaign-lifecycle.md), retain only aggregate expenditure records for cost review. Remove gameplay data, detailed participant state and credentials. The ledger cannot restore play.

## Operator safeguards

Default to a $20 warning and $30 suspension per campaign, configurable by the operator. These cover inference only. At suspension stop further inference and campaign advancement pending explicit operator authorization to continue. A gameplay pause alone permits staff work and is insufficient. Polling and in-flight requests allow overshoot. These thresholds cannot guarantee a hard billing ceiling.

Allow concurrent independent provider requests. Log rate limiting and use [bounded retries](0043-reasoning-budgets.md). Defer centralized quota management until recurring contention warrants it. Specify the launcher-to-harness suspension mechanism and test it with work in flight.
