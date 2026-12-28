# ADR-0040 — Provider state and response isolation

Accepted 27 December 2026 · Amended 28 December 2026 · E3d · ARCH-03, ARCH-05, ARCH-08, ARCH-10, INV-08

## Provider state

Use the [OpenAI Responses adapter](0036-openai-connector.md) with provider storage enabled for intermediate responses. Start every [reasoning cycle](0037-reasoning-context.md) independently. Link successive requests in that cycle with `previous_response_id`. This avoids rebuilding intermediate exchanges and tool history on every call.

Only the trusted harness selects response IDs. Keep them private and scoped to the campaign, participant and cycle. Never reuse a chain across staff tasks, conversation turns or commands. Reapply trusted instructions and task-specific tool permissions on each request. Keep provenance distinct for player input, correspondence, observations, notes and tool results. Validate arguments and current authority independently of model output.

Accept ordinary provider retention, including stored intermediate responses. Use automatic prefix caching with stable common instructions and tool definitions where practical. Start without explicit cache keys or custom breakpoints. Keep cache and usage diagnostics operator-only. Correctness and isolation must hold without cache hits.

## Continuity and verification

Keep [player conversations](0039-staff-conversations.md) and durable participant knowledge locally. Exclude provider-managed Conversations API objects, external retrieval, hosted knowledge stores and provider-executed tools from the MVP. After interruption reconcile durable effects before regenerating incomplete reasoning under [ADR-0024](0024-participant-storage.md). Recovery must work without a provider transcript.

Verify response chaining through Fly under INV-08, including concurrent independent cycles and unavailable predecessor responses. [ADR-0043](0043-reasoning-budgets.md) covers budgets and recovery. Test that model output cannot select another chain or elevate permissions.
