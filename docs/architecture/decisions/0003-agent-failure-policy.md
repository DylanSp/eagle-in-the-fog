# ADR-0003 — Agent failure and recovery

Accepted 25 December 2026 · Amended 28 December 2026 · ARCH-10.1–10.4

## Decision

**ARCH-10.1 — Operating modes.** Both modes retry transient failures and allow bounded correction of invalid submissions within the same decision window. Both enforce the same mechanical rules and permissions. If recovery attempts or the reasoning budget are exhausted, debug mode suspends advancement and reports the error to the developer. Production follows the safeguards below.

**ARCH-10.2 — Isolated failure.** In production, an isolated autonomous commander failure after recovery is exhausted may trigger an explicitly defined fallback for that decision type. For ordinary decisions this may mean issuing no new action while existing legal activities continue. Suspend if no valid fallback is defined.

**ARCH-10.3 — Mandatory decisions.** Define a deterministic, mechanically valid fallback for each mandatory autonomous decision wherever practical. Use only information available to the commander and apply ordinary authorization and validation. Suspend if the decision cannot be satisfied. Mandatory human decisions still require player input.

**ARCH-10.4 — Systemic failure.** Suspend advancement in production when widespread or persistent failures compromise meaningful autonomous play, even if individual decisions have valid fallbacks.

## Correction and visibility

For malformed or illegal submissions, return only errors the participant is entitled to see. A commander requesting three patrols with two available may revise the request. A legal march toward an unseen enemy must pass validation and encounter the enemy through normal adjudication.

Keep technical diagnostics separate from participant knowledge. Record the failed decision, simulated time, recovery attempts, fallback inputs and accepted actions for diagnosis and mechanical replay. An isolated commander failure ordinarily produces no player-facing technical alert. For the player’s own staff, see [ADR-0009](0009-staff-failure.md).

## Rationale and limits

[ADR-0002](0002-hourly-decisions.md) keeps simulated reaction opportunities independent of inference speed. Recovery consumes no simulated time. A slow response alone does not represent a commander choosing inaction. Production accepts a narrow exception for exhausted recovery because isolated failures can plausibly represent command friction. A timeout can misclassify slow inference as failure, so the recovery policy can affect outcomes. Replay uses the recorded decisions.

A missing initial deployment could cause defeat and pursuit. Continuing by default would be especially costly in that case. Widespread automatic continuation could leave entire armies unresponsive.

## Follow-up

[ADR-0043](0043-reasoning-budgets.md) sets cycle limits and retries. [ADR-0044](0044-participant-monitoring.md) defines asynchronous systemic detection. [ADR-0021](0021-submission-ordering.md) governs duplicate prevention. Specify decision-specific fallbacks, including tactical deployment, after the relevant rules review (PRE-01). Resolve genuine negotiation impasses separately (TRA-04–06).
