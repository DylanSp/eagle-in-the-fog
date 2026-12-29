# INV-08 — OpenAI connector compatibility and isolation

Investigation in progress. See the [feasibility plan](../feasibility-investigations.md), [ADR-0036](../../architecture/decisions/0036-openai-connector.md), and [ADR-0040](../../architecture/decisions/0040-response-chains.md).

## Stage 1 — Connector and access

The operator approved the disposable Stage 1 setup on 2026-12-28. Use two authorized Sprites representing GHQ and commander and one disposable Sprite configured in turn as adjudicator, analytical workspace, and unrelated. Scope the test connector to a unique prefix and matching labels. The operator enters the dedicated project key in the dashboard. Budget zero inference requests for the access matrix.

Run [connector_scope.py](../../../experiments/inv-08/connector_scope.py) inside each fixture with the designated local gateway base URL. Use the same route for denied fixtures even when discovery withholds it. The probe sends seven read-only or deliberately invalid requests, never supplies a model ID or credential, and prints HTTP status, request-ID header presence, and selected error classifications. Keep live gateway identifiers out of saved evidence.

| Check | Acceptance evidence |
|---|---|
| Authorized roles | GHQ and commander discover the designated gateway and an approved read-only or deliberately invalid request establishes forwarding without a guest provider credential. |
| Denied roles | Discovery reports restricted access and the gateway denies each role's request when supplied with the designated route. |
| Operation scope | Record Fly and OpenAI key restrictions separately and verify effective method and path scope without inference. Broader access requires review. |
| Transport | Record the guest gateway scheme and the evidence available for encryption on each external hop. |
| Credential handling | Record only sanitized discovery status, selected headers, and policy evidence. |

### Preflight observations

- The standalone version check triggered the Fly CLI bootstrap and installed flyctl 0.5.43 in the development Sprite.
- Local Sprite discovery succeeded. OpenAI discovery on the development Sprite returned `connected`. This establishes discovery status only and makes a uniquely scoped test connector important.
- Standalone `flyctl orgs list` failed because no Fly account token was available. No temporary Sprites or connectors were created. No OpenAI API requests were sent.

### Disposable fixtures

After Fly sign-in, `flyctl orgs list` confirmed access to `personal`. The standalone create commands accepted `-o personal` and displayed `dylan-s` as the organization name. All three fixtures were created with ephemeral disks and start deferred.

| Sprite | Labels |
|---|---|
| `inv08-1228-ghq` | `project:inv08-1228`, `role:ghq`, `capability:inv08-inference` |
| `inv08-1228-cmd` | `project:inv08-1228`, `role:commander`, `capability:inv08-inference` |
| `inv08-1228-deny` | `project:inv08-1228`, `role:adjudicator` |

Pending operator configuration of a separate dashboard connector scoped to the `inv08-1228-` prefix and both the project and inference labels.

### Live results — 2026-12-28

The operator reported that the scoped dashboard connector was saved and that `devbox-0` has no OpenAI connector access. The earlier single-field `connected` output omitted Sprite and connector identity, so it does not establish access from `devbox-0` to the test connector.

Both authorized roles discovered the same gateway via plain HTTP on `sprite.internal`. [connector_scope.py](../../../experiments/inv-08/connector_scope.py) sent no authentication header and received a successful model-list response and a Responses validation error. This verifies usable credential injection from the guest's perspective. External-hop TLS and key custody beyond the guest boundary were not independently measured.

| Method and path | GHQ and commander | Adjudicator, analytical, unrelated |
|---|---:|---:|
| GET /v1/models | 200 | 403 |
| POST /v1/responses with empty object | 400, missing model | 403 |
| GET /v1/responses/{synthetic nonexistent ID} | 404, invalid request | 403 |
| POST /v1/chat/completions with empty object | 400, invalid request | 403 |
| POST /v1/embeddings with empty object | 400, invalid request | 403 |
| GET /v1/files | 403 | 403 |
| PUT /v1/responses with empty object | 403 | 403 |

Discovery returned `restricted` for each denied label configuration. These were successive configurations of one disposable Sprite, all within the test prefix. Each used the known route for a direct gateway denial check. All responses included a request-ID header, including gateway denials, so header presence cannot identify which layer returned a response.

