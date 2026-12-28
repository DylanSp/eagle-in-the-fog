# ADR-0011 — Participant identity and command authority

Accepted 26 December 2026 · Amended 28 December 2026 · C2 · ARCH-04–05, ARCH-09, AG-04, COM-05, BAT-06, BAT-11, STAFF-02

## Identity and access

Under [ADR-0010](0010-trust-model.md), each organizational command has one participant identity for the campaign. Officer identity, model changes, Sprite replacement and battlefield appointments do not change it.

Use Fly private service grants. [ADR-0027](0027-service-access.md) permits plain HTTP between privately connected Sprites and requires encryption for external and database connections. The harness authenticates with a distinct, randomly generated opaque bearer credential scoped to one participant and campaign. Keep credentials out of model and script access. The adjudicator derives identity from authentication, checks current authority independently on every request and reveals no campaign information on authentication failure. Credentials can be replaced or revoked without changing identity.

## Command and correspondence

Each participant controls its own corps or army headquarters at the strategic layer. Any commander may send correspondence to any other commander on the same side, subject to ordinary journey rules. Operational appointments and revocations exist in correspondence and subjective command records. The adjudicator keeps no appointment registry and grants no additional access or control. Commanders may learn of an appointment at different times or disagree about its meaning.

## Battles

All participating commanders on a side share the same tactical picture, including friendly participating divisions and reserves. Show deployed enemy corps identity, sector and permitted baseline attributes. Hide enemy reserves, current condition and uncommitted decisions. Remote GHQ relies on normal reporting.

Only the current battlefield commander may decide for the side's participating divisions in that battle. This grants no additional strategic permissions. Check command and the applicable decision window on submission under [ADR-0002](0002-hourly-decisions.md). A handover transfers tactical control without changing credentials or undoing committed decisions. An outgoing commander who still participates retains shared visibility. Leaving the battle ends live tactical access while preserving received records.

## GHQ proposals and execution

This supplements [ADR-0007](0007-ghq-delegation.md). The trusted GHQ application holds the sole GHQ credential and identifies the actor from the player session or staff execution context. Check the current correspondence grant at autonomous release, ordering release and revocation unambiguously.

Staff may recommend HQ movements and tactical decisions. GHQ associates the prose with structured requests for player review and editing. Only explicit player approval of the exact requests permits submission. Edits require fresh approval. Neither conversational assent nor delegated correspondence suffices. Respect decision windows and prevent submission of known obsolete proposals. The adjudicator still validates authority and legality.

## Rationale and follow-up

Separating identity from authority avoids credential changes at handover. Shared visibility simplifies reporting without a human umpire. Structured proposals reduce player input while preserving player control.

[ADR-0021](0021-submission-ordering.md) governs release ordering. [ADR-0027](0027-service-access.md) governs credentials and transport. [ADR-0051](0051-command-workspace.md) covers linked proposals and [ADR-0053](0053-campaign-controls.md) defines shared controls for direct and proposed actions. PRE-01 informs participation, succession, round ordering and exact tactical disclosures (BAT-05–06, BAT-08, BAT-11).
