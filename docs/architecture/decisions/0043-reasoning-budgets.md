# ADR-0043 — Pacing, diagnostics and reasoning limits

Accepted 28 December 2026 · E5a–c · ARCH-02–03, ARCH-08, ARCH-10, MVP-04

## Pacing

Keep [ADR-0001](0001-campaign-pacing.md)'s flexible 1–2 hour goal. Allow 90 minutes including 30 minutes of paused deliberation for planning. Set no detailed hourly or response-time targets. Evaluate responsiveness in playtests.

Use basic structured operator-only logs for hourly processing duration separate from pauses and playback waits, reasoning cycle duration and task type, model latency and token usage, tool counts, retries and failures. Diagnose measured bottlenecks before investing in monitoring infrastructure.

## Provisional limits

The harness enforces these limits per [reasoning cycle](0037-reasoning-context.md). Output limits apply per request and include billable reasoning tokens. Cap each request timeout at the remaining cycle time.

| Category | Tasks | Requests | Cycle | Request timeout | Output tokens |
|---|---|---:|---:|---:|---:|
| Routine | Urgency, dispatch feasibility, routine intelligence maintenance | 5 | 60 s | 30 s | 4,096 |
| Operational | Autonomous decisions including battles, interactive staff replies | 10 | 120 s | 30 s | 8,192 |
| Extended | Explicitly assigned substantial investigations | 20 | 300 s | 90 s | 16,384 |

Allow up to eight tool calls per model response. Retain [script limits](0030-analytical-recovery.md). Warn when the budget runs low. On the last request require a final decision, disabling further analysis while preserving necessary submission tools. Enforce normal authorization and validation throughout. No cumulative tool, token or monetary limit per cycle. [ADR-0045](0045-inference-expenditure.md) covers campaign spending.

Set reasoning effort independently of category alongside [model assignments](0035-model-assignments.md). Start low for routine tasks and ordinary corps decisions, medium for army decisions, tactical decisions and interactive staff replies, high for assigned substantial investigations. Verify support under INV-08 and tune with MVP-04.

## Recovery

Retry transient network interruptions, timeouts, HTTP 429 and 5xx responses at most twice per failed model request. Use exponential backoff with jitter and respect provider retry guidance within the original deadline. Transport retries consume elapsed time without using another reasoning turn. Correction requests for malformed output or invalid agent decisions count toward the request limit. Preserve [GHQ batch correction rules](0041-ghq-batches.md).

Suspend and report confirmed authentication, permission or configuration failures and application defects. On exhaustion follow [ADR-0003](0003-agent-failure-policy.md) and [ADR-0009](0009-staff-failure.md). Separate inference retries from [mechanical request reconciliation](0021-submission-ordering.md). These safeguards bound runaway work without imposing simulated-time penalties for slow inference.
