# ADR-0012 — Observations, intelligence and participant knowledge

Accepted 26 December 2026 · Amended 28 December 2026 · C3 · ARCH-05, REC-07, REC-09–10, AG-03, AG-05, BAT-11

## Current state and delivered information

Participants may query their own permitted mechanical state at the applicable decision boundary. The adjudicator generates and delivers strategic observations as events, even when a commander skips full reasoning. There is no independent query for current strategic visibility. This preserves fleeting observations and prevents repeated queries from creating reconnaissance opportunities.

Preserve what was revealed at observation time, including permitted source details. Distinguish observation time from receipt time. Later developments cannot change a report in transit or silently correct archived intelligence. Delivery establishes what a correspondent said without certifying its accuracy.

Use independent observation identifiers. Identifiers, metadata, field presence, ordering and geographic precision must disclose only permitted information. Commanders correlate separate observations unless the rules explicitly establish continuity. Later identification does not rewrite earlier records.

## Private knowledge

Under [ADR-0010](0010-trust-model.md), the harness automatically preserves and indexes immutable sources with their provenance. Provide retrieval and storage tools. Agents maintain their own assessments, reconcile contradictions and judge staleness. Support references from assessments to evidence without requiring them. This keeps original evidence available even when commanders disagree about its meaning.

Participants may retain legitimately acquired information throughout the campaign. Expiry ends further disclosures under that entitlement. For example, leaving a battle ends shared tactical updates while preserving earlier observations and results under [ADR-0011](0011-command-authority.md).

[ADR-0038](0038-working-knowledge.md) separates subjective Markdown assessments from structured GHQ map representations. Map edits cannot alter disclosures.

## Initial intelligence

For the MVP, each commander receives complete and accurate friendly starting dispositions and conditions once. The armies have been marching together before play. Ordinary information restrictions apply immediately afterward.

Each side shares a complete and accurate initial list of enemy corps. This gives commanders a common vocabulary without identifying the formation behind any sighting. The list alone reveals no strength, division composition, position, condition or intentions. Scenarios may supplement it with other intelligence and individual briefings or orders.

## Still open

Review sensing, disclosure fields and contact continuity under PRE-01 and REC-01–09. Define organizational intelligence and order-of-battle reports under REC-09–10 and AG-03. [ADR-0052](0052-operational-map.md) covers map presentation and provenance. Detailed schemas, harness automation (AG-03–05) and tactical fields (BAT-11) remain open.
