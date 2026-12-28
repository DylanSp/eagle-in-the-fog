# ADR-0041 — Unified hourly batches and GHQ intervention

Accepted 27 December 2026 · Amended 28 December 2026 · E4a · ARCH-02–05, ARCH-07, ARCH-09–10, STAFF-02–03, UX-02

## Submission

Every participant submits one final mechanical batch per hour. GHQ may submit an empty batch when no action is required. Remove the separate GHQ readiness signal. The adjudicator validates each batch atomically and commits only when all required inputs are complete and play is unpaused under [ADR-0020](0020-hourly-synchronization.md).

GHQ keeps its authorized queue durably in private SQLite. Include eligible actions in the batch without changing their contents. Preserve [approval and withdrawal rules](0002-hourly-decisions.md), including immediate irrevocability of issued HQ moves, correspondence approved outside an open player window and independent dispatches at durable release.

## Two cutoffs

1. Ordinary player input for 1100 closes at the durable [ADR-0050](0050-player-recovery.md) cutoff before the 1100 window opens. While GHQ assesses the hour, new ordinary actions target 1200 even if processing is slow.
2. Before submission, a decision pause can grant 1100 intervention. Hold the batch until mandatory decisions are resolved and the player resumes. Final GHQ submission closes intervention and revision for 1100 even while other participants are still deciding. A later urgent alert can pause play but cannot reopen that batch.

Complete [critical staff work](0042-staff-scheduling.md) before submitting. Manual pause preserves open opportunities without reopening closed ones. Continue to allow conversation, inspection, preparation and approval of later actions. Show aggregate processing and the next eligible hour without disclosing others' progress. [ADR-0051](0051-command-workspace.md) covers dispatch review and [ADR-0053](0053-campaign-controls.md) covers eligibility and intervention controls.

## Rejection and recovery

Persist the exact batch before transmission. Freeze it during uncertain acceptance and [reconcile by request ID](0021-submission-ordering.md). A transport failure permits an unchanged retry. Suspend processing and report application defects.

A definitive mechanical rejection accepts no part of the batch. Preserve unrelated authorized actions. Permit bounded correction of the rejected submission without reopening general input. Obtain necessary player decisions and fresh approval for changed player instructions. Never silently repair approved actions. Apply [ADR-0009](0009-staff-failure.md) to definitively failed autonomous dispatches. Changed batches require fresh request IDs.

One submission protocol simplifies coordination. Distinct cutoffs protect reaction opportunities from inference latency. GHQ serializes player input against both cutoffs under ADR-0050.
