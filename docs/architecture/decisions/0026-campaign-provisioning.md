# ADR-0026 — Campaign provisioning and distribution

Accepted 27 December 2026 · D5a–D5b · ARCH-01, ARCH-06–07

## Provisioning

The local launcher validates configuration and scenario inputs, then provisions fresh dedicated Sprites per campaign under [ADR-0010](0010-trust-model.md) and [ADR-0014](0014-staff-script-isolation.md). Keep a local registry of campaign names and IDs, Fly organization, resource references, versions, backup locations and infrastructure status. Store secrets separately. The adjudicator owns gameplay state.

Reuse one dedicated Eagle in the Fog Managed PostgreSQL cluster per Fly organization by default. Create a separate database and credentials per campaign. Serialize local provisioning and record progress so interrupted setup can resume.

- Check the registry and list Fly clusters before creating one. Rediscover an existing project cluster if the registry is lost. Never adopt unrelated clusters automatically.
- Wait for provisioning in progress. Reconcile uncertain attempts with Fly before retrying. Require operator review for ambiguous matches or a missing previously registered cluster.
- If none exists and no attempt is unresolved, provision automatically. Specify the Developer plan explicitly. Never silently upgrade. Verify cross-launcher duplicate prevention during implementation.

## Distribution

Build Linux service executables first, stage them with versioned resources under the launcher package and embed them in release builds. Development builds load external artifacts. Upload only the executable and resources appropriate to each role. Fresh uploads avoid inheriting campaign state or access from template forks.

Use the Go SDK where supported and direct API calls as needed. Require `flyctl` for [local forwarding](0027-service-access.md). Configure network restrictions and credentials, register managed services and verify readiness. Have the adjudicator initialize the campaign and complete the initial backup before play. See [ADR-0028](0028-campaign-lifecycle.md) for resumption and cleanup.
