# ADR-0017 — Authoritative state and hourly resolution

Accepted 27 December 2026 · Amended 27 December 2026 · D2a–D2b · ARCH-01–02, ARCH-07, TIME-01–02, PRE-01

## State ownership

One campaign loop in the [adjudicator](0016-application-structure.md) sequences authoritative operations. Its private database holds the committed state. Use relational records for identities, relationships and constraints, with typed JSON for cohesive structured values. Keep pending decisions separate from the mechanical world. Persist accepted batches even while paused. GHQ owns its queue and pre-submission edits under [ADR-0041](0041-ghq-batches.md).

Load fresh dynamic state into typed Go structures for each hourly resolution. Static geography and scenario data may remain in memory. Recovery reconstructs the campaign from committed records. Retain history for audit and [replay](0019-mechanical-replay.md) without requiring full event sourcing.

## Execution

Coordinate rule subsystems explicitly and sequentially. Supply the world, committed inputs, rules and randomness to mechanical code. Keep storage, networking, inference and wall-clock pacing outside it. Support provisional activity, simultaneous interactions and interruption of movement. Never let map iteration, database ordering or submission arrival decide mechanical priority.

Commit the window before resolving the hour under [ADR-0002](0002-hourly-decisions.md). Resolve the hour atomically without waiting for participants or exposing partial results. Construct permitted disclosures separately from internal outcomes under [ADR-0012](0012-participant-knowledge.md).

Present all newly arising decisions at the next hourly boundary. Contact during 0900–1000 can halt movement. Collect initial deployments at 1000 and begin the first combat round at 1000 if both sides engage.

## Rationale and follow-up

Reloading avoids cache drift. Accepting up to an hour of delay avoids intermediate decision stages and lets recovery repeat unfinished resolution from committed inputs. PRE-01 still gates state models, phase order and within-hour interaction rules. D3 covers synchronization and races. [ADR-0023](0023-campaign-transactions.md) defines database ownership, transactions and recovery.
