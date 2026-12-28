# ADR-0051 — Command workspace, conversation and correspondence

Accepted 28 December 2026 · F2a.1–3 · ARCH-09, UX-01–02, UX-05, STAFF-02

## Workspace

Keep the [operational map](0052-operational-map.md) visible during consultation and correspondence review wherever practical so the player can check geography while composing orders. Give the staff conversation prominent, immediate access. Keep [time controls and urgent notices](0053-campaign-controls.md) accessible throughout. Preserve the viewport, selections, conversation and unfinished edits when switching activities. Allow secondary workspaces to expand.

Prototype a map alongside a panel with staff, correspondence and responsibilities tabs. Leave exact layout and navigation to playtesting. Aim for legible, historically inspired typography and surrounding controls. Prioritize usability and delivery over decoration or elaborate period cartography.

## Consultation

Show a continuous transcript with speakers, simulated times, assessment cutoffs, formatted text including lists and tables, a working indicator and complete checked replies. Provide multiline input, explicit conversation termination and replacement, and searchable read-only history. Respect [one active conversation](0005-staff-alerts.md) and [one outstanding message](0042-staff-scheduling.md).

Let players attach visible, removable references to reports, formation assessments or locations when asking staff a question. Preserve the current conversation and any pending request. Staff replies can link to locations, intelligence and evidence, correspondence, drafts, mechanical proposals and map illustrations. GHQ validates structured references against permitted records. The client renders known actions only. Prose cannot create controls or authorize execution.

## Correspondence and authority

Provide searchable received, drafts, outgoing and combined views with correspondent, date and status filters. Preserve immutable originals separately from interpretations. Keep direct composition available independently of staff. Link draft cards to durable GHQ records across conversations.

Use an editable review panel for direct and staff-drafted dispatches. Show exact recipient, contents, parameters, intended hour, withdrawal rights, estimated journey and arrival where available, uncertainty and [feasibility warnings and overrides](0006-correspondence-review.md). Allow discard, direct editing and staff revision. Explicit approval in the panel suffices. Require fresh approval after edits under [ADR-0050](0050-player-recovery.md).

Distinguish drafts, revisable and irrevocable approvals, mechanical dispatch and uncertain acceptance pending reconciliation. Apply [ADR-0002](0002-hourly-decisions.md). Show delivery or failure only through received evidence. An acknowledgment is separate correspondence.

Show original instructions, staff interpretations, assignments, status and deadlines. Allow individual duties to end independently of the [general correspondence grant](0007-ghq-delegation.md). Confirm that grant explicitly in an active conversation, explaining its breadth and persistence. While enabled, keep a visible indicator and immediate revocation control available.
