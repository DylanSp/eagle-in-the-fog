# ADR-0034 — Commander reviews and staff inference

Accepted 27 December 2026 · Amended 28 December 2026 · E1a–d · AG-01–02, ARCH-02–04, ARCH-08, ARCH-10, STAFF-01, STAFF-03, MVP-04

## Work classes

Distinguish deterministic harness processing, optional inexpensive classification, operational reasoning and substantial analysis. Both autonomous commanders and staff may use substantial analysis within their existing responsibilities and tool permissions. These classes need not use distinct models. Keep adjudication independent of inference.

## Autonomous commanders

At [each hourly notification](0020-hourly-synchronization.md), retrieve work and archive disclosures before evaluating triggers locally. Submit one final batch even when continuing without inference.

- Require substantive reasoning at campaign start, after each midnight update, for mandatory decisions, every incoming dispatch, newly established hostile contact, due reviews or obligations, and when activity ends or is interrupted and further instructions are needed. Reason if no continuing plan exists. Free-form dispatches may contain orders even in routine acknowledgments.
- For ambiguous developments such as additional sightings or minor delays, optional classification may recommend continuation. Escalate uncertainty or classifier failure to substantive reasoning. A classifier cannot suppress required reasoning.
- Continue deterministically when nothing needs attention. Combine coincident triggers in one reasoning cycle while satisfying every mandatory decision.

## General reconsideration

Persist the due simulated time and optional reason privately in [command SQLite storage](0024-participant-storage.md). At initialization and on completing a due review, let the commander select the next interval. Cap it at a configurable maximum, provisionally six simulated hours. Use the maximum if omitted. No rest exemption.

Intervening reasoning can advance a review but cannot postpone or cancel it. A midnight review is independent unless it coincides with the scheduled review. Track specific obligations separately. Failed reasoning does not reset the interval. Apply [ADR-0003](0003-agent-failure-policy.md).

This preserves initiative during quiet periods and protects intended reviews at the cost of occasional redundant reasoning. The adjudicator needs no access to review schedules.

## Chief of staff

Require no periodic general reconsideration. Check deadlines deterministically and process relevant midnight developments, due assignments and monitoring under [ADR-0004](0004-staff-execution.md). Group related arrivals where practical. Use substantive reasoning for incoming correspondence, significant observations, intelligence interpretation and potential urgency. Limit optional filtering to routine or redundant developments. Preserve [urgent review before GHQ submission](0009-staff-failure.md) so filtering cannot cost the player an intervention opportunity.

## Still open

PRE-01 and TIME-01 inform exact mechanical triggers and midnight ordering. [ADR-0035](0035-model-assignments.md) defers Jev. [ADR-0042](0042-staff-scheduling.md) covers scheduling and [ADR-0043](0043-reasoning-budgets.md) sets provisional budgets. Test missed developments, initiative, redundant reviews and pacing under MVP-04.
