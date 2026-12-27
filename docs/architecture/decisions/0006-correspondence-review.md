# ADR-0006 — Correspondence review and reporting obligations

Accepted 26 December 2026 · B1, B4 · ARCH-04, UX-02, STAFF-01, STAFF-04, AG-03

## Approval and review

Completed drafts belong to GHQ independently of conversations. For non-delegated correspondence, require explicit UI approval of the exact recipient, contents and dispatch parameters. Edits require renewed approval. Conversational assent cannot authorize dispatch.

Check explicit timing constraints, including reply deadlines, departures and rendezvous, against intended dispatch time and GHQ's estimates of routes and movement. Never consult hidden positions or courier progress. Check directly authored correspondence too. Flag uncertainty and require an easy explicit override for apparent infeasibility.

Review staff drafts during preparation. Immediate approval of an unchanged, current draft requires no additional inference. At approval, consider edits, elapsed time and material new information. Warn sparingly, allow override and avoid repeating an overridden warning without material change. Once approved, send unchanged without further staff review, subject to the player's withdrawal rights in [ADR-0002](0002-hourly-decisions.md).

## Missing replies

Track explicitly requested information. Distinguish the requested deadline from plausible arrival and when absence warrants notification. Allow reasonable delay for uncertain travel and moving recipients. A requested eight-hour turnaround may reasonably take ten hours.

- For a deadline, allow delivery tolerance before flagging absence.
- For an immediate request, estimate a reasonable response interval.
- Without an established reporting time, retain the request without inventing an overdue alert.

Ordinarily flag overdue replies without pausing. Escalate when context warrants. Absence alone cannot reveal the cause.

## Rationale and follow-up

Preserve player control while catching timing mistakes. Playtest excessive interventions and reconsider contextual warnings if intrusive (MVP-04). Estimation formulas remain open. See [ADR-0021](0021-submission-ordering.md) for races.
