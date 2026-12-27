# ADR-0022 — Disclosure history and reliable delivery

Accepted 27 December 2026 · D3d · ARCH-02, ARCH-05, ARCH-07, ARCH-10, AG-03

## Disclosure log

For the campaign duration, retain every substantive gameplay disclosure in an operator-only adjudicator log. Before issuing a response record the participant, participant-local sequence number, simulated time, applicable window, type and exact permitted contents. Include initial intelligence, observations, correspondence, tactical views, mechanical queries, action constraints, validation and correction responses and submission confirmations. Reference the original on retransmission. Exclude handshakes and connectivity checks.

Local sequences hide unrelated activity. The log supports isolation audits and diagnosis without providing participants a [historical query API](0010-trust-model.md).

## Delivery and reconnection

Track durable receipt separately from issuance. Return unacknowledged unsolicited events alongside pending work. The harness archives immutable sources idempotently before acknowledging storage and exposing them for reasoning. Redeliver until acknowledged. Acknowledgment establishes neither understanding nor decision completion. Routine queries require no separate acknowledgment. Issuance alone cannot establish receipt.

After restart authenticate, retrieve outstanding events, permitted current state, decision requirements and own submission and commitment status. Reconcile with private records before resuming. [Notifications](0020-hourly-synchronization.md) are advisory.

[ADR-0025](0025-campaign-backups.md) defers automated archive reconstruction. Respect original receipt and access boundaries. The log cannot recover private beliefs, plans or GHQ authorization.
