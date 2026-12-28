# ADR-0027 — Private transport and credentials

Accepted 27 December 2026 · Amended 28 December 2026 · D5c · ARCH-02, ARCH-05–06, ARCH-09

## Access

Amend [ADR-0011](0011-command-authority.md) and [ADR-0020](0020-hourly-synchronization.md). Use plain HTTP with JSON only for private Sprite-to-Sprite application traffic. Scope named service grants by campaign and role. Deny other connectivity by default under [ADR-0015](0015-security-verification.md).

| Caller | Permitted service | Credential |
|---|---|---|
| Commander or GHQ | Adjudicator gameplay API | Per-command campaign token |
| Adjudicator | Participant notifications and GHQ-only [input cutoff](0050-player-recovery.md) | Separate token per destination |

GHQ manages the [analytical Sprite](0014-staff-script-isolation.md) through the scoped platform operations in [ADR-0030](0030-analytical-recovery.md). No analytical HTTP service, bearer token or verifier resides in the sandbox. Keep all control credentials outside it.

Require encryption for external and database connections. Limit private PostgreSQL access to the adjudicator and its campaign credentials. Preserve authorized connector access by role. Keep Fly administration and provider secrets off gameplay interfaces.

The launcher manages encrypted `flyctl` tunnels for adjudicator administration and heartbeat, GHQ player access, authenticated commander and GHQ status polling under [ADR-0044](0044-participant-monitoring.md), and temporary backup access as needed. Keep management forwards private to the launcher. Publish only the authenticated GHQ player interface on operator-host loopback. Verify forwarding across the container boundary and [player login and sessions](0049-player-api.md) under INV-04. Keep launcher management credentials separate from authenticated player sessions. Expose no public gameplay or management endpoints.

## Trade-off and rotation

Rely on Fly's private routing and grants to avoid managing a campaign CA. We have no verified guarantee of underlying transport encryption on the internal HTTP path. An interceptor could read or alter gameplay data and reuse captured bearer tokens wherever connectivity permits.

The launcher generates independent high-entropy bearer tokens using secure randomness. Callers keep tokens in restricted files outside agent workspaces. Verifiers store SHA-256 hashes. Hashing protects stored verifiers only. Keep secrets out of logs, models and scripts. Replace affected credentials on reprovisioning, backup restoration, suspected compromise or operator request. Replacement preserves participant identity.
