# ADR-0050 — Player requests, hourly cutoff and recovery

Accepted 28 December 2026 · F1c.1–3 · ARCH-02, ARCH-04, ARCH-07, ARCH-09–10, INV-04, MVP-02

## Ordering and approvals

Before opening each hour the adjudicator requests closure of ordinary GHQ input for that campaign and hour. GHQ serializes closure with player actions, durably records the cutoff and acknowledges it. Only then may the adjudicator open the window and release disclosures under [ADR-0020](0020-hourly-synchronization.md). Reconcile interrupted closure for the same hour idempotently. A missing acknowledgment blocks opening. Recovery must preserve a recorded cutoff.

This adds a round trip so delayed wake notifications cannot extend eligibility. Once ordinary input closes, new ordinary actions target the following hour. Preserve [decision pause rights](0002-hourly-decisions.md) and order eligible revisions and withdrawals against [final GHQ submission](0041-ghq-batches.md). GHQ determines eligibility and withdrawal rights from this ordering, independent of browser clocks or displayed time. Report actual eligibility and apply [rollover rules](0021-submission-ordering.md) without changing approved contents.

Require the expected artifact revision on approval or modification. Reject stale edits and approvals. Preserve exact [correspondence review](0006-correspondence-review.md) and [mechanical approval](0011-command-authority.md) requirements.

## Reliable requests

Extend ADR-0021 to browser mutations. Generate a unique client request ID before sending. GHQ scopes it to the campaign and authenticated player, recording the request and result transactionally with its effects in [private SQLite](0024-participant-storage.md). An identical retry returns the recorded result. Reject changed contents under the same ID. Reconcile uncertain acceptance by status or identical retry before allowing another submission. Refreshing cannot cancel pending work or authorize an edit.

## Control and presence

Allow one controlling tab per campaign. GHQ enforces control separately from [session authentication](0049-player-api.md). Use a tab-scoped identifier to restore control on refresh. Offer explicit takeover to a second tab. Invalidate previous control on takeover and show the displaced tab a superseded notice. A shared cookie alone cannot establish control.

Track the controlling player's presence through long polling and authenticated activity. Configure timeouts and connection checks to detect loss. After a provisional 30 seconds disconnected, automatically pause using manual pause semantics. Brief refreshes should be transparent. Urgent alerts and mandatory decisions still pause immediately. Staff work may continue. Preserve separate [launcher heartbeat](0025-campaign-backups.md) and technical suspension rules.

On reconnection fetch a fresh permitted view and reconcile outstanding operations before enabling affected controls. Require explicit resumption after an automatic pause. Never clear technical suspensions through reconnection.

## Persistence and verification

GHQ retains conversations, submitted messages, pending staff work, completed drafts and proposals, approvals, releases and outstanding decisions. Use campaign-scoped browser session storage for unfinished text and edits, pending request IDs, tab identity and presentation preferences. Clear these on session end. Keep cached gameplay records in memory only.

Test both sides of each cutoff, lost acknowledgments, restart after closure, stale approvals, refresh during inference, takeover and reconnection before and after the grace period. Verify that no operation executes twice or restores expired rights.
