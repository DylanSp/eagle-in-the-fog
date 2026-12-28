# ADR-0037 — Reasoning cycles and initial context

Accepted 27 December 2026 · Amended 28 December 2026 · E3a, E3d · AG-01–03, AG-05, ARCH-03, ARCH-05, ARCH-08, MVP-04

## Terminology

| Term | Meaning |
|---|---|
| Conversation | Player interaction with the chief of staff, recorded by GHQ under [ADR-0039](0039-staff-conversations.md) |
| Reasoning cycle | One bounded agent task, potentially involving several model requests and tool calls |
| Model request | One inference API call |
| Response chain | Linked OpenAI responses within one cycle under [ADR-0040](0040-response-chains.md) |
| Conference | In-game exchange between nearby commanders, subject to TRA-04–06 |

## Context construction

Start each cycle with fresh, participant-local context. Compose separately versioned Markdown instructions for common behavior, role, task and applicable rules or tool guidance. Keep scenario briefings with scenario resources. The trusted harness supplies only tools permitted for the current task.

For autonomous commanders include simulated time, triggers, a compact summary of own position, activity and condition, mandatory decisions, due obligations and the current assessment. Supply new correspondence and observations in full, including information accumulated during deterministic continuation. Retrieve older material, detailed state, geography and supplementary notes through [knowledge tools](0038-working-knowledge.md).

Track substantive review progress durably per command, separately from [delivery acknowledgments](0022-disclosure-delivery.md). Advance only through information covered by a successful review. Failed reasoning, fallback or simple receipt cannot consume unseen material. Keep later arrivals pending.

Each commander maintains `/command/assessment.md` in private SQLite with their interpretation of orders, situation, intentions, assumptions and reconsideration conditions. Leave organization to the commander. Include the whole document when present to avoid a retrieval round trip. Start with an 8 KiB write limit. Reject oversized revisions with a correctable error and preserve the previous document. Allow separate notes.

Give staff focused context for each task, including its relevant instructions and evidence. Present new correspondence and observations in full for their assessment. No general staff assessment is automatically included. This limits repeated material without losing the original evidence.

## Follow-up

Test the assessment limit and retrieval behavior under MVP-04. [ADR-0043](0043-reasoning-budgets.md) bounds output. Input overflow handling for large batches of new information remains open. PRE-01 informs exact mechanical fields.
