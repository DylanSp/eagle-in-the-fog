# ADR-0031 — Local campaign development

Accepted 27 December 2026 · Amended 27 December 2026 · D7a · ARCH-05–08, MVP-02

## Decision

Use Docker Compose with `compose.dev.yaml` for the complete local campaign. Run PostgreSQL, the adjudicator, GHQ, each autonomous commander and the analytical workspace in separate containers. Give each participant its own persistent volume, credentials and restricted connectivity. Preserve the deployed gameplay protocol, authorization rules and storage engines. Support read-only mounts for scenarios and prompts and optional debugger support in development images.

Allow deterministic or real inference per participant. A [deterministic campaign](0032-deterministic-testing.md) must run without Fly credentials, deployed Sprites or paid inference. Simulate analytical execution by default. Real inference does not authorize local execution of generated code. Evaluate local containment under INV-07 before considering any change to the [analytical Sprite restriction](0008-agent-tools.md).

## Rationale and limits

Containers isolate local campaign processes from the developer's machine and reproduce the service boundaries for integration testing. Verify actual grants, wake behaviour and hostile script containment separately on deployed Sprites under [ADR-0015](0015-security-verification.md).

The [operator configuration](0026-campaign-provisioning.md) in `compose.yaml` runs the launcher for remote campaigns. The mechanism for generating scenario-specific development configurations remains open.
