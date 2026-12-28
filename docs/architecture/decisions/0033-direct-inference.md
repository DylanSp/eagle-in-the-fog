# ADR-0033 — Direct model provider integrations

Accepted 27 December 2026 · Amended 28 December 2026 · E · ARCH-05, ARCH-08, ARCH-10

Use provider APIs directly through Fly Sprites connectors for deployed inference. Exclude OpenRouter from the inference path. The operator configures provider credentials with Fly. Grant only the required operations to authorized commander and GHQ Sprites under [ADR-0015](0015-security-verification.md). Preserve [local simulated inference](0031-local-development.md).

Direct integration preserves native tool, reasoning and usage controls and reduces the number of services handling private inputs. It avoids an additional common failure dependency and leaves recovery decisions with our harnesses. Accept separate accounts and integration work per provider. Measure latency before drawing performance conclusions.

[ADR-0035](0035-model-assignments.md) selects initial models and defers Jev. Verify gateway compatibility, access, quotas and pricing. [ADR-0040](0040-response-chains.md) covers provider retention, caching and participant isolation. [ADR-0043](0043-reasoning-budgets.md) covers budgets and recovery.
