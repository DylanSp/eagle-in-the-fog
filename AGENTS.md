# Project Instructions

## Project overview

This project is an agent-driven Napoleonic operational wargame adapted from Flight of the Eagle. The player acts as an army commander, assisted by an AI chief of staff. Other commanders are autonomous agents.

## Sources of truth

- `docs/design/game-design-document.md`: established gameplay requirements.
- `docs/design/open-decisions-register.md`: unresolved decisions and deferred features.
- [Accepted architecture decisions](docs/architecture/decisions/) supplement the game design.
- [Development strategy](docs/planning/development-strategy.md), [implementation plan](docs/planning/implementation-plan.md) and [investigations](docs/planning/feasibility-investigations.md) guide execution.

### Planned specifications

- `docs/rules/` — simulation engine specification and detailed mechanical rules.
- `docs/agents/` — agent system specification.

## Development workflow

- Use the development Sprite by default. The primary session coordinates delegation, shared contracts, integration on main and authoritative documentation.
- For delegated implementation, read the assigned task brief under `docs/planning/tasks/` and its referenced decisions. Work in the assigned Git worktree and branch. Respect file ownership and flag scope or contract conflicts.
- Test and commit small changes on the task branch. Report commits, test results, gaps and blockers. The primary session reviews and runs combined deterministic regression tests before merging.
- Do not autonomously provision or deploy infrastructure. INV-01–04 and INV-08 require close human supervision.
- Use simulated inference by default. Obtain explicit human authorization for each real-model testing exercise, including after INV-08. Keep local analytical script execution simulated.

### Codex attribution

- For commits Codex authors autonomously, add the `AI-Author: Codex` trailer with `git commit --trailer "AI-Author: Codex"`.
- For pull requests Codex opens for its autonomous work, add `Authored by Codex` on its own line in the description.

## Design decisions

Read the relevant specifications before implementing a feature. Flag conflicts between authoritative documents and seek clarification before relying on either interpretation.

Reference applicable decision IDs in specifications and implementation tasks. When a decision is resolved, update its register entry with the outcome, rationale and affected specifications.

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

- Complete the Flight of the Eagle rules review (PRE-01) before finalizing the simulation engine specification or foundational mechanical models.
- Temporary mechanical simplifications must preserve the full ruleset’s requirements for state, authority, information boundaries and timing.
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