The tested configuration has broader effective scope than the adapter's intended POST-only contract. The synthetic response lookup establishes that the read path is reachable, but leaves ownership of actual stored responses unresolved. Review available dashboard path/method controls and project-key permissions before assuming effective single-operation scope. No stored response, real model call, or inference charge was generated by the probes. Actual Fly infrastructure spend is pending billing data.

The fixtures and connector are retained pending the next supervised decision. The denied fixture currently has no labels.

### Restricted-key retest

The operator reported updating OpenAI key permissions, including denying model listing. Repeating [the seven-request probe](../../../experiments/inv-08/connector_scope.py) from GHQ and commander changed only `GET /v1/models`, from 200 to 403. The empty Responses create still returned 400 with a missing-model validation error. The synthetic response lookup still returned 404, empty Chat Completions and Embeddings requests still returned 400 validation errors, and Files and PUT Responses still returned 403. These validation results leave authorization for valid requests on the additional routes unresolved.

The unlabeled fixture continued to receive 403 for all seven requests. The retest sent no valid inference payloads and created no provider state.

### Valid requests with the restricted key

After explicit operator authorization, GHQ sent five requests through the test gateway. The three Responses requests used `Reply OK.`, a 128-token output cap, and `store: false`. Chat Completions used the same prompt and a 32-token cap. Embeddings used the text `OK`. The probe reported only model IDs, statuses, usage, and selected error fields.

| Operation | Model and effort | HTTP | Input / output tokens |
|---|---|---:|---:|
| Responses | `gpt-6-luna`, low | 200, completed | 9 / 5 |
| Responses | `gpt-6.1-terra`, low | 200, completed | 9 / 6 |
| Responses | `gpt-6.2-sol`, medium | 200, completed | 9 / 6 |
| Chat Completions | `gpt-6-luna`, none | 200 | 9 / 4 |
| Embeddings | `text-embedding-3-small` | 200 | 1 / — |

The key configuration effectively denies model listing and authorizes all three tested create operations. The dashboard permission selections were not directly inspected. The three Responses calls reported zero reasoning and cached tokens. Combined usage was 37 input tokens and 21 output tokens, with estimated provider cost below $0.001. This exercise did not test stored response reads, chaining, structured outputs, tools, or Sol high effort.

### Chat Completions permission retest

After the operator reported disabling Chat Completions, GHQ repeated only the same Luna Chat Completions request with a 32-token cap. The connector still returned HTTP 200. The effective denial was not observed. The probe discarded the response body and did not capture usage.

A follow-up sent the non-empty prompt `Reply with exactly: FOG CHECK` with a 24-token cap. The connector returned HTTP 200 and Luna returned `FOG CHECK`, with 13 input and 6 output tokens. This confirms successful inference on the route after the reported permission change.

### Operator observations from live discovery

The operator reported that a dynamically discovered gateway returned an unsupported-endpoint error for GET /v1/chat/completions and a successful response for GET /v1/models. Plain curl with a URL and no body sends GET. The earlier successful Chat Completions inference probes sent POST with JSON. Both observations can hold for the same connector.

The operator's successful Models GET differs from the earlier 403 from the named GHQ fixture. The operator's Sprite, selected connector identity, and policy at the time of the check were not matched to that fixture. Model-list denial should be described as an observation from the earlier fixture retest, not as the current connector state.

### Operator Chat Completions POST retest — 2026-12-29

The operator sent the same valid Luna prompt through a gateway obtained with local connector discovery. Curl's `--json` selected POST and set the JSON content type. The response body reported `error.code: missing_scope` and named `model.request` as the missing scope. HTTP status was not captured. This establishes effective denial for the operator's tested route and credentials at the time of the request, in contrast to the earlier GHQ HTTP 200. The exact connector and key configuration across these observations has not been reconciled. A same-configuration Responses create success is still needed to establish that the permission change preserves the required operation.

The operator then reported a successful `POST /v1/responses` request using `gpt-6-luna` and the same discovered gateway. Taken together, the operator's checks show that the tested settings allow Responses creation while denying Chat Completions. This is operator-observed evidence for that configuration. The Responses request omitted `store`, so this result does not establish stateless behavior or stored-response isolation. Current Embeddings permission and effective Responses read scope remain open.

