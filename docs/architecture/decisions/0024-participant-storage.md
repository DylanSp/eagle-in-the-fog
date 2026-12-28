# ADR-0024 — Participant storage and concurrent staff work

Accepted 27 December 2026 · Amended 28 December 2026 · D4a, D4c · AG-03–04, STAFF-02, ARCH-03–05, ARCH-07

## Private records

Use one private SQLite database per command, including GHQ. Share a versioned schema and migrations with GHQ extensions. Use relational records and typed JSON where useful. Separate PostgreSQL and SQLite persistence implementations keep transaction logic local to each application.

Archive [immutable sources](0022-disclosure-delivery.md) and preserve authorization history. Store free-form knowledge as named Markdown documents with logical paths, accessible through curated tools. Keep only the latest subjective assessments and notes with revision numbers, modification times and any provenance links. This supports consistent backups and conflict detection without retaining every draft of a belief. Keep analytical scripts, datasets and results in the [separate workspace](0014-staff-script-isolation.md) as files.

## Concurrency and recovery

Autonomous commanders evaluate sequentially. Concurrent [staff tasks](0004-staff-execution.md) read consistent snapshots and condition updates on the observed revision. Return current records on stale writes under [ADR-0042](0042-staff-scheduling.md). Keep transactions short and outside inference.

Serialize approvals, grants, revocations and releases within trusted GHQ code. Persist authorization changes transactionally and retain the authorized action queue, eligibility, release records and exact outgoing batches under [ADR-0021](0021-submission-ordering.md).

Persist substantive review progress separately from receipt under [ADR-0037](0037-reasoning-context.md). Apply revision checks to [ADR-0038](0038-working-knowledge.md) map records and retain the full [ADR-0039](0039-staff-conversations.md) player transcript locally. Recovery does not depend on stored model responses.

Persist cumulative inference usage under [ADR-0045](0045-inference-expenditure.md). Keep operator counters outside agent knowledge.

Preserve assignments, instructions, task status, completed artifacts, knowledge updates, conversations and outstanding requests. Reconcile existing effects before restarting interrupted work. Incomplete reasoning, partial model responses and temporary calculations without durable effects can be regenerated.
