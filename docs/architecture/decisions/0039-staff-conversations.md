# ADR-0039 — Staff conversation history and background context

Accepted 27 December 2026 · Amended 27 December 2026 · E3c · ARCH-03–04, AG-03, STAFF-01–02, UX-05

## Transcript

Preserve complete structured conversations in GHQ SQLite for the campaign under [ADR-0005](0005-staff-alerts.md). Record conversation identity, sequence, authenticated origin, simulated time and content. Persist a player message immediately before reasoning. Publish only complete, checked staff replies. Keep intermediate model exchanges outside the transcript.

Include the active conversation in conversational context up to a configurable threshold. Beyond it, supply a concise summary of earlier exchanges and recent messages in full. Retain the originals for search and retrieval. Exclude completed conversations from automatic context. Durable notes, responsibilities and drafts survive independently.

## Concurrent tasks

Give relevant background tasks such as urgency assessment, dispatch review and monitoring a summary of top-level topics and recent messages, including unanswered player messages. Read a consistent snapshot without waiting for an in-progress staff reply. Apply [freshness checks](0004-staff-execution.md) before delivery.

Preserve distinctions between possibilities, intentions, instructions and issued orders. Summaries cannot replace original instructions or confer [executive authority](0007-ghq-delegation.md). Use ordinary working notes for enduring intentions. Avoid a separately synchronized player-intentions document that could lag behind the conversation.

This lets staff assess a report against a proposal the player just raised. Define thresholds, summary refresh and recent-message limits during budget work (E5).