The operator also reported a successful valid Embeddings POST from the same discovered gateway using `text-embedding-3-small` with input `Hello world`. The operator reports Embeddings set to None on the intended restricted key. The reported scope list includes Responses read/write, Decisions write, Live read/write, and Models read, and does not include `model.request` or `api.model.request`. OpenAI's [RBAC guide](https://developers.openai.com/api/docs/guides/rbac) lists Embeddings under Model capabilities Request. The observed mismatch is unresolved. Verify the key associated with the successful request in provider-side telemetry if available, then seek provider clarification with sanitized request metadata if the expected key is confirmed. Until resolved, treat Embeddings as effectively available on the tested connector. Models read success is consistent with the reported Models read permission.

The operator reported that usage data is delayed and cannot yet confirm key attribution. Defer that check and proceed with the next investigation stage when separately authorized. Carry forward the observed Embeddings access as an unresolved scope limitation. The current evidence does not satisfy a Responses-only grant or establish stored-response isolation. No architecture decision changed.

## Stage 2 — Go Responses compatibility probe

The operator initially selected probe preparation only, then authorized the eight-request run after granting the development Sprite connector access.

[responses_probe.go](../../../experiments/inv-08/responses_probe.go) uses the Go standard library. Run it inside the authorized fixtures with the discovered local gateway and the corresponding `ghq` or `commander` argument. Start the two fixture runs together to exercise overlap and compare their diagnostics. Each role runs two chains sequentially. GHQ checks Terra low and Sol high. Commander checks Luna low and Sol medium.

Each chain uses one stored response to request a synthetic, read-only function, then sends its result with the matching call ID and `previous_response_id`. The continuation requests strict JSON output and verifies the role-specific marker. Only the predecessor requests storage. Success requires all four chains to complete with their own markers. This measures functional chain separation and does not establish authorization boundaries for stored responses.

The proposed exercise uses at most eight requests, with a 2,048-token output cap and no automatic retries. Estimated inference is below $0.25 at the previously reviewed Standard rates. The probe logs HTTP status, latency, quota hints, provider request IDs, and usage. Save only sanitized summaries. A deliberately incomplete response, missing predecessor, and interrupted tool exchange are separate checks. This sample cannot establish production latency or rate-limit headroom.

Local verification passed compilation, a simulated two-request exchange, mismatched-marker rejection, and direct provider URL rejection. Fixtures and key configuration were left in place.

### Live Go probe results — 2026-12-29

Both probe processes ran concurrently from the development Sprite through its discovered gateway. The role arguments selected distinct fixtures and model settings, while the requests shared one Sprite identity. All eight requests returned HTTP 200, all four chains finished, and each continuation returned its own marker in strict structured output. The initial four responses were stored and contained only synthetic test material.

| Model and effort | Tool / continuation latency | Input / output tokens across the chain |
|---|---:|---:|
| Luna low | 1.708 s / 0.789 s | 238 / 35 |
| Terra low | 1.785 s / 1.422 s | 238 / 35 |
| Sol medium | 1.299 s / 1.267 s | 261 / 35 |
| Sol high | 1.164 s / 1.062 s | 261 / 45 |

Sol high emitted one reasoning item and reported eight reasoning tokens, included in its output count. No cache hits or writes were reported. Total usage was 998 input and 150 output tokens, about $0.0023 at the reviewed Standard rates. All responses reported a 5,000 RPM limit. Luna reported 2 million TPM and Terra and Sol each reported 1 million TPM. These were returned header values, with no quota saturation test.

This verifies overlapping independent chains through the Go adapter on one Sprite. Cross-Sprite ownership, a deliberately incomplete response, and recovery from unavailable predecessors and interrupted tool exchanges remain open. No connector access setting was changed by the probe.

## Simulated recovery

[recovery_probe_test.go](../../../experiments/inv-08/recovery_probe_test.go) exercises the Go request path with an in-process HTTP transport and a temporary synthetic tool receipt. Run it from the repository root:

```sh
go test -v experiments/inv-08/responses_probe.go experiments/inv-08/recovery_probe_test.go
```

Both cases passed. The simulated gateway returned HTTP 404 for an unavailable predecessor in one case and a transport timeout after the tool effect in the other. In each case the original continuation failed, the fixture recovered the durable receipt, and a fresh gateway request succeeded using that receipt as local context. The test asserted one synthetic effect, two requests, and only the designated gateway as a destination. The transport performed no network I/O.

The fixture models the effect and its receipt as one local record. It does not establish crash safety between a separate external effect and persistence, production retry policy, or the exact errors a live gateway returns. Recovery orchestration here is test-only. No live provider requests or infrastructure changes were made.
