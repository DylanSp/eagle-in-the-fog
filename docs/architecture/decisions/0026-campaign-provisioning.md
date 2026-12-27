# ADR-0026 — Campaign provisioning and distribution

Accepted 27 December 2026 · Amended 27 December 2026 · D5a–D5b · ARCH-01, ARCH-06–07

## Provisioning

The local launcher validates configuration and scenario inputs, then provisions fresh dedicated Sprites per campaign under [ADR-0010](0010-trust-model.md) and [ADR-0014](0014-staff-script-isolation.md). Keep a local registry of campaign names and IDs, Fly organization, resource references, versions, backup locations and infrastructure status. Store secrets separately. The adjudicator owns gameplay state.

Reuse one dedicated Eagle in the Fog Managed PostgreSQL cluster per Fly organization by default. Create a separate database and credentials per campaign. Serialize local provisioning and record progress so interrupted setup can resume.

- Check the registry and list Fly clusters before creating one. Rediscover an existing project cluster if the registry is lost. Never adopt unrelated clusters automatically.
- Wait for provisioning in progress. Reconcile uncertain attempts with Fly before retrying. Require operator review for ambiguous matches or a missing previously registered cluster.
- If none exists and no attempt is unresolved, provision automatically. Specify the Developer plan explicitly. Never silently upgrade. Verify cross-launcher duplicate prevention during implementation.

## Distribution

Use Docker Compose as the primary MVP distribution method. The operator runs `compose.yaml` with Docker and Compose installed. Only the launcher and its supporting utilities run locally. Campaign applications run on Fly. Use `compose.dev.yaml` per [ADR-0031](0031-local-development.md) separately for a complete local development campaign.

Package the following as ordinary files in one versioned image.

- Launcher, pinned `flyctl` and PostgreSQL client utilities for the local container platform.
- Adjudicator, commander, GHQ and calculation utility binaries built for the target Linux Sprite architecture independently of the operator's platform.
- Python calculation wrappers, prompts, scenarios and other versioned deployment resources.

The launcher reads artifacts from the filesystem in both release and development builds. This allows independent compilation and avoids embedding binaries in the launcher. Defer standalone native distribution while retaining native development builds.

Supply operator credentials at runtime. Mount persistent storage for the registry, original campaign artifacts needed for repair and [local backups](0025-campaign-backups.md) so they survive container replacement. Keep secrets and campaign data out of images.

Upload only the executables and resources appropriate to each role. Fresh uploads avoid inheriting campaign state or access from template forks.

Use the Go SDK where supported and direct API calls as needed. Use the bundled `flyctl` for [local forwarding](0027-service-access.md). Configure network restrictions and credentials, register managed services and verify readiness. Have the adjudicator initialize the campaign and complete the initial backup before play. See [ADR-0028](0028-campaign-lifecycle.md) for resumption and cleanup.
