# ADR-0005 — Staff alerts and conversation lifecycle

Accepted 26 December 2026 · Amended 28 December 2026 · B3 · STAFF-03, UX-05, ARCH-03

## Decision

Staff judge urgency in context. Routine notifications enter history. Important notifications attract attention without pausing. Urgent alerts appear independently and pause play under [ADR-0002](0002-hourly-decisions.md). Strongly suppress repeat interruptions unless material changes warrant renewed attention.

Dismissal clears an alert without resuming. Resuming implicitly dismisses outstanding urgent staff alerts. Mandatory mechanical decisions independently prevent resumption until resolved.

Allow one active conversation and one outstanding message in it under [ADR-0042](0042-staff-scheduling.md). Termination allows immediate replacement even during cancellation. An alert leaves it and its pending reply intact. **Discuss** offers to end that conversation and start a new one with the alert as context. Completed conversations remain read-only and cannot resume.

On explicit termination, cancel outstanding conversational work where practical. A terminated conversation cannot deliver replies or initiate executive actions. Preserve durable knowledge, completed drafts, standing responsibilities and delegated permissions.

## Rationale and follow-up

Separate alerts preserve the player's train of thought. Read-only history prevents stale context from silently becoming current. Test interruption frequency and whether important and urgent should merge (MVP-04). [ADR-0053](0053-campaign-controls.md) groups related notices in an attention list and shows urgent banners without switching workspaces. Detailed alert fields remain open.
