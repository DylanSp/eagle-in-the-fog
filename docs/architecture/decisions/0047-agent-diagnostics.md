# ADR-0047 — Operator diagnostics and agent feedback

Accepted 28 December 2026 · E6b · AG-05, ARCH-05, ARCH-08, MVP-02, MVP-04

## Diagnostic records

Keep diagnostics local to the originating application and available only to the operator under [ADR-0015](0015-security-verification.md). Support operator collection through the launcher. Keep records separate from participant knowledge, model inputs, the player interface and routine status polling. Exclude credentials. Defer centralized ingestion and a diagnostics UI.

- **Development.** Retain complete model interactions for each reasoning cycle, including initial inputs, subsequent requests, model and effort, returned outputs, tool arguments and results, validation failures, corrections and final submissions. Include available reasoning summaries only as returned by the provider. Do not seek private model reasoning.
- **Production.** Keep essential [performance and usage diagnostics](0043-reasoning-budgets.md), errors, recovery and feedback. Retain tool details selectively when useful for failures. Omit routine full model transcripts.

These records help distinguish missing evidence, inadequate tools and unclear prompts from model behavior. They supplement the disclosure log and replay records. Preserve mandatory recovery, audit and application records in both environments.

## Feedback

Expose one structured `submit_feedback` tool to all commanders and staff. Include a category, description and optional suggestion. The harness attaches participant, simulated time, reasoning cycle and application version. Encourage sparse reports of defects or missing capabilities that materially hinder work.

Reporting requires no additional model request, has no mechanical effect and must never block a decision or advancement. Only the operator can review reports. Use recurring issues to guide tool and prompt improvements under [ADR-0008](0008-agent-tools.md).
