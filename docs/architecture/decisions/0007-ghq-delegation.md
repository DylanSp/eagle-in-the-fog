# ADR-0007 — GHQ authority and independent correspondence

Accepted 26 December 2026 · Amended 27 December 2026 · B5 · STAFF-02, ARCH-04, ARCH-05, UX-02

## Authority boundary

The adjudicator treats the player and chief of staff as one GHQ participant and enforces GHQ's knowledge and action permissions. The GHQ application enforces who may act for GHQ and preserves authorship and authorization provenance. Operational appointments of subordinate commanders are unaffected.

Staff are advisory by default. They may prepare drafts, but sending requires [individual approval](0006-correspondence-review.md) unless covered by delegated correspondence authority. Only the player can initiate direct mechanical actions such as HQ movement or tactical deployment.

## Grant and revocation

Provide one general permission for independent correspondence. Only an authenticated player using a dedicated confirmation control in an active conversation can grant it. Natural-language assent, incoming messages, background reasoning and scripts cannot grant authority.

The confirmation must state the breadth and duration of the grant. Example wording:

> **Allow independent correspondence?**
>
> The chief of staff may send messages, including operational orders, on your behalf without asking you to approve each one. This permission applies generally across assignments and conversations. It remains active after this conversation ends until you revoke it.

Keep responsibilities inspectable, including the original instructions and staff interpretation. Ending a task or conversation does not revoke general permission. Provide a dedicated revocation control. Check current authority before autonomous release, including for work already underway. Revocation blocks further autonomous releases and respects [irrevocable dispatches](0002-hourly-decisions.md).

GHQ serializes revocation and release locally. Revocation before durable authorized release blocks sending. Release makes the dispatch immediately irrevocable even during a decision pause or before adjudicator acceptance. Later revocation cannot cancel it. Countermand by separate dispatch. Follow [ADR-0021](0021-submission-ordering.md) for retries and definitive failure.

## Trade-off

The player assigns duties in natural language without configuring templates. Staff may compose routine requests and substantive operational orders dynamically. Staff should resist excessive delegation, clarify ambiguity and seek individual approval outside their assignment.

The application enforces the right to send. It cannot guarantee that free-form prose stays within a particular assignment. Granting authority for routine reporting therefore also gives staff the technical ability to send operational orders. ARCH-05 must protect the grant and dispatch interfaces from untrusted content and code.
