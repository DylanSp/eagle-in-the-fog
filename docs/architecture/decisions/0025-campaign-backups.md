# ADR-0025 — Coordinated backups and launcher availability

Accepted 27 December 2026 · Amended 28 December 2026 · D4d · ARCH-06–07, ARCH-10–11

## Launcher

Keep the local launcher running during play. The adjudicator retains exclusive control of simulated time. Tolerate brief connectivity interruptions. On launcher heartbeat expiry finish any atomic resolution underway, suspend advancement and preserve pending decisions and durable state. Require reconnection and explicit resumption. Set the timeout during implementation.

## Backups and restoration

The launcher coordinates backups at initialization, every 24 simulated hours by default (configurable), on orderly shutdown and on operator request. Schedule periodic backups after resolution before the next window. Halt advancement and freeze participant writes while capturing a consistent PostgreSQL and participant SQLite backup set.

Store sets in a configurable operator-local directory. Include a manifest with campaign identity, simulated hour, application versions and component backup identifiers. Publish only complete, verified sets. Retain them until explicitly deleted by the operator. Confirmed campaign deletion under [ADR-0028](0028-campaign-lifecycle.md) also removes every managed local backup of that campaign.

Exclude the launcher expenditure ledger from coordinated sets. Reconcile restored participant counters under [ADR-0045](0045-inference-expenditure.md) without rolling back lifetime costs.

Use [ordinary recovery](0023-campaign-transactions.md) for process failures. Suspend for operator review on unrecoverable database loss. Restore coordinated sets to avoid mixing future intelligence or stale permissions with another campaign state. Automated reconstruction of individual archives is outside the MVP.

Recover the analytical workspace independently. Use Sprite checkpoints for environment maintenance, upgrades and analytical recovery. Neither individual checkpoints nor [hourly mechanical snapshots](0019-mechanical-replay.md) restore a consistent campaign across stores. Branching remains deferred (ARCH-11).
