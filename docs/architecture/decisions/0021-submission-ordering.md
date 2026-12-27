# ADR-0021 — Submission ordering, rollover and retries

Accepted 27 December 2026 · Amended 27 December 2026 · D3c · ARCH-02, ARCH-04, ARCH-07, ARCH-10, STAFF-02

## Ordering and validity

The [campaign owner](0017-campaign-resolution.md) orders competing operations, including batch acceptance, pause and commitment. GHQ orders local edits and withdrawals against submission under [ADR-0041](0041-ghq-batches.md). Ignore client timestamps for precedence. Preserve simultaneous mechanical resolution.

Classify each action explicitly. Carry ordinary correspondence and standing HQ movement instructions unchanged to the next eligible window if delayed. Check current authority and legality when applying them. Reject instructions that no longer apply. Preserve [original withdrawal rights](0002-hourly-decisions.md) even if dispatch slips. A stale batch, tactical decision, encounter-specific agreement, revision or withdrawal cannot roll forward. Tactical deployments remain revisable until final GHQ submission. Specify further action classifications with the rules review.

## Reliable requests

Before transmission persist each state-changing request with a unique ID scoped to campaign and authenticated participant. Record the request and result transactionally with its effects. For identical retries return the original result, even after window closure. Reject reuse with changed contents. Reconcile uncertain outcomes by querying status or retrying the same ID. A timeout cannot establish rejection.

GHQ orders delegation changes and [autonomous release](0007-ghq-delegation.md) locally. Persist each exact authorized release in the queue. Reconcile interrupted batches under the same request ID even after subsequent revocation. On definitive failure follow [ADR-0009](0009-staff-failure.md).

This preserves orders across lost responses without granting extra submissions or requiring the adjudicator to interpret staff authority. See [ADR-0023](0023-campaign-transactions.md) for transaction and recovery details.
