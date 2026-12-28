# ADR-0009 — Chief-of-staff failure and recovery

Accepted 26 December 2026 · Amended 28 December 2026 · ARCH-03, ARCH-04, ARCH-07, ARCH-10, STAFF-02, STAFF-03

## Decision

Apply the bounded recovery and debug suspension policy in [ADR-0003](0003-agent-failure-policy.md). In production, **suspend campaign advancement until recovery if the chief of staff is broadly or persistently unavailable**. A separate manual command mode would add complexity and remove the player's principal assistant. Retain the systemic failure safeguard.

For isolated production failures, use the following policies.

| Failed task | Response |
|---|---|
| Interactive request | Inform the waiting player and allow retry. Preserve the conversation. |
| Background analysis or monitoring | Log only. Do not pause or notify the player. Count recurring failures when evaluating staff availability. |
| Urgency assessment incomplete at the decision deadline | Pause before GHQ batch submission and present the affected GHQ information for player review. Preserve current-hour intervention rights under [ADR-0002](0002-hourly-decisions.md). |
| Dispatch feasibility review | Warn the player and allow explicit dispatch without staff review. Ordinary approval, authorization and mechanical validation still apply. |
| Autonomous dispatch | Pause and explain the technical failure. Present the unsent message for explicit player approval under [ADR-0006](0006-correspondence-review.md). |

A failed urgency assessment requires manual review even when triggered by scheduled monitoring. This preserves the player's opportunity to respond without routinely interrupting play for background failures.

## Dispatch recovery

If drafting failed before a message existed, show the missed responsibility and allow direct composition. If the dispatch definitively failed under [ADR-0041](0041-ghq-batches.md), offer the completed draft for approval, editing or discard. If acceptance is uncertain, reconcile with the adjudicator before offering resubmission. An agent timeout alone cannot establish that a courier was never dispatched.

After a broad outage, restore staff knowledge and responsibilities, reconcile interrupted work and complete pending mandatory processing before resumption. Respect current authority ([ADR-0007](0007-ghq-delegation.md)) and existing irrevocable dispatches. Never retroactively dispatch missed orders or duplicate accepted actions.

## Recovery limits

Apply [ADR-0043](0043-reasoning-budgets.md) routine limits to urgency assessment and [ADR-0044](0044-participant-monitoring.md) to persistent failures. Reconcile uncertain submissions under [ADR-0021](0021-submission-ordering.md). Technical notices must reveal only the player's own staff and permitted GHQ information.
