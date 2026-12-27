# ADR-0013 — Mechanical validation and analytical isolation

Accepted 26 December 2026 · Amended 26 December 2026 · C4 · ARCH-02, ARCH-04–05, ARCH-10, AG-05, STAFF-01, GEO-04

## Validation and resolution

The adjudicator enforces authority and legality. Expose only constraints the participant is entitled to know. Apply this to available actions, feasibility checks, errors, suggested corrections and retries under [ADR-0003](0003-agent-failure-policy.md).

Accept an otherwise legal march along a road occupied by an unseen formation. Resolve contact or obstruction through gameplay. Repeated validation must never serve as reconnaissance.

## Local analysis

Run built-in analytical tools inside the commander's Sprite. The sole exception for analytical execution is supplementary staff scripting in a dedicated analytical Sprite under [ADR-0014](0014-staff-script-isolation.md). The harness supplies every input explicitly from permitted state, local records, public geography, known rules and stated assumptions. Analytical tools cannot fetch additional data independently or make requests outside the Sprite, including to the adjudicator, other commanders or connectors.

The adjudicator and harnesses may share deterministic calculation libraries with no implicit state dependencies. For example, estimate courier travel using the sender's believed destination. Actual recipient movement and courier progress remain private unless disclosed through gameplay.

## Simultaneous decisions

Under [ADR-0002](0002-hourly-decisions.md), keep pending decisions and individual submission status private from other participants. Validation must be independent of others' uncommitted actions. Acceptance confirms receipt and validity without forecasting the outcome. Accept independently legal marches through the same junction and resolve conflicts mechanically after commitment. Submission order must confer no intelligence advantage.

Authorized conferences remain subject to their own gameplay rules (TRA-04–06). Detailed validation constraints and conflict resolution await PRE-01. [ADR-0021](0021-submission-ordering.md) governs submission races. Script isolation mechanisms and specific calculation libraries remain open.
