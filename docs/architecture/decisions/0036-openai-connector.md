# ADR-0036 — OpenAI connector and local inference

Accepted 27 December 2026 · Amended 28 December 2026 · E2c · ARCH-05–06, ARCH-08, ARCH-10, INV-08

## Deployment

Use the Fly OpenAI connector for campaign inference and the Hack-mas connector requirement. The operator configures one dedicated connector per Fly organization in the dashboard with a dedicated OpenAI project key. Retain the connector across campaigns and campaign deletion.

Disable access for all Sprites by default. The [launcher](0026-campaign-provisioning.md) applies matching project and inference labels only to commander and GHQ Sprites and checks access at startup. Exclude the adjudicator, analytical workspace and unrelated Sprites. This avoids per-campaign key provisioning. Shared credentials require [participant isolation](0015-security-verification.md).

Authorized harnesses discover the designated gateway URL through Fly's local connector interface. Call only POST /v1/responses relative to that gateway. Fly supplies authentication. Never fall back to direct OpenAI access in deployment. Preserve [external encryption](0027-service-access.md) and verify the platform-local transport boundary under INV-08.

## Integration and development

Use one Go Responses API adapter with net/http and encoding/json for the [fixed task models](0035-model-assignments.md). One endpoint keeps the integration small and gives the harness control over authentication, deadlines, retries and diagnostics.

In [local development](0031-local-development.md), real inference uses direct HTTPS with a separate development project API key supplied as a Docker Compose secret. Share it only among real-inference participant containers. Keep it out of images, source control, simulated participants, the adjudicator and the analytical workspace. Simulated inference requires no credentials.

## Verification

INV-08 covers gateway compatibility, effective access restrictions and transport. Verify whether Fly can restrict the connector to the single method and path. Include [ADR-0040](0040-response-chains.md) response chaining and isolation in INV-08. [ADR-0043](0043-reasoning-budgets.md) covers budgets and recovery.
