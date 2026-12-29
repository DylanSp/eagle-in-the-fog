# Feasibility investigations

28 December 2026 · F3a, F3c · PRE-05, INV-01–09

All nine investigations are open. The [Open Decisions Register](../design/open-decisions-register.md) holds the detailed checks and affected decisions. This plan sets the order, supervision and response to findings. Record results against each ID, including environment, observed behavior, failures, remaining gaps and any decision changes. Never record credentials.

## Supervised sequence

Conduct INV-08, INV-03–04 and INV-01–02 with close human supervision. Do not delegate autonomous provisioning or deployment. Each real-model exercise requires explicit human authorization, even after connector verification. Use simulated responses for independent harness work.

| Order | Investigation | Minimum evidence and response |
|---|---|---|
| 1 | [INV-08 · OpenAI connector](investigations/inv-08-openai-connector.md) | Before PRE-01, verify all three proposed models, gateway discovery, credentials, transport, Responses tools, structured output, reasoning controls, usage, errors and independent response chains. Test allowed and denied Sprite roles and effective endpoint restrictions. Resolve incompatibilities before dependent work. Deployed connector use and isolation are essential. No direct fallback. |
| 2 | PRE-01 · Human-led review | Run the rules review alongside independent [foundation tasks](implementation-plan.md). Keep mechanical contracts provisional until the review establishes dependencies. |
| 3 | INV-03 · Managed PostgreSQL | Verify discovery, automated cluster creation, interruption and duplicate prevention, per-campaign databases and credentials. Manual creation of the shared cluster alone is an acceptable fallback. Preserve automated campaign database and credential management. |
| 3 | INV-04 · Launcher and deployment | Require automated Sprite provisioning. Verify authentication, service isolation, private tunnels and operator-host loopback access. Complete browser recovery, heartbeat, monitoring, backup access and expenditure suspension checks as capabilities arrive. Test the actual operator-local launcher. |
| 4 | INV-01 · Analytical access | Exercise scoped GHQ dataset transfer, Python execution and bounded retrieval. Verify denial against unrelated targets and protect credentials and provenance. |
| 4 | INV-02 · Containment | Verify externally enforced network and connector denial, output bounds, termination including descendants, resource controls and checkpoint recovery. If reliable containment is impractical, generated scripting may be omitted from the submission. Retain built-in tools. |
| 5 | INV-09 · Agent feasibility | Move earlier once representative contracts, actions, prompts and fictional fixtures exist. Evaluate real tool use, memory, order interpretation, legality, staff usefulness, budgets and misleading correspondence. Test Luna for corps command. Repeat with integrated mechanics. |

API compatibility and simulated harness correctness alone cannot establish INV-09. Follow [ADR-0046](../architecture/decisions/0046-agent-evaluation.md) before changing models. Review context, instructions, tools and budgets first. Apply the [human review priorities](development-strategy.md) at each relevant slice.

## Incremental investigations

- **INV-07** — Check Docker Compose, networking, volumes and isolation inside the development Sprite early. Report compatibility gaps before depending on containerized tests. Keep generated-code execution simulated locally. Evaluating real local containment has lowest priority.
- **INV-05** — Alongside persistence and launcher implementation, restore coordinated PostgreSQL and SQLite sets. Verify phase, requests, authority, knowledge and expenditure continuity. Reject incomplete sets. Verify aggregate-only expenditure retention after deletion. Supervise deployed checks.
- **INV-06** — Measure wake and polling overhead during supervised infrastructure tests. Repeat with concurrent participants, long pauses and fast integrated hours. Check detection lag, cost and unchanged simulated decision opportunities. Use Maximum playback for throughput tests.

## Handling exceptions

Manual cluster creation and omission of generated scripting are submission contingencies only. Record any activation and its acceptance implications explicitly. The intended architecture and verification requirements remain in force unless amended. Escalate other failures for architectural review before changing an accepted decision.
