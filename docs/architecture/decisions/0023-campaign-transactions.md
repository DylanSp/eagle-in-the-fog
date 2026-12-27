# ADR-0023 — Campaign transactions and restart recovery

Accepted 27 December 2026 · Amended 27 December 2026 · D4a–D4b · ARCH-01–02, ARCH-04, ARCH-06–07, ARCH-10

## Storage and ownership

Use Fly Managed PostgreSQL for the [adjudicator](0017-campaign-resolution.md) so authoritative storage survives replacement of its Sprite. Provisionally target the Developer plan and measure capacity during integration. Use local PostgreSQL in development. Version schemas and migrations. Keep [participant storage](0024-participant-storage.md) separate.

Enforce exclusive campaign ownership with a PostgreSQL session advisory lock on a dedicated connection. Refuse competing ownership, stop authoritative processing on loss and guard writes against stale campaign versions.

## Transactions

Persist phase separately from pause and technical suspension. Use short transactions without waiting for participants, inference or network replies.

| Operation | Atomic changes |
|---|---|
| Initialization | Scenario, seed, initial world, disclosures and campaign status |
| Participant request | Scoped request identity, result, accepted changes and response under [ADR-0021](0021-submission-ordering.md) |
| Window commitment | Final inputs including fallbacks and transition to COMMITTED |
| Hourly resolution | World, RNG state, outcomes, disclosures, snapshot, checksum, clock and phase |

Accept or reject each complete batch atomically. Keep the unsent GHQ queue in participant storage under [ADR-0041](0041-ghq-batches.md). Persist administrative changes and delivery acknowledgments independently. Resolve in memory outside the transaction. Withhold new disclosures until the applicable boundary opens. After an uncertain commit, check durable request or campaign transition identity before retrying.

## Unexpected restart

Preserve the phase and suspend for player or operator review before any further decision processing, executive action or advancement. Permit diagnostics and authorized inspection. Require explicit resumption even before resolving committed inputs. Ordinary memory-preserving suspension alone need not trigger recovery.

| Recovered phase | Behaviour on resumption |
|---|---|
| INITIALIZING | Resume or safely restart setup |
| COLLECTING | Notify all participants through [ordinary invocation](0020-hourly-synchronization.md). Reconcile local requests with accepted submissions. Retry missing retained batches unchanged with original IDs. Resume incomplete evaluations only where needed. |
| COMMITTED | Resolve once from committed inputs without reopening decisions |
| WAITING | Prepare the next window subject to pacing |
| COMPLETED | Remain available for permitted inspection only |

Separate commitment and resolution preserve decisions through failed calculations without a durable intermediate calculation phase. See [ADR-0025](0025-campaign-backups.md) for storage loss.
