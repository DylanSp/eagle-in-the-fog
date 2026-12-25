# Project Instructions

## Project overview

This project is an agent-driven Napoleonic operational wargame adapted from Flight of the Eagle. The player acts as an army commander, assisted by an AI chief of staff. Other commanders are autonomous agents.

## Sources of truth

- `docs/design/game-design-document.md`: established gameplay requirements.
- `docs/design/open-decisions-register.md`: unresolved decisions and deferred features.
- `docs/rules/`: detailed mechanical rules.
- `docs/architecture/`: established technical decisions.
- `docs/planning/`: implementation priorities and milestones.

Read the relevant specifications before implementing a feature.

Do not silently resolve open design decisions. Identify ambiguities and request clarification when they materially affect implementation.

## Core design invariants

- The simulation engine owns authoritative game state.
- Agents only access information they are entitled to receive.
- Agent beliefs may be incomplete, outdated or incorrect.
- Mechanical adjudication must not depend on LLM judgment.
- Natural-language orders and mechanical actions are distinct.
- Simulation outcomes should be reproducible given identical initial state, actions and random seed.
- Simulated time must remain independent of real-world agent execution latency.

## Implementation principles

- Preserve structural compatibility with the intended full ruleset.
- Prefer incremental mechanical fidelity over incompatible shortcuts.
- Avoid implementing deferred features without explicit instruction.
- Prefer straightforward implementations over speculative abstractions.
- Keep agent prompts separate from application code.

## Testing

- Add tests for new mechanical rules and important edge cases.
- Use small deterministic scenarios for integration testing.
- Test information isolation as well as mechanical correctness.
- Run relevant tests before completing a task.

## Documentation

Update relevant documentation when implementation changes established behavior.

Do not silently change gameplay requirements to accommodate implementation difficulties.