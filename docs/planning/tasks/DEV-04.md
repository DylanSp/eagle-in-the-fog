# DEV-04 · Runtime configuration, versions and safe HTTP errors

**Objective** — Give applications consistent startup, operator diagnostics and HTTP conventions while keeping private information out of player responses. Start from integrated DEV-01. Apply the [shared contracts and handoff](README.md), ADR-0015–16 and ADR-0047. Respect ADR-0010–11, ADR-0020, ADR-0027, ADR-0044 and ADR-0049–50 for service and audience boundaries.

## Deliverables and sole write scope

Own internal/config/, internal/diagnostics/, internal/version/, internal/httpx/, cmd/*/main.go and cmd/*/run.go plus new runtime-specific tests in those commands. Include package-local usage notes. Keep DEV-01 smoke tests and signatures intact. No changes to assets.go, storage, frontend, Go manifests or shared build files. Use the Go standard library.

## Contracts

- Parse role-specific settings from injected arguments and environment lookup. Document flags over EAGLE_ environment values over safe defaults. Support development and production modes, applicable resource paths and listening addresses. Default to loopback for local listeners. Validate before use, reject malformed or irrelevant flags and keep no-argument execution inert. Pass credential file references only where needed. Never echo values in parse errors. Keep calc free of service configuration and secrets.
- Expose --version offline on each binary with application name, build version (development fallback), available revision and applicable protocol versions. Document an ldflags override without changing Make. Keep gameplay protocol and player API versions distinct, initially v1. Provide an exact-match gameplay compatibility check that rejects absent or unsupported versions before invoking application logic. Leave deployment negotiation and schema versions separate.
- Use structured JSON via log/slog on operator stderr with application, version, severity and stable event name. Use allowlisted attributes. Keep stdout available for command output. Exclude credentials, raw errors containing user data, headers, query strings, bodies, model material and unsanitized configuration. Keep detailed diagnostic records separate from routine logging. Document where future development and production retention policies diverge under ADR-0047.
- Provide bounded HTTP JSON decoding, single-document validation, explicit method and media-type checks and a consistent JSON error writer. Map malformed input, oversized bodies, unsupported media, unknown routes, disallowed methods and internal failure to 400, 413, 415, 404, 405 and 500. Use a closed set of public codes and fixed safe messages, e.g. `{"error":{"code":"invalid_request","message":"Invalid request."}}`. Keep internal causes operator-only. Do not reflect raw paths or identifiers. Document limits and error mapping.
- Compose a testable GHQ handler in run.go using the supplied asset handler. Reserve /api and /api/ including unsupported versions for JSON errors. No live player operations yet. Apply restrictive same-origin CSP to packaged assets, block framing and content sniffing. Keep private gameplay, wake, administration and operator diagnostics off this mux. Do not start a listener. Test protocol checks on synthetic handlers independently of player routing.

## Acceptance and handoff

1. Run make build, make test, make race where supported and go vet ./... . Exercise each --version, including an overridden build. Table-test configuration precedence, role separation, invalid inputs and deterministic defaults without real credentials.
2. Use httptest and an injected asset handler to verify routing, security headers, error statuses, content types, malformed and trailing JSON, boundary sizes, incompatible versions and handler failure. Assert rejected requests never reach protected logic. Repeat with DEV-03 assets during primary integration.
3. Inject distinct sentinel secrets into invalid settings, requests and internal failures. Capture stdout, stderr, response headers and bodies. Require valid structured logs without secrets. Vary hidden diagnostic data alone and compare player status, headers and body for equality. Verify no diagnostic endpoint or individual command progress is exposed. This tests the foundation only. Full ADR-0015 paired worlds remain pending.
4. Return the [common handoff](README.md) with configuration matrix, version override example, package APIs, error catalogue, limits and integration checks needed for DEV-06 and later player contracts.

Exclude authentication implementation, tunnels, credential issuance, business endpoints, long polling, model adapters, transcript storage, feedback tools, diagnostics collection and UI. No listener may be exposed on the strength of these helpers alone.
