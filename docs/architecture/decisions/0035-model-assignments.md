# ADR-0035 — Initial model assignments and deferred classification

Accepted 27 December 2026 · Amended 28 December 2026 · E2a–b · ARCH-08, AG-01, MVP-04

Target OpenAI's Responses API through the [direct Fly connector](0033-direct-inference.md), subject to gateway verification. The trusted Go harness selects a fixed model by task. No runtime model configuration, model-requested escalation or automatic substitution.

| Task | Provisional model |
|---|---|
| Ordinary corps decisions, routine intelligence maintenance and administration | GPT-6 Luna |
| Staff urgency assessment, correspondence and dispatch review | GPT-6.1 Terra |
| Autonomous army decisions, tactical command, interactive staff conversation, assigned investigations and scripting | GPT-6.2 Sol |

Use Sol for the entire commander cycle when tactical decisions coincide with ordinary work. Start corps commanders on Luna to shorten development feedback cycles. Measure latency and competence before confirming assignments. Consider Terra if Luna proves inadequate for operational reasoning.

## Jev deferred

Keep [hourly triggers](0034-inference-cycles.md) unchanged. Use deterministic continuation for quiet hours and send ambiguous developments directly to the assigned reasoning model. Luna supports structured decisions, so a separate classifier initially adds integration work and another potential failure point for little expected savings.

If Luna struggles to decide reliably or quickly whether to continue or reconsider, compare Jev's typed choices and probabilities on the same permitted inputs. Measure missed developments, unnecessary reasoning and end-to-end latency. Jev could filter ambiguous cases only. Preserve unconditional reasoning and escalate uncertainty or classification failure.

Target $20 in inference per seven-day campaign, excluding infrastructure. INV-08 covers connector verification. See [ADR-0043](0043-reasoning-budgets.md) for reasoning limits and [ADR-0045](0045-inference-expenditure.md) for spending safeguards.
