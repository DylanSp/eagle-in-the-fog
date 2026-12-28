# ADR-0015 — Infrastructure access and MVP security verification

Accepted 26 December 2026 · Amended 28 December 2026 · C6–C7 · ARCH-01–03, ARCH-05–10, MVP-02

## Access and external services

Deny unnecessary connectivity by default. Restrict connectors by Sprite and operation. Keep Fly administrative credentials with the local launcher wherever possible. Keep credentials out of model context, generated code, player-facing data and ordinary logs.

| Component | Permitted access |
|---|---|
| Local launcher | Operator provisioning and management facilities |
| Adjudicator | Authoritative storage, required infrastructure and the private GHQ cutoff operation and participant wake services under [ADR-0020](0020-hourly-synchronization.md) |
| Commander harness | Restricted gameplay API and authorized inference services |
| GHQ | Commander access, authenticated player interface and scoped remote control of its own analytical Sprite only |
| Analytical Sprite | No outbound access, grants to other Sprites or connectors. GHQ supplies inputs and retrieves untrusted results under [ADR-0014](0014-staff-script-isolation.md) |
| Player client | Authenticated GHQ gameplay interface only |

Only the adjudicator may request the [ADR-0050](0050-player-recovery.md) cutoff or invoke participant wake services. Wake services accept notifications only and expose no gameplay data, arbitrary task execution or administration.

Build model context solely from information available to the invoking participant. Never supply hidden world state for gameplay reasoning. Sharing provider credentials is acceptable only where the application and provider isolate requests, conversation history, external storage and retrieval by participant. Never share provider conversation state across commands or allow external services to bypass simulated communication. Treat model and connector results as untrusted.

## Diagnostics and timing

Keep replay data, raw prompts and responses, technical errors, retries, inference costs and timings in operator-only diagnostics. Agents can submit feedback without reading developer logs or other participants' reports. Restrict participant notices to permitted information under [ADR-0003](0003-agent-failure-policy.md) and [ADR-0009](0009-staff-failure.md).

Hide other commanders' processing and submission status, including in progress indicators. Accept possible inference from aggregate elapsed time or playback speed. Masking this would add delay and complexity. Inference latency must still leave simulated reaction opportunities unchanged under [ADR-0002](0002-hourly-decisions.md).

## MVP acceptance criteria

- Automate deterministic authorization and isolation tests. Reject cross-command reads, impersonation and unauthorized actions. Verify loss of tactical control on handover and loss of live visibility on departure while preserving received records.
- Compare paired worlds differing only in hidden state at equivalent decision boundaries. Hold participant knowledge, entitlements, scripted requests and query order constant. Require equivalent deterministic observations, available actions, validation, estimates, API metadata and assembled model inputs for equivalent permitted outcomes. Run no LLM or decision model. Control individual rolls where needed. Different worlds need not evolve identically under a shared seed because hidden events can consume draws. Verify identical-input replay separately under [ADR-0019](0019-mechanical-replay.md).
- Integration-test GHQ permissions and recovery. Verify revocation blocks unreleased work and preserves durable releases. Reconcile uncertain dispatch acceptance without duplicates. Malicious content cannot grant tools or executive authority.
- Test deployed Sprite connectivity, credential isolation and script restrictions. Verify denied access to protected files, credentials, networks, connectors and adjudication, and termination of runaway scripts.
- Separately run a small set of adversarial model playtests with misleading correspondence and prompt injection. Assess behavior without expecting identical model outputs.

Comprehensive penetration testing, sophisticated timing analysis and formal verification fall outside MVP scope. [ADR-0026](0026-campaign-provisioning.md) and [ADR-0027](0027-service-access.md) cover provisioning, network configuration and credential lifecycle. [ADR-0036](0036-openai-connector.md) governs connector access. [ADR-0040](0040-response-chains.md) permits stored intermediate responses only within isolated reasoning cycles and keeps response IDs under harness control. Detailed fixtures remain under MVP-02.
