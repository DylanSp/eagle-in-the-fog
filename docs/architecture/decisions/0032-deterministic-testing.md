# ADR-0032 — Deterministic tests and playable fixtures

Accepted 27 December 2026 · Amended 28 December 2026 · D7b · ARCH-01–05, ARCH-07, ARCH-10, MVP-02

## Fixtures and controls

Use small, fictional, playable [scenarios](0018-scenario-initialization.md) with the ordinary JSON schema and validation path. Add no test-only fields or loader behaviour. Keep decision scripts, model responses, seeds, controlled rolls, state overrides, failure injection and assertions in Go tests. This lets different tests exercise the same starting position without changing the scenario.

Allow tests to bypass playback pacing, advance a specified number of hours or until a mechanical condition, and inspect authoritative state. Keep these controls outside participant APIs. Continue to enforce decision barriers, authorization and validation.

## Test levels

| Environment | Coverage |
|---|---|
| Go unit tests | Individual rules, calculations and edge cases |
| In-memory engine | Simultaneous movement, contact, traffic, courier journeys and replay determinism |
| [Local containers](0031-local-development.md) | Protocol, private knowledge, authorization, persistence and recovery |
| Deployed Sprites | Grants, credential isolation, lifecycle and analytical containment |
| Real-model playtests | Behaviour, usefulness, cost and adversarial correspondence under [ADR-0046](0046-agent-evaluation.md) |

Scripted mechanical participants submit actions through the ordinary gameplay API. Simulated model providers exercise real harnesses with predetermined replies, tool calls, malformed outputs and failures. Keep inference out of [paired-world comparisons](0015-security-verification.md).

Cover hidden formations, conflicting reports, urgent interruptions during conversation, revocation during drafting, lost acknowledgments, restart around commitment and coordinated restoration. Verify [hourly checksums](0019-mechanical-replay.md). PRE-01 informs mechanical expectations. Detailed fixtures and assertions remain under MVP-02.
