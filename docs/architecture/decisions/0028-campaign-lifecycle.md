# ADR-0028 — Campaign lifecycle and deletion

Accepted 27 December 2026 · Amended 28 December 2026 · D5d–D5e · ARCH-06–07, ARCH-10

## Sessions

Support multiple saved campaigns and one active campaign at a time. The launcher verifies versions, credentials, infrastructure, database ownership and participant readiness, establishes [forwarding](0027-service-access.md) and heartbeat, and presents the campaign paused. Resume from live stores, reconcile any open window and require explicit player resumption. Restore backups only by explicit recovery action.

Keep GHQ and the adjudicator awake during active play. Autonomous commanders wake on notification or [launcher polling](0044-participant-monitoring.md) and the analytical workspace wakes on demand. Allow both to sleep when idle. Use bounded renewable holds where necessary to keep work running. Apply [ADR-0025](0025-campaign-backups.md) on heartbeat expiry and [ADR-0023](0023-campaign-transactions.md) on unexpected restart.

## Stop, repair and delete

- **Stop.** Suspend at a coherent boundary, finish or safely suspend outstanding work and take a coordinated backup. Release ownership and holds, stop campaign Sprites, close tunnels and update the registry. Preserve infrastructure and data for resumption.
- **Inspect and repair.** Show metadata and infrastructure health. Retain original deployment artifacts alongside the registry for compatible repairs. Exclude automatic upgrades and cross-version migration from the MVP. Identify orphaned resources by registry, names and labels. Require explicit confirmation before cleanup.
- **Delete.** Require explicit confirmation warning of permanent loss, including all managed local backups. Remove campaign Sprites, grants, network policies, database, credentials, registry entries, local configuration, retained artifacts and backups. Preserve the shared PostgreSQL cluster and other campaigns. Disclose that aggregate expenditure records survive deletion under [ADR-0045](0045-inference-expenditure.md).

Stopping supports later resumption. Deletion leaves no managed campaign archive to restore.
