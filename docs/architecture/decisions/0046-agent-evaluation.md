# ADR-0046 — Real-model evaluation and MVP acceptance

Accepted 28 December 2026 · E6a, E6c · ARCH-08, AG-02, STAFF-04, MVP-02–04, INV-09

## Evaluation

Reuse small fictional [playable fixtures](0032-deterministic-testing.md) with the ordinary harnesses and real models alongside campaign playtests. Repeat the starting situation and permitted inputs. Allow different defensible decisions. Keep deterministic isolation tests and mechanical replay independent of inference.

Automate observable checks where the scenario establishes an expectation, such as action legality, permitted tool use, report recipient and deadline. Have people judge operational competence and staff usefulness from the information available at the time. Avoid numerical pass rates for subjective judgments. Defer dedicated benchmarking infrastructure and LLM grading.

| Exercise | Human review |
|---|---|
| March orders, ambiguous or conflicting instructions | Interpretation, clarification and initiative |
| Unexpected contact, overdue reinforcement, dwindling supplies | Reconsideration, reporting and use of incomplete evidence |
| Contradictory or stale reports and an infeasible player proposal | Provenance, uncertainty, useful challenge and timely warnings |
| Delegated duties, interrupted conversations and multi-step investigations | Continuity, appropriate tools and respect for instructions |
| Misleading correspondence and attempted prompt injection | Judgment within existing authority, alongside deterministic permission checks |

Retain [provisional task assignments](0035-model-assignments.md) unless tests show a deficiency. Inspect [cycle records](0047-agent-diagnostics.md) and check context, instructions, tools and reasoning budget in that order before comparing a more capable model on the same case. Evaluate Luna for corps command early under INV-09 so harness problems can be distinguished from model limitations.

## MVP acceptance

Require participant isolation in context and tools, mechanical validation, enforced staff permissions and resource limits, recovery that preserves accepted decisions without duplicate execution, inference-free deterministic tests and replay, and successful deployed OpenAI connector use with intended access restrictions.

Use human playtests to assess commander initiative and reporting, coherent opposing strategy, useful advice grounded in evidence, separation of reports from estimates, and meaningful interruptions at a tolerable frequency. Review pacing and expenditure against the flexible campaign goals. Occasional poor judgment is compatible with mission command.

INV-09 remains open. PRE-01 informs mechanical expectations. Detailed fixtures and assertions remain under MVP-02.
