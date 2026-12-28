# ADR-0002 — Hourly decisions and player intervention

Accepted 25 December 2026 · Amended 28 December 2026 · ARCH-02, ARCH-04

## Decision

At the start of each simulated hour, publish each participant's permitted observations and correspondence. Collect decisions at that same simulated time. Ordinary submissions remain private and cannot affect other participants' decisions during collection. Commit the decisions before resolving the hour's activities. Required decisions must be complete before advancement.

The player's opportunity to act can close before the adjudicator finishes collecting other decisions.

- **Ordinary play.** Close ordinary input immediately before window opening under [ADR-0050](0050-player-recovery.md). GHQ includes eligible queued actions in its final batch under [ADR-0041](0041-ghq-batches.md). Queue new ordinary actions for the following hour. Routine correspondence arrives normally. There is no hourly reaction interval or configurable pause on receipt.
- **Decision pause.** Before GHQ submission, an urgent staff alert or mandatory human decision pauses play. The player may act immediately and revise or withdraw eligible uncommitted actions for that hour under [ADR-0021](0021-submission-ordering.md). Required decisions must be answered before resuming.
- **Manual pause.** Stop advancement for deliberation. Player disconnection beyond the grace period under [ADR-0050](0050-player-recovery.md) triggers the same pause semantics. A manual pause preserves an open opportunity but cannot reopen a closed one. An urgent staff alert during a manual pause can still grant current-hour intervention before GHQ submission. Later alerts may pause play without reopening input.

## Correspondence approval (amended 26 December 2026)

The player's decision window at the moment of approval determines whether a dispatch can be recalled. This applies to both directly authored and staff-drafted correspondence.

- **Outside an open player decision window**, approval is immediately irrevocable. Treat the courier as having departed for purposes of player control. GHQ queues the dispatch unchanged. The engine timestamps it at the next eligible hourly boundary. A later decision pause cannot restore the right to withdraw it.
- **During an open player decision window**, the player may withdraw or revise the dispatch until final GHQ submission. A revised version requires fresh approval. Submission makes the dispatch irrevocable.

Show the intended mechanical dispatch hour and whether withdrawal is still possible. Countermanding an irrevocable order requires a separate dispatch subject to ordinary courier rules.

## Issuance and rollover (amended 27 December 2026)

Staff movement proposals remain editable drafts. Direct issuance or explicit player approval of an exact HQ movement instruction makes it immediately irrevocable, even during a decision pause. Countermand it with another mechanical instruction. Tactical deployments remain revisable until final GHQ submission.

Delayed ordinary correspondence and HQ movement roll forward unchanged. For player-approved correspondence, GHQ submission for the original approval window ends any withdrawal right even if departure slips. Independent staff dispatches become irrevocable at [durable GHQ release](0007-ghq-delegation.md).

## Rationale and example

A timed reaction interval would reward reflexes. Keeping player input open until the slowest agent responds would let inference latency change dispatch timing.

The amendment prevents newly received intelligence from retroactively changing an order already released. Suppose the player approves an advance between the 09:00 and 10:00 windows. An urgent report opens a 10:00 decision pause. The advance order still goes out at 10:00. The player can approve a countermand during the pause and revise or withdraw that countermand until GHQ submission. If both dispatches go out, each travels independently.

## Dependencies

Staff escalation and review follow [ADR-0004](0004-staff-execution.md), [ADR-0005](0005-staff-alerts.md) and [ADR-0006](0006-correspondence-review.md). [ADR-0020](0020-hourly-synchronization.md) and [ADR-0021](0021-submission-ordering.md) govern synchronization and races. Recovery details (ARCH-10), authorized conferences (TRA-04–06) and detailed mechanical phase ordering (PRE-01, TIME-01) remain open.
