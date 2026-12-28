# ADR-0042 — Event-driven staff scheduling

Accepted 27 December 2026 · Amended 28 December 2026 · E4a–c · ARCH-02–04, ARCH-10, STAFF-01–04, UX-05

## Hourly responsibilities

Combine incoming correspondence and observations in an initial assessment of urgency, immediate responsibilities and obligations satisfied or affected. Resolve critical work before [GHQ submission](0041-ghq-batches.md). Apply [staff recovery](0009-staff-failure.md) when necessary. Defer detailed reconciliation and map maintenance while retaining the assessment for follow-up.

| Class | Examples | Effect on submission |
|---|---|---|
| Critical | Urgency review, time-critical duties | Hold the batch until resolved |
| Interactive | Conversation, drafting, dispatch feasibility review | No ordinary wait |
| Routine | Intelligence, map and correspondence administration | May continue afterward |
| Background | Assigned analysis, scripting, scheduled monitoring | May continue afterward |

Interpret timing when establishing an assignment. Clarify material ambiguity with the player. Sending authorized requests at 0800 requires inclusion in that batch. Beginning a supply study at 0800 merely makes the work eligible. An explicit delivery deadline is ordinarily time-critical. Preserve [delegation limits](0007-ghq-delegation.md) and treat required urgency checks as critical even when triggered by monitoring.

## Execution

Start independent Go goroutines on demand with [separate response chains](0040-response-chains.md). Classes describe responsibilities and blocking behavior. Avoid fixed slots, a priority scheduler and preemption. Apply these specific limits.

- Allow one outstanding request in the active conversation. Prevent another message there until completion or failure. Other interactions remain available. After explicit termination allow a new conversation immediately, even while cancellation finishes. Old work cannot deliver replies or initiate executive actions. Preserve independent duties.
- Finish the current routine maintenance cycle, then combine all pending updates into one subsequent cycle. Hourly assessments proceed independently.
- Run assigned background investigations sequentially. Preserve separate [script serialization](0030-analytical-recovery.md). Staff work may continue during pauses with simulated deadlines frozen.

Reject stale writes under [ADR-0024](0024-participant-storage.md). Return the current record to a still-active cycle for reconsideration or abandonment within its existing budget. A conflict alone never starts another cycle.

These limits prevent overlapping replies and administrative backlogs while keeping urgent processing independent of long investigations. [ADR-0043](0043-reasoning-budgets.md) covers budgets and recovery. Revisit overall concurrency limits if measurements show contention.
