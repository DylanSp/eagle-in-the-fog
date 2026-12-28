# ADR-0053 — Campaign controls, interruptions and mechanical command

Accepted 28 December 2026 · F2c.1–3 · ARCH-04, ARCH-09–10, UX-05–06, STAFF-03, MVP-04, INV-06

## Playback

Keep date and hour, pause and resume, playback speed, single-hour advance, aggregate processing status, next eligible action hour and resumption blockers accessible. Distinguish advancing, processing, paused, technically suspended and completed campaigns. Hide individual commander progress.

Offer Normal and Fast playback ceilings. Initially reserve Maximum for development and throughput testing under INV-06. It removes pacing waits only. Tune rates and reconsider player access through playtesting.

Advance one hour permits one mechanical hour of progress before automatically pausing. Respect [ordinary barriers and cutoffs](0041-ghq-batches.md), suspension and required decisions. Never resume automatically past an interruption or grant extra intervention rights. This supports deliberate play without changing simulated reaction opportunities.

## Attention and recovery

Provide a unified list of alerts and outstanding decisions. Group related notices where practical. Keep routine items in history and highlight important items without pausing. Urgent alerts pause and display a prominent persistent banner. Preserve the current workspace, conversation, selections, viewport and edits without opening the list automatically. Follow [ADR-0005](0005-staff-alerts.md) for discussion, dismissal and resumption.

Keep mandatory prompts visible and explain what blocks resumption. Allow any mechanically permitted response order. Require explicit resumption after all mandatory decisions are resolved. Explain consequences and available remedies for [staff failures](0009-staff-failure.md), disconnection and technical suspension. Keep diagnostics and operator-only recovery controls outside gameplay.

## Mechanical decisions

Use the same structured controls for direct instructions and [staff proposals](0011-command-authority.md). Let the player inspect, edit, reject or explicitly approve exact requests. Show consequences known to GHQ, applicable windows and revision rights. Require renewed approval after edits.

For HQ movement select named destinations and intermediate waypoints on the map. Preview the route, estimated journey and exact instruction. Explain before issuance that movement orders are immediately irrevocable and require a new instruction to countermand.

Provide a dedicated Left, Centre, Right and reserve view with access to the operational map, correspondence and optional staff advice during pending decisions. Show friendly participants, condition, reserves, reinforcements and permitted round results. Show deployed enemy corps, sectors and permitted baseline attributes. Hide enemy reserves, current condition and uncommitted choices.

Support deployment, redeployment, reserve management and disengagement. Explain permitted constraints and validation failures. Keep deployments revisable until final GHQ submission. Update controls and visibility on handover or departure under ADR-0011. Remote HQ relies on reports. PRE-01 informs precise tactical rules, simultaneous decisions, traffic encounters and other contextual controls.
