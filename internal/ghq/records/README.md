# GHQ private records

Apply `Store.Migrate` to the private GHQ SQLite store before constructing
`records.New(ctx, store)`. Migration GHQ 002 adds the local record tables.
It applies to fresh and metadata-only GHQ stores. Keep phase ownership,
authentication and command wiring with the caller. Close the store through
the existing storage lifecycle.

The caller supplies authenticated actor identity and role, chooses the
campaign's assigned GHQ store and authorizes its local readers and writers.
The repository is for trusted Go code. It is not an API, does not issue
capabilities and does not infer authority from transcript text. Keep it
out of staff tool inventories except through narrow caller-owned wrappers.
Treat record reads and mutation results as private, and project a separate
authorized view for transport. Actor and campaign keys scope player request
replay within this database. They do not turn one store into a multi-tenant
record repository.

## Conversations

Use `StartConversation`, then `SendMessage` with the conversation ID and
caller-supplied simulated hour. Start staff work only after receiving the
`Pending` value or reconciling its recorded result. There is one active
conversation per store and one unanswered pending request in that
conversation. Transcript entries have consecutive per-conversation
sequences and trusted player or staff provenance. `CompleteMessage` accepts
a full checked reply for the exact pending request. `FailMessage` clears
that marker and leaves the unanswered player entry in place.
`TerminateConversation` ends the conversation, clears the marker and permits
immediate replacement. Old staff results cannot modify the transcript.
`Conversation` and `ActiveConversation` return consistent snapshots.
`Conversations` lists local conversation metadata in creation order.

After reopening, read the active snapshot and reconcile any pending player
requests before deciding whether to start work. The repository records
pending status and transcript provenance. It does not store scheduler
attempts or partial reasoning.

## Drafts, assignments and approvals

`CreateDraft` and `EditDraft` accept explicit player requests.
`CreateStaffDraft` and `EditStaffDraft` accept authenticated staff actors.
`Draft` and `Drafts` retrieve the latest records. Drafts are independent
of conversations. `CreateAssignment`, `EditAssignment` and
`EditStaffAssignment` preserve the original instructions.
`Assignment` and `Assignments` retrieve the latest records.
An optional assignment deadline is a caller-supplied campaign-relative hour.

Edits compare the expected revision and advance it by one in the same
transaction. Stale changes return an error matching `ErrConflict` and the
current permitted record. `Conflict[Draft]` and `Conflict[Assignment]`
carry the original conflict snapshot on replay.

`ApproveDraft` accepts explicit player requests. The trusted caller supplies
the reviewed draft revision, simulated approval hour and explicit warning
override. The revision's stored warning requirement and dispatch terms are
read under the transaction. A successful `ApprovalResult` carries
`Approval`. A stale approval returns `Current` with `ErrConflict`
(`Conflict[ApprovalResult]`). The store preserves one approval per draft
revision. `Approval` and `Approvals` read immutable snapshots with actor
provenance, exact content, recipient and reviewed parameters. A later edit
requires separate approval. The strings describing revision rights and
status are supplied by the caller. The repository neither computes rights
nor releases or dispatches correspondence.

## Request replay and recovery

The exact idempotent mutation set is `StartConversation`, `SendMessage`,
`TerminateConversation`, `CreateDraft`, `EditDraft`, `CreateAssignment`,
`EditAssignment` and `ApproveDraft`. Staff operations do not take client
request IDs. Supply a fresh unique ID for each new player decision and
reuse that ID on an uncertain retry. IDs are scoped by campaign and
authenticated player. The stored operation and encoded typed inputs
determine equality. Equality compares string contents without
normalization, integers by value and optional deadlines by presence and
value. Target IDs, expected revisions, simulated hours and explicit
warning overrides participate where applicable. Text is UTF-8.

The transaction checks prior requests before mutable record state.
Committed success and definitive record-level rejections have stable
outcomes. An identical replay returns the original result, including the
first conflict snapshot. Changed input under the same ID returns
`ErrRequestReuse`. Failed transactions publish neither an effect nor an
outcome. A failure during commit returns `ErrCommitUncertain`.
Reconcile using `LookupRequest` with a fresh context, then
`RequestValue[T]` with the original operation, or retry exactly the same
request. The lookup outcome is private repository data. Never expose it as
a wire contract. A later retry must preserve the old operation encoding
when evolving the package.

These records provide the persistence boundary for ADR-0021, ADR-0024,
ADR-0039, ADR-0042 and ADR-0050. Authentication, coordinated restart,
eligibility and cutoffs, dispatch and release, withdrawals and final
submission still belong to the later integration.
