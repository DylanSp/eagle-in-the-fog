# ADR-0020 — Participant invocation and hourly synchronization

Accepted 27 December 2026 · Amended 28 December 2026 · D3a–D3b · ARCH-02–03, ARCH-05–06, ARCH-10, AG-01

## Window opening

Obtain durable GHQ confirmation of the [ordinary input cutoff](0050-player-recovery.md) before opening each window. Keep this operation separate from notification-only wake calls. A wake acknowledgment cannot satisfy the cutoff.

## Invocation

Use JSON over private HTTP between Sprites under [ADR-0027](0027-service-access.md). At each hourly boundary prepare private disclosures and concurrently notify each participant, including GHQ, through a private wake service. Send no gameplay data. Acknowledgment confirms only notification receipt. Participants authenticate to the adjudicator to retrieve work and submit decisions. They can also [reconnect](0022-disclosure-delivery.md) without a notification.

This lets idle commanders sleep while preserving one gameplay API. Keep participants awake while working. [ADR-0028](0028-campaign-lifecycle.md) governs wakefulness and lifecycle.

## Commitment

Every autonomous commander evaluates the hour, even without inference. Validate one complete mechanical batch together against the applicable boundary. Allow bounded corrections before acceptance. An accepted batch is final. Explicit continuation suffices only when all mandatory decisions are satisfied. Apply [ADR-0003](0003-agent-failure-policy.md) on failure. Conference rules remain open (TRA-04–06).

GHQ submits one final batch under [ADR-0041](0041-ghq-batches.md), including an empty batch when appropriate. Complete critical work under [ADR-0042](0042-staff-scheduling.md) before submission. Apply [staff recovery](0009-staff-failure.md) if necessary. Ordinary conversation, routine maintenance and supplementary analysis need not block advancement. Preserve the independent [player intervention window](0002-hourly-decisions.md) and hide others' progress.

Commit only when all required responses are complete and play is unpaused. Resolve the hour atomically, then wait as needed for the playback ceiling before opening the next window. A pause during collection permits current evaluations and submissions to finish except that GHQ holds its pending batch during a decision pause until resumption. A pause during resolution takes effect before the next window. Autonomous commanders otherwise idle between windows. Staff assignments may continue during pauses while simulated deadlines remain frozen.
