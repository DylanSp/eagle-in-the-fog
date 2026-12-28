# HTTP JSON conventions

DEV-04 applies ADR-0015, ADR-0027 and ADR-0049. GHQ reserves the decoded and normalized `/api` and `/api/` namespace for JSON. Player operations will use `/api/v1/`. All API paths currently return the same safe 404 JSON response. GHQ's player surface includes its injected asset handler and sets a same-origin CSP, `X-Frame-Options: DENY` and `X-Content-Type-Options: nosniff`.

`JSON(method, maxBytes, action, reportFailure)` constructs a handler that requires the configured method and one `application/json` Content-Type. If supplied, the charset must be UTF-8. The body must be one UTF-8 JSON object. The handler rejects unknown struct fields, malformed JSON and trailing documents or other data. The limit is inclusive in bytes and defaults to 64 KiB when the supplied limit is zero or negative. The handler validates bounded reads when Content-Length is unavailable. Use request types with explicit struct fields and return a DTO containing permitted data. The response is encoded before writing success headers. On an action or encoding error the optional operator callback may emit a fixed event.

`WriteError` emits a closed public code and a fixed message inside the `error` envelope. Responses from these JSON helpers set `Content-Type: application/json` and `Cache-Control: no-store`.

| HTTP status | Code | Condition |
|---|---|---|
| 400 | `invalid_request` | Missing, malformed or trailing JSON or request body read failure |
| 400 | `incompatible_protocol` | Missing, duplicate or unsupported private gameplay version |
| 404 | `not_found` | Unknown route |
| 405 | `method_not_allowed` | Known handler with the wrong method, accompanied by an `Allow` header |
| 413 | `request_too_large` | Body exceeds the assigned limit |
| 415 | `unsupported_media_type` | Missing or incompatible Content-Type |
| 500 | `internal_error` | Application or response encoding failure |

The private gameplay adapter can use `RequireGameplayVersion(next)` to check one `Eagle-Gameplay-Version` header against the exact supported version before calling gameplay logic. Only apply that guard on private gameplay transport. Player sessions, authorization, origin checks, private service routing and management are later work.
