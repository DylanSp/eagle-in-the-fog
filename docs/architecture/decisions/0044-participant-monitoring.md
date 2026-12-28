# ADR-0044 — Participant status and systemic failure

Accepted 28 December 2026 · E5b–c · ARCH-03, ARCH-05–08, ARCH-10.4, INV-04, INV-06

## Monitoring

During active play the local launcher polls all autonomous commanders and GHQ concurrently every 15 seconds initially. Use an authenticated launcher-only management endpoint under [ADR-0027](0027-service-access.md). Accept brief wakes of sleeping commanders. Verify private access and measure wake overhead under INV-04 and INV-06.

Report operational health, evaluation progress, last successful inference, consecutive failures, recent reasoning outcomes by simulated hour and [cumulative usage](0045-inference-expenditure.md). Preserve enough history to detect failures across multiple hours between polls. Exclude gameplay intelligence, messages and model reasoning. Distinguish an unreachable management path from a confirmed harness failure in operator diagnostics.

Harnesses handle individual recovery. The launcher detects systemic failure and requests suspension. The adjudicator enforces mechanical completion and suspension independently of inference monitoring. Polling does not gate hourly commitment. Valid fallback decisions may advance play before detection. An absent batch still blocks advancement unless ordinary recovery supplies valid inputs.

## Provisional suspension criteria

Count failed reasoning cycles after [bounded recovery](0043-reasoning-budgets.md). Apply [ADR-0003](0003-agent-failure-policy.md) and [ADR-0009](0009-staff-failure.md) independently, including debug suspension and immediate handling of broad outages.

- In one hour at least half of the autonomous commanders requiring inference fail, with at least two failed commanders.
- One commander fails three consecutive required reasoning cycles. Deterministic continuation never resets the count.
- The chief of staff fails three consecutive substantive reasoning cycles.
- Three consecutive status polls fail for any required participant.
- A confirmed authentication or configuration fault prevents continued inference. Suspend without waiting for repeated failures.

Require explicit operator resumption after systemic suspension. Specify status history bounds, ordering for overlapping staff outcomes and detection of stalled work during implementation. Tune thresholds in playtests.
