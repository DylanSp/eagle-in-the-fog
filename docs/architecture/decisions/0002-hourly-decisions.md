# ADR-0002 — Hourly decisions and player intervention

Accepted 25 December 2026 · ARCH-02, ARCH-04

## Decision

At the start of each simulated hour, publish each participant's permitted observations and correspondence. Collect decisions at that same simulated time. Ordinary submissions remain private and cannot affect other participants' decisions during collection. Commit the decisions before resolving the hour's activities. Required decisions must be complete before advancement.

The player's opportunity to act can close before the adjudicator finishes collecting other decisions.

- **Ordinary play.** Submit previously queued actions automatically. Queue new approvals and direct actions for the next available window. Routine correspondence arrives normally. There is no hourly reaction interval or configurable pause on receipt.
- **Decision pause.** An urgent staff alert or mandatory human decision pauses play before commitment. The player may act immediately and revise or withdraw any uncommitted player action for that hour. Required decisions must be answered before resuming.
- **Manual pause.** Stop advancement for deliberation. A manual pause preserves an open opportunity but cannot reopen a closed one. An urgent staff alert during a manual pause can still grant current-hour intervention before commitment.

Show the player the intended dispatch hour. A queued order has not yet been sent.

## Rationale and example

A timed reaction interval would reward reflexes. Keeping player input open until the slowest agent responds would let inference latency change dispatch timing.

At 10:00, if player input has closed while another commander is reasoning, manually pausing and approving a dispatch queues it for 11:00. If staff instead flags a newly delivered report as urgent before 10:00 commitment, the player can reply at 10:00 and cancel a conflicting order queued for 10:00. Committed actions remain final.

## Dependencies

Resolve the staff's opportunity to escalate before committing the hour (ARCH-03, STAFF-03). This does not select an inference concurrency model. Submission races and stale approvals (ARCH-04), failures (ARCH-10), authorized conferences (TRA-04–06) and detailed mechanical phase ordering (PRE-01, TIME-01) remain open.
