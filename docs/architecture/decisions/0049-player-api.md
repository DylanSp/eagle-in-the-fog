# ADR-0049 — Player API, authentication and synchronization

Accepted 28 December 2026 · F1b.1–3 · ARCH-05, ARCH-07, ARCH-09, INV-04

## Player interface

Expose a versioned HTTP JSON API from GHQ. Generate TypeScript types from dedicated Go player contracts to limit drift. Choose generation tooling during implementation. Acknowledge long-running requests promptly and make completed results available independently. Publish only complete checked staff replies under [ADR-0004](0004-staff-execution.md).

The adjudicator owns the world. GHQ constructs an explicit permitted player view from its records. Apply [ADR-0015](0015-security-verification.md) to all responses, including identifiers, revisions, errors and notifications. Exclude undisclosed scenario data, individual commander progress, diagnostics and infrastructure credentials. The [browser](0048-player-frontend.md) owns presentation state and unfinished input. [ADR-0050](0050-player-recovery.md) covers persistence and control.

## Authentication

The launcher presents a short-lived, single-use login link through the [loopback forward](0027-service-access.md). Put the temporary credential in the URL fragment, exchange it with GHQ for a player session and remove it from the browser URL. Keep credentials out of logs. Use a host-only HttpOnly, SameSite=Strict session cookie on a dedicated campaign-specific localhost hostname because ports alone do not isolate cookies. Verify hostname, cookie and tunnel behavior under INV-04.

Validate the expected host and origin, require CSRF protection for mutations and enforce a restrictive Content Security Policy. Display untrusted content as text or sanitized Markdown. Prohibit arbitrary HTML and executable content. Revoke sessions on campaign shutdown, replacement or restoration. Keep player sessions separate from launcher management and GHQ participant credentials.

## Change notifications

Start with a consistent current view and its GHQ-local player revision. Load permitted static geography once and fetch extensive histories on demand. Maintain one outstanding long poll per active client with the last synchronized revision. Return immediately when behind, otherwise wait for changes or timeout. Consolidate affected resources across revisions. Advance the sequence only for player-visible changes.

Refresh affected resources, ignoring older responses. Advance the synchronized revision only after applying the required updates. Reissue on normal timeout and use bounded backoff after failures. Fetch a fresh current view on reconnection, gaps beyond retained changes or uncertain synchronization. Durable records remain available independently of notifications.

Long polling reuses ordinary HTTP authentication and recovery for a single player. Accept a brief gap between requests. The revision check covers changes during that gap. Omit SSE, WebSockets and fine-grained patches for the MVP.
