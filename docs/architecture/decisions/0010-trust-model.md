# ADR-0010 — Trust model and information boundaries

Accepted 26 December 2026 · C1 · ARCH-05, ARCH-06, ARCH-07, AG-03

## Trust model

The operator launches the single-player application locally with their own Fly and model service credentials. Trust the operator, Fly organization members and anyone with direct administrative access to the adjudicator. Protect campaign data, actions, credentials and service use against unauthorized third parties.

The same person plays through a restricted GHQ interface. Enforce fog of war even for manually constructed gameplay requests and all data delivered to the client. Keep administration and diagnostics separate from play. Deliberate use of administrative access to cheat is outside scope.

Trust application code, including commander harnesses. Treat model outputs, incoming prose and generated scripts as untrusted. Containing hostile scripts is required under [ADR-0008](0008-agent-tools.md). Complete compromise of trusted application runtimes, Sprite operating systems or hosting infrastructure is outside the MVP threat model.

## Participant boundaries

Run the adjudicator in a dedicated Sprite and each autonomous commander and player GHQ in separate persistent Sprites. Only the adjudicator holds authoritative world state. Each participant authenticates with a distinct identity through a restricted network API. The adjudicator independently enforces information access, mechanical authority and action legality on every request.

The player and chief of staff share one GHQ identity. The GHQ application enforces executive permissions under [ADR-0007](0007-ghq-delegation.md). All communication between commands passes through adjudicated gameplay mechanisms, including permitted local conferences.

## Knowledge and delivery

Provide permitted current mechanical state and deliver observations, correspondence and other gameplay events. Retain sufficient disclosure history for reliable redelivery of unacknowledged events, recovery and internal audit. Provide no general historical retrieval API to participants.

Each command maintains its own durable source archive and subjective knowledge. Harnesses may automate preservation and retrieval of original records. Agents interpret evidence and maintain assessments under [ADR-0004](0004-staff-execution.md).

## Rationale and follow-up

Separate environments limit accidental sharing. Independent checks keep fog of war enforceable even when clients bypass the UI. Local archives preserve what commanders learned without silently refreshing old intelligence from world state.

Authentication, authority changes, observation contracts, script isolation, network controls and credential distribution remain open. Specify storage, delivery acknowledgments, recovery, Sprite lifecycle and player connectivity separately.
