# ADR-0038 — Working knowledge and GHQ map records

Accepted 27 December 2026 · Amended 28 December 2026 · E3b · AG-03–05, STAFF-01–02, STAFF-04, UX-03–04

## Private knowledge

Refine [game design §10.2](../../design/game-design-document.md#102-persistent-private-knowledge) using [ADR-0024](0024-participant-storage.md). Structure records where the application needs to process them.

- Protect mechanical state disclosures, observation and patrol records, outcomes and original correspondence with their metadata. Preserve conflicting evidence.
- Agents maintain subjective interpretations of orders and objectives, operational appointments, formation assessments, logistics estimates, plans and hypotheses in Markdown. No common structured belief schema is required.
- Keep scheduled reviews, reporting obligations and staff assignments structured for scheduling. Preserve original instructions and authorization separately. Recording an interpreted duty cannot grant authority.

Provide scoped SQLite queries, source lookup by identifier, full-text search over correspondence and documents, and tools to list, read, write and delete working documents by logical path. Defer embeddings and external retrieval until a demonstrated need. This keeps interpretation flexible and retrieval local.

## GHQ operational map

The harness supplies permitted mechanical map information, including own HQ position and direct observations. Staff maintain dedicated structured formation markers and semi-structured annotations for the player. Keep identity where known, reported location, time, activity, source and uncertainty distinguishable from estimates. A report of two divisions need not establish their corps identity.

Use points, lines or arrows, routes, areas and labels with flexible explanatory text. Distinguish reported, estimated and hypothetical information. Support relevant simulated times, evidence references, expiry and links to conversations or investigations as applicable. Permit qualitative uncertainty without mandatory numeric confidence.

Staff may revise or remove their representations while original evidence and mechanical data remain protected. Preserve ongoing intelligence across conversations. Clear conversation-specific illustrations by default when the conversation ends. Allow dismissal, replacement and expiry of temporary overlays. Apply revision checks to concurrent edits.

This gives the UI renderable data without imposing a map database on every commander. [ADR-0052](0052-operational-map.md) defines presentation, persistent markers and bounded simulated expiry outside conversations. Detailed schemas and attribution remain open.
