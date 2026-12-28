# ADR-0052 — Operational map, intelligence and analytical overlays

Accepted 28 December 2026 · F2b.1–3 · ARCH-09, UX-03–04, GEO-01–03, REC-09

## Geography and inspection

Use a schematic map with roads, named waypoints, settlements, crossings, relevant terrain, distances, scale and orientation. Hide the optional hex grid by default. Retain provisional shared static geography under GEO-03. Support pan, zoom, location search and selection for evidence inspection and [staff consultation](0051-command-workspace.md). Let the player measure road distances and inspect routes between named locations independently using the same [permitted calculations](0013-mechanical-validation.md) as staff.

## Headquarters' picture

Default to the staff's current assessment alongside protected GHQ mechanical information. Distinguish direct observations, reports, estimates and hypotheses. Keep original sources independently accessible so the player can challenge staff conclusions. Show reported and estimated positions together where useful. Preserve contradictory evidence and show material unresolved alternatives.

Show applicable observation or reported time, receipt time separately where available, source, qualitative uncertainty and supporting evidence where available. Age intelligence visually from the time it describes. Avoid implying precision when that time or location is unknown. Permit approximate areas and filtering of older intelligence. Persistent markers remain until revised or retired. Preserve [original disclosures](0012-participant-knowledge.md).

## Formations

Show own HQ's permitted current position and activity. Default to corps-level detail, with division information where relevant and supported. Keep unidentified contacts anonymous. Distinguish known intended routes from movement. Issuing an order cannot move a marker.

For friendly marching formations, show estimated extended columns along believed routes when evidence suffices. Use known dispositions, reported movement, known composition and explicit assumptions. Show concentrated formations as markers or approximate areas. Do not infer an entire column from a leading division alone.

Show enemy sightings and assessed positions without estimating column extent from sightings. Show extent when explicitly supported by evidence. Staff may illustrate a hypothetical enemy column during requested analysis. Avoid automatic extrapolation of positions or uncertainty areas from assumed speeds.

## Illustrations

Keep [temporary illustrations](0038-working-knowledge.md) separate from persistent intelligence, including friendly column estimates. Clear conversation illustrations by default when the conversation ends. Require bounded simulated-time expiry outside conversations, including investigation and background illustrations. Support replacement, individual dismissal and clearing all temporary illustrations without affecting intelligence. Player annotations remain deferred (DEF-08).

PRE-01 informs geometry and available evidence. Defer symbols, estimation algorithms, visual aging thresholds and exact expiry values to specification and testing.
