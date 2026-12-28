# ADR-0004 — Staff execution and knowledge freshness

Accepted 26 December 2026 · Amended 28 December 2026 · B1–B2 · ARCH-03, ARCH-04, AG-03, STAFF-01, STAFF-04

## Responsibilities

One logical chief of staff works in a persistent private environment. Conversation, incoming reports, scheduled obligations and dispatch review share headquarters knowledge. Schedule tasks independently and permit concurrent model calls so a long answer need not block urgent assessment or correspondence. No separate autonomous subagents or continuous inference are required.

Use events and inexpensive hourly checks for due obligations. Resolve potential urgent escalation before GHQ batch submission ([ADR-0002](0002-hourly-decisions.md)). Routine administration includes organizing correspondence, updating intelligence and the map, identifying contradictions and judging urgency against known player intentions. Staff may warn that a reported threat affects an intended crossing. Replanning the crossing, seeking opportunities, forecasting supplies, developing scripts and independent investigations require player instruction.

## Knowledge and replies

- Preserve original sources as append-only records. Version mutable assessments, retain provenance and conflicting evidence, and reconsider or abandon conflicting writes. A later-finishing task cannot silently overwrite newer work.
- Keep notes, calculations and scripts separate from protected sources and authorization. Check current authority when committing actions.
- Start substantive assessments from a consistent snapshot without holding a database transaction across inference. Before delivery, check for developments likely to change the conclusion. Reject marginal updates even if they concern the same subject.
- Allow at most one additional reasoning pass within the original assignment. If material changes continue, qualify the answer. Do not continually reassess completed advice unless assigned to monitor it.
- Display each reply in full after generation and checks. No token streaming. Use a discreet simulated information cutoff such as *Assessment as of 0900*.

This bounds delays and avoids presenting partial advice while intelligence changes. See [ADR-0008](0008-agent-tools.md) for scripting and [ADR-0009](0009-staff-failure.md) for recovery policy. [ADR-0039](0039-staff-conversations.md) supplies shared conversation context to independent tasks. Use a separate [ADR-0040](0040-response-chains.md) response chain per reasoning cycle. [ADR-0042](0042-staff-scheduling.md) defines scheduling. [ADR-0043](0043-reasoning-budgets.md) sets provisional reasoning and recovery budgets.
