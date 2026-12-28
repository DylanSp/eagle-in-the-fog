# Hack-mas delivery plan

28 December 2026 · F4a–b · PRE-04–06, MVP-01–04

## Scope and priorities

The [game design](../design/game-design-document.md) and accepted ADRs remain the intended game. The playable MVP targets a short campaign with a fixed end and evaluated outcome. The submission can demonstrate one consequential operational decision before campaign completion. Protect logistics because the player needs a real constraint against which to judge staff advice.

| Priority | Submission scope |
|---|---|
| Required | Deployed Sprite participants, restricted Fly OpenAI connector, persistent private knowledge, mechanical adjudication, staff consultation and built-in analysis, intelligence map, correspondence and explicit approvals, autonomous subordinates and opposition, hourly clock, road movement, delayed couriers and reports, logistics and mechanical combat resolution. |
| Strongly preferred | Fatigue and recovery, reconnaissance, proactive alerts, richer staff logistics analysis, courier uncertainty and detailed interactions between extended columns. |
| Lower priority | Detailed tactical combat and personal tactical controls, traffic negotiations, richer morale and supply rules, complete campaign and victory evaluation. |
| Stretch | Generated analytical scripts subject to verified containment, extensive delegation workflows, advanced visualization and polish. |

PRE-01–03 still gate foundational models. Preserve extended column state from the outset. Under PRE-04, consider simpler movement conflicts, passive observation before patrols, reduced courier search and risk rules, and simpler tactical deployment and resolution. These are candidates pending review. Define a mechanical outcome for every reachable situation. If a required decision has no implemented control, constrain the scenario or revisit scope explicitly.

## Submission acceptance

Verify these outcomes in the running build. The short recording need only show the central decision and its consequences.

- A player can consult a persistent chief of staff running on a Sprite using the authorized connector. Staff distinguishes reports from estimates, cites available evidence and explains a consequential supply trade-off.
- The player can review and approve an exact order. A simulated courier carries it to an autonomous commander who interprets it and selects a legal action. An autonomous opponent pursues its own objectives.
- Movement and elapsed time matter. A subsequent report reaches GHQ through legitimate communication and staff updates its assessment without hidden information.
- Supply consumption, resupply and shortage consequences all work. Exercise each in deterministic scenarios, even if the recording shows only part of the cycle.
- Combat resolves mechanically, with simplified rules allowed. Verify resolution independently if the recorded decision ends before combat.
- Preserve authority, isolation, timing, enforced limits, recovery without duplicate actions, deterministic offline replay and restricted deployed inference under [ADR-0015](../architecture/decisions/0015-security-verification.md) and [ADR-0046](../architecture/decisions/0046-agent-evaluation.md). Follow the [verification and human authorization policy](development-strategy.md).

## Showcase and recording

Select a small historical operation during PRE-01 (PRE-06). Target two or three corps per side, constrained roads, alternative routes, supply pressure and possible first-day contact. Begin with forces moving and incomplete intelligence. Use original or authorized materials. Retain an independently authored fictional scenario as a submission fallback.

Record 3–5 minutes of genuine play around one logistics-sensitive decision under [ADR-0001](../architecture/decisions/0001-campaign-pacing.md). A possible sequence follows.

1. Show a corps reporting low supplies while another reports enemy movement toward a crossing.
2. Ask staff to compare concentration and resupply options. Inspect evidence, route estimates and uncertainty on the map.
3. Review and approve a dispatch. Show elapsed time, then the subordinate's response through a legitimate report.
4. Reassess the plan with staff after the situation changes. Briefly explain persistent Sprites, isolation and connector use without revealing secrets or hidden gameplay data.

Edit waiting periods for clarity. Keep the outcome contingent on actual play. Rehearse using the chosen scenario and obtain authorization for each real-model exercise.

## Delivery checkpoints

The [official rules](https://fly.io/hackmas/) and [submission form](https://docs.google.com/forms/d/e/1FAIpQLSfyfa0GMCBakU0rt54H54aFKYaVroS7R0yL96fNtbItREuRxg/viewform) set the deadline at **1 January 2027, 23:59 PST** (2 January, 07:59 UTC). Prepare documentation and recording materials throughout development.

Allow implementation into the final 24 hours. The following offsets are provisional planning targets. Reassess after INV-08 and PRE-01.

| Time left | Target |
|---|---|
| 24 hours | Review the integrated build against acceptance criteria. Cut optional work if required capabilities are at risk. Switch to the fictional scenario if historical preparation jeopardizes rehearsal. |
| 12 hours | Freeze features and stabilize a repeatable demonstration build. |
| 8 hours | Record the demonstration and finish documentation. |
| 4 hours | Check for credentials, private diagnostics and unauthorized assets. Publish the public GitHub repository, public demo and a post tagging @flydotio on X, Bluesky, LinkedIn or Reddit. |
| 2 hours | Submit the three links, connector details, contact information and short agent description. Verify submission and public access. |

Publication and submission require explicit authorization. Preserve private gameplay access. Follow the [investigation contingencies](feasibility-investigations.md) for scripting and cluster creation. Keep Sprite provisioning automated. If the minimum remains at risk, flag the gap for a scope decision.
