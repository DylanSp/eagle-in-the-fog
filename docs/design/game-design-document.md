# Napoleonic Campaign & Chief of Staff
## Game Design Document

**Version:** 0.1 — high-level design baseline  
**Date:** 24 December 2026  
**Project:** Fly.io Hack-mas 2026  
**Status:** Agreed concept and scope; detailed mechanics and technical architecture pending  
**Companion:** [Open Decisions Register](open-decisions-register.md)

> The project is an original, automated operational wargame inspired by Flight of the Eagle (FotE) and Cataphracts, with independently authored implementation and interface. The reference rules inform its mechanics; this is not a claim of a faithful digital reproduction or an assertion of adaptation rights. This document records decisions from the brainstorming discussion, not a complete rules transcription.

## 1. Vision

The player commands a Napoleonic-era army in a short operational campaign. They issue intent and orders to independently operating corps commanders, managed by LLM-powered agents, while an opposing army pursues its own objectives. A conventional mechanical simulation adjudicates the campaign; it is not an LLM referee.

The player's personal chief of staff is a persistent agent that helps interpret fragmentary intelligence, manage correspondence, assess plans and logistics, and advise the player. The player must make decisions based on what their headquarters actually knows, not on an automatically shared, omniscient view of the army.

The primary gameplay is the challenge of coordinating an army through imperfect information, unreliable communication, geographic and logistical constraints, and autonomous subordinates. Battles are consequential but are only one component of the wider campaign.

### 1.1 Hackathon goals

- Deliver a playable single-human campaign against and alongside autonomous commanders.
- Showcase a genuinely useful **personal agent**, not merely AI-controlled opponents or a chat wrapper.
- Use Fly Sprites meaningfully: private persistent environments for commanders, persistent knowledge and tooling, and isolated execution of agent activities.
- Integrate at least one eligible Fly connector in a substantive workflow. Jev is a candidate for decision filtering; exact connector choices have not been finalized.
- Keep the adjudicator mechanistic, reproducible where practical, and independent of the LLMs' subjective judgments.
- Deliver a compelling demonstration within a one-week development window.

### 1.2 Design pillars

1. **Command is not control.** An army commander sets intent; subordinate commanders independently interpret and execute it.
2. **Information is local, incomplete and time-dependent.** Even friendly formations' current locations and conditions may be unknown.
3. **Communication is gameplay.** Orders, reconnaissance and reports travel through the simulated world. The absence of a reply is ambiguous.
4. **Complexity in the world, precision in the rules.** Explicit mechanical actions and rules resolve ambiguous situations without discretionary engine adjudication.
5. **The chief of staff is an advisor, not a replacement player.** It should reduce cognitive and administrative workload while preserving consequential player choices.
6. **Operational planning matters.** Extended formations, road traffic, fatigue, supply, limited reconnaissance and the timing of reinforcements create interdependent constraints.

### 1.3 Non-goals for the initial project

No grand-strategy economic simulation, detailed free-maneuver tactical battlefield, general-purpose AI umpire, long-term recruitment or hospital system, construction of new supply depots, independent supply train units, hypothetical campaign simulation by the chief of staff, conversation threads, or player-created map annotations. These exclusions do not preclude future expansion.

## 2. Scope and player role

- Two opposing armies in a scenario-based campaign of approximately 7–14 simulated days.
- One human player, envisioned as one side's army commander for the initial showcase.
- All other commander roles are autonomous LLM agents; this includes the opposing army commander and both armies' corps commanders.
- The personal chief of staff works alongside the player within their army headquarters.
- A scenario establishes the map, initial order of battle, initial permitted knowledge, starting resources and strategic briefing.
- The showcase should be an appropriately small historical campaign, chosen after reviewing simpler FotE scenarios. Independently authored fictional scenarios will support development and testing. Any actual reference scenario or asset reuse must be authorized; historical facts and independently authored maps and scenarios provide an alternative.
- A fixed scenario end time determines the campaign outcome.

### 2.1 Typical play loop

1. Review the operational map and incoming reports, or ask the chief of staff for a current assessment.
2. Decide priorities and consult the chief of staff on possible courses of action.
3. Approve, revise or send orders and requests to subordinate commanders.
4. Let simulated time progress. Previously issued orders remain active; autonomous commanders evaluate developments.
5. Receive incomplete and potentially outdated reports, adjust assumptions and decide whether new action is needed.
6. Respond to urgent interruptions or required mechanical decisions, including battles personally commanded.
7. Continue until the campaign ends and its result is evaluated.

## 3. Command hierarchy and information boundaries

### 3.1 Entities and authority

| Entity | Role |
|---|---|
| Army | Side, overall objectives and collection of corps |
| Army commander | Sets strategy and issues subordinate orders; commands army headquarters |
| Army headquarters | Independently movable physical formation representing commander, staff and supporting logistics |
| Corps commander | Controls their corps; interprets higher orders; manages movement, rest, reconnaissance, supply and local decisions |
| Corps | Primary operational formation; ordered collection of divisions |
| Division | Base tactical combat unit with its own fighting condition |
| Cavalry patrol | Lightweight mechanically controlled reconnaissance entity dispatched by a corps |
| Courier journey | Mechanical representation of a dispatch traveling toward a recipient |
| Chief of staff | Personal agent sharing the player headquarters' information and acting within delegated authority |

The three authority types are deliberately distinct:

- **Organizational authority:** mechanically enforced ownership and control of a commander's own formation.
- **Operational authority:** higher commanders' natural-language orders and delegated coordination of multiple corps. The engine does not enforce obedience or dynamically rewrite ownership.
- **Battlefield authority:** temporary, mechanically enforced control of participating divisions by the unified commander of a side in a battle.

An army commander may issue natural-language orders appointing a corps commander as overall coordinator of an operation or area, including several nearby engagements. Appointments and revocations are transmitted normally. Recipients may not receive them simultaneously, understand them identically, or acknowledge them immediately.

### 3.2 Order types

**Command orders and correspondence** are natural-language messages between commanders. They convey objectives, intentions, constraints, interpretations, requests and reporting requirements.

**Mechanical actions** are structured, validated requests to the adjudicator, such as a waypoint-based march, a patrol deployment, a headquarters movement, or a tactical deployment.

The receiving commander decides how to translate a superior's instructions into mechanical actions. The engine validates authorization and game legality, not interpretation or obedience.

### 3.3 Commander locations

- A corps commander is attached to their corps at a fixed, mechanically derived position rather than being a separately movable officer.
- Army headquarters is a separately movable formation representing an entire headquarters organization, not a lone mounted commander.
- Headquarters location matters to communication delays, local intelligence and physical presence at battles.
- Exact location offsets, HQ movement properties, logistics and vulnerability remain to be specified.

### 3.4 Absolute rule: no omniscient participants

The adjudicator alone holds the canonical world state. Each headquarters has access only to its permitted observations, information about its own formation, and received messages. Tactical authority grants appropriate access to participating friendly divisions, not the entire army.

The army commander does not automatically receive live subordinate positions, status, intelligence or battle progress. Corps commanders may have substantially different beliefs about the same world. The player and chief of staff share the information available to their headquarters; neither has hidden-state privileges.

## 4. Campaign simulation

### 4.1 Time

The player experiences **accelerated continuous time**, with configurable playback speed and manual pause/resume. Mechanical time advances in a single fixed **one-hour tick** for all game subsystems. Multi-hour activities and deliveries occur on this common clock.

The mechanical engine advances only after the decision window for the preceding state has been completed. Wall-clock inference latency must not create an in-game disadvantage. Ordinary conversations and routine updates do not themselves pause time; the player, urgent chief-of-staff alerts and mandatory human decisions can pause it.

In addition to ordinary hourly processing:

- A **midnight phase** handles daily status bookkeeping and applicable allowance resets.
- A **pre-battle phase** computes fatigue and other required status adjustments immediately before combat.
- A **two-hour combat round** integrates with hourly campaign processing; multiple battles can proceed concurrently, while ordinary movement, patrols and communications continue.

The precise tick phase ordering, synchronization protocol and treatment of interactions within a tick are pending the detailed simulation and architecture specifications. Mechanical randomness is permitted; reproducible seeded random outcomes are the preferred implementation.

### 4.2 Geography and routes

- The world is represented by a hex grid; the working scale is 2–3 km per hex step, subject to rules review and playtesting.
- A road network is a graph embedded in that grid. Strategic movement is road-bound.
- All roads are mechanically equivalent; no road-quality classes or speed modifiers.
- Geographic features and terrain may still be relevant to observation, logistics and battle modifiers.
- Only designated named locations (towns, crossroads, crossings or other useful landmarks) are valid command destinations and waypoints. Commanders need not know or specify arbitrary internal hex coordinates.
- The engine resolves a sequence of waypoints to a shortest road route, with deterministic tie-breaking and without using hidden formation information.
- Formation positions may be between named locations and between hex centers. Halting due to fatigue, a blocked road or contact is not restricted to waypoints.

The mechanical map is more precise than the commander's command vocabulary. A shared static geographic map is the provisional initial approach; per-commander geographic knowledge is deferred.

### 4.3 Formations and movement

The corps is the normal independently maneuverable operational formation. Divisions are not ordinarily independent operational units. FotE-style limited splitting/detachments were discussed early, but the later corps-cohesion decision rules out general independent division movement; exact permitted exceptions remain open.

**Semi-spatial marching columns** are the foundational movement representation:

- One ordered list of constituent divisions defines the marching order.
- The formation has a route, head position along that route and an extended column length.
- Division positions and occupied road intervals are derived from the head position, route history, division lengths and ordering, rather than individually pathfinding each division.
- The route history must be retained while trailing divisions occupy it.
- A common movement rate applies to the column rather than independently simulating each division's speed.
- A 15–30 km corps column is a motivating scale example, not a fixed rule for every corps.

The corps' spatial extent affects road availability, passive observations and the staggered arrival of divisions into battles. A stationary road column does not simply collapse into one hex without reorganization.

### 4.4 Formations, posture and reorganization

| Formation or condition | Behavior |
|---|---|
| Road formation | Extended column; normal strategic movement along roads |
| Combat formation | Divisions concentrated around an assembly area; no normal strategic marching |
| Reorganizing | Time-consuming transition between road and combat formations |
| Resting | Retained activity governed by morale/fatigue rules |
| Routing | Retained condition governed by combat and recovery rules |

A commander may prepare a corps for combat. The engine determines the concentration geometry; the commander does not individually move divisions across country. Converting to or from combat formation requires time. A road-formation division that becomes available for battle fights without an additional formation-effectiveness penalty; disadvantage comes from the spatial dispersion of its corps.

Exact assembly geometry, transition timing, treatment of broken formations and interruptions are pending. It is useful to model activity, formation and condition as separate concepts, but the final state schema belongs to the engine specification.

### 4.5 Road conflicts

Free overlapping marching columns are not allowed as the default: that would permit ahistorical bunching. Use a predominantly exclusive-occupancy model with controlled exceptions and discrete resolutions for friendly traffic conflicts.

- A following corps is constrained by the rear of a leading friendly column.
- Merging, overtaking and opposing friendly traffic should create potentially meaningful coordination problems.
- Friendly columns may pass using a mechanically defined exception and time penalty.
- Commanders meeting locally may communicate directly and negotiate among a finite set of valid mechanical options, such as yielding priority, passing, overtaking or rerouting.
- Direct consultation is subject to an initial locating delay; subsequent exchanges need not incur ordinary courier delays.
- Hostile contact is handled by encounter and combat mechanics rather than friendly traffic negotiations.

The precise movement algorithm, time penalties, arbitration, timeouts, and multi-column or cyclic conflicts remain open. Physical occupancy may be derived from the existing column representation, not duplicated unnecessarily.

## 5. Communication

### 5.1 Ordinary dispatches

Natural-language dispatches are sent between commanders: operational orders, reports, acknowledgments, requests, appointments and other correspondence. They are mechanically carried by courier journeys, not direct inter-agent calls.

A journey initially targets the recipient's **believed** location, using its sender's information rather than authoritative recipient coordinates. It has an origin, recipient, contents, route, dispatch time and journey progress/expected timing.

### 5.2 Hybrid journeys and formation traces

Couriers are lightweight route-based journeys with derived locations, not LLM agents or fully managed formations.

Formations generate traces of their passage through the road network. A courier automatically obtains usable traces and follows them to locate a moving recipient, without an explicit search action. Traces represent locally discoverable evidence of past passage rather than a live tracking feed.

The adopted fallback is **wait, then return**:

1. Travel toward the believed destination and automatically follow relevant traces.
2. Deliver if the intended recipient is located.
3. If the destination is reached without recipient or further leads, wait for a limited time and acquire new leads if available.
4. If unsuccessful, return with a failed-delivery report, subject to the normal journey risks.

A journey may be delayed, lost or intercepted. If intercepted, the enemy may obtain its contents according to future detailed rules. Both outbound and return journeys are subject to uncertainty.

### 5.3 What a sender knows

Dispatching an order does not establish successful delivery. No omniscient status or failure notification is given to its sender. Acknowledgments and failed-delivery reports must themselves travel through the ordinary system.

A sender may estimate that a message is overdue, but cannot know whether it was delayed, lost, intercepted, not acknowledged, or ignored simply from elapsed time.

### 5.4 Direct conferences and reporting

Physically proximate friendly commanders can consult directly after an initial locating delay, including at traffic encounters. Exact proximity and conference limits are deferred. Natural-language agreement can inform structured mechanical actions.

All reporting to army HQ is deliberate agent/player communication, **not automatic engine reporting**. Army commanders may issue natural-language standing reporting orders (e.g., periodic situation reports or notification of developments); subordinate agents interpret these alongside other objectives. The chief of staff may track requests and missing reports without knowing why a report is absent.

## 6. Reconnaissance and intelligence

The system separates sensing, report content, transmission, and the recipient's subjective assessment. The engine generates only the observations a commander is entitled to receive.

### 6.1 Sources of intelligence

| Source | Design |
|---|---|
| Passive observation | Automatic local sensing around the corps' constituent units, or around army headquarters |
| Sound of distant battles | Automatic clues about artillery direction and intensity, less precise at greater distance |
| Cavalry patrols | Explicit corps-level reconnaissance missions with risk and limited availability |
| Correspondence | Reports and intelligence deliberately shared by other commanders |
| Tactical battle observations | Permitted local visibility into enemy deployments during battle |

Passive coverage follows the reference distinction between formations with and without cavalry. User-supplied starting reference values are 5 km with cavalry and 1 km without, and a 30 km artillery hearing range with better intensity estimates at closer distances. These values are inputs to the adaptation, not independently verified or final implementation settings. Exact geometry and handling of simultaneous sensing are deferred to rules review.

Army headquarters cannot dispatch its own cavalry patrols. It must request reconnaissance through subordinate commanders and rely on local passive sensing, battle-related observations and received messages.

### 6.2 Cavalry patrols

- Corps commanders deliberately allocate patrols; there are no automatic active patrol missions.
- Patrols are persistent, lightweight spatial entities moving on the road network under mechanical orders, without independent LLM agents.
- Patrol reports travel to the parent corps HQ separately, faster than the patrol itself. The user-provided reference speeds are 5 km/h for patrols and 10 km/h for their reports.
- Deployment is limited per day based on suitable cavalry composition. The exact allocation formula and any concurrent-capacity limit are pending.
- Opposing patrols impede one another, while a patrol encountering a regular enemy unit does not hold up that unit. An advancing enemy formation can force it back.
- Both sides acquire encounter information subject to applicable rules. A patrol can be lost during an encounter.
- The user-provided reference reconnaissance distribution is the intended starting point: a chance of no report/patrol loss, successively richer information about presence and location, movement direction, formation size and, at the highest quality, additional composition details rather than automatically knowing the full enemy order of battle. The intended adaptation uses a 2d6 outcome: 2–5 no report (patrol loss presumed, to verify); 6–9 presence/location; 10 additionally movement direction; 11 additionally approximate formation size in corps; 12 additionally composition detail (exact fields deferred). These are the supplied design inputs, not a complete reproduction of the reference rules.
- Repeated contact should be distinguished from newly established contact; exact reporting frequency and risks are deferred.
- Reusing courier-like report journeys is the preferred proposal; exact loss and report delivery interactions require specification.

### 6.3 Observation records

An observation should be a snapshot of what was sensed, with a source, time observed, time received (if transmitted), location or geographic description, and only the fields actually revealed. Later events must not silently change an in-transit report's content. Structured source records and natural-language renderings are compatible.

The system must not leak hidden fields through schemas, logs, errors, pathfinding, estimated routes or metadata. An unknown detail should actually be absent or explicitly unknown.

## 7. Campaign endurance

### 7.1 Fatigue, morale, resting and routing

Retain the reference game's detailed morale and fatigue principles, including ordinary and forced marches, resting and recovery, division condition and applicable effects on combat. Use midnight and pre-battle phases in accordance with the rules review.

The engine should record sufficient activity history to calculate these updates without accidental double-counting. Exact fatigue functions, morale adjustments, resting rules and routing/recovery transitions are not yet specified.

### 7.2 Logistics

Logistics should remain sufficiently rich to create actual operational constraints and administrative work for commanders and the chief of staff.

- Corps carry finite, tracked supplies.
- Supply trains are abstracted into the corps; they are not separately moving units.
- Retain relevant short-campaign supply consumption, resupply, shortages and existing-depot mechanics, as appropriate after rules review.
- Simplify rules whose implementation complexity outweighs their relevance to a 7–14 day campaign.
- Exclude new depot construction, long-term hospital management, months-long wounded recovery, recruitment and strategic production.

A corps commander can inspect their own logistical state. Army headquarters learns subordinate logistical conditions from reports, not automatically updated inventories. The chief of staff may forecast shortages based on available information and identify where its estimates are uncertain.

## 8. Combat and integration with the campaign

The planned tactical subsystem is an abstract sector battle, guided by the reference standard combat approach and integrated into the operational simulation. It does not create a separate free-movement tactical map.

### 8.1 Contact and battle zones

The provisional trigger is opposing formations' divisions occupying the same or adjacent campaign hexes, including contacts during movement that would otherwise be missed between hourly snapshots.

A battle has a fixed central hex and a proposed participation zone consisting of that hex and its six neighbors. This approximates the reference game's kilometer-scale battle area and is subject to tuning once hex scale is settled. Opposing formations on separate, nearby roads can come into contact.

Multiple battles can occur simultaneously in relatively close proximity. Guidelines for later specification:

- Each division can participate in at most one battle at a time.
- Existing battle zones have fixed centers and do not grow indefinitely with reinforcements.
- Engagements do not automatically merge solely because zones overlap.
- Participation in an existing battle does not allow the same division to trigger a second battle.
- Overlap eligibility, initial center selection and conflicts are still unresolved.

### 8.2 Tactical model and progression

- Divisions are the base units of combat, each carrying its fighting condition, parent corps and composition.
- Each side has Left, Center, Right and an off-sector reserve. Opposing sectors are paired for resolution.
- Commanders choose initial deployment and subsequent redeployments; they may leave sectors empty.
- Combat rounds last two simulated hours, with combat resolution followed by redeployment.
- Sector outcomes use mechanically calculated, dice-based effects and morale changes. Broken divisions leave the battle; reserves may enter according to the applicable rules.
- The commander can elect to disengage; the reference rules provide for a final round, battle termination, post-battle losses and possible pursuit.
- The full combat formulas, terrain modifiers, pursuit and casualty rules require explicit rules review and independent implementation design.

### 8.3 Initial deployment and refusal

The system represents willingness to engage through deployment choices instead of a separate arbitrary evasion action:

- Both sides deploy at least one division: combat begins.
- One side deploys and the other keeps all divisions out: the non-deploying side loses and pursuit rules apply.
- Neither side deploys: no combat round begins; a mutually obstructing standoff persists.

Initial decisions should be collected without revealing an opponent's uncommitted selection (proposed). How a standoff is resolved later remains open.

### 8.4 Command and reinforcement

Each side has one battlefield commander, temporarily authorized to control all its participating divisions.

1. The army commander takes priority if physically present.
2. Otherwise the first corps commander present is selected.
3. If several corps commanders are simultaneously present when the battle begins, select one randomly.
4. Later-arriving corps commanders do not supersede the incumbent.
5. The army commander may take command at the next tactical round boundary when arriving, not during a round.

Authority returns to the ordinary organizational structure after the battle. Exact succession on departure or absence of all eligible commanders is deferred.

A corps joining or beginning battle remains operationally coherent. Trailing divisions automatically advance toward the battle; upon entering its participation zone they join the side's reserve, where the unified commander can decide whether to deploy them. They are not independently redirected to other strategic objectives.

Retain the concept of **corps integrity**: deployments must respect the presence and adjacency of units from the same corps; a previously uncommitted corps may establish its initial position. Treating this as a deployment validation rule rather than prohibiting fragmentation caused by enemy action is the preferred interpretation, to be confirmed during detailed rules review. No geographic umpire judgment automatically assigns an arriving corps to a particular tactical sector; geography determines eligibility, not sector placement.

### 8.5 Tactical visibility and ongoing communications

The battlefield commander can inspect friendly participating divisions and reserve. Enemy deployed formations are identifiable by corps, with their sector and baseline attributes visible; exact current condition (including combat effectives, morale and fatigue) and enemy reserves remain hidden. No separate tactical reconnaissance subsystem is required.

Remote army headquarters does not receive live battle state simply by commanding the army. Local commanders may communicate during combat every simulated hour under ordinary dispatch and conference rules, including requests for reinforcement, updates on battle progress and coordination with nearby engagements.

The player's army commander may personally command one battle while an appointed operational commander coordinates other nearby battles through reports and natural-language orders. Organizational, operational and battlefield command remain distinct.

## 9. Campaign objectives and outcome

For the MVP, evaluate army condition at a fixed scenario end time, without requiring a territorial control subsystem.

Let an army's functional fraction be:

    number of its starting divisions that remain functional
    ---------------------------------------------------------
                      number of starting divisions

A functional division is one not broken or destroyed, subject to precise eligibility and recovery rules. Compare the two fractions to determine a win, loss or draw. A configurable difference threshold is the proposed way to represent a draw, including mutually costly or inconclusive campaigns; the threshold and precise eligibility are undecided.

Each army commander also receives a scenario-specific natural-language strategic briefing, potentially including geographic or other objectives. These guide decisions even when they are not mechanically scored. More sophisticated territorial and asymmetric victory conditions are deferred.

## 10. Commander agents

### 10.1 Execution and behavior

Every commander agent is invoked each simulated hour. An invocation need not call a full reasoning model: rules and/or a compact decision model such as Jev may determine that existing activities should continue.

Required tactical/traffic decisions can bypass the inexpensive decision filter. Incoming intelligence, correspondence, reporting obligations, changed circumstances and reconsideration of plans may trigger further reasoning.

All required decisions are coordinated with the mechanical tick so that wall-clock inference speed does not affect simulated reaction time. The orchestration protocol, handling of unavailable agents and integration of interactive player actions require separate architecture design.

Default behavior is **mission command**: agents are expected to act toward their assigned objectives, adapting to local circumstances. Prompts, rather than mechanical rules about loyalty/obedience, guide behavior. Prompts should be adjustable through testing. Command authority does not confer direct remote control over other agents' formations.

### 10.2 Persistent private knowledge

All agents have persistent, isolated storage. Use a hybrid knowledge system with a standardized minimum and freedom to add agent-defined structures.

| Record category | Approach |
|---|---|
| Incoming and outgoing correspondence | Original content, timestamps, metadata; append-only source records |
| Engine observations and patrol reports | Append-only source records |
| Formation intelligence | Mutable assessments of identified or unidentified formations; source references, reported time, uncertainty |
| Orders and objectives | Immutable original instructions with agent-managed interpretations in Markdown under [ADR-0038](../architecture/decisions/0038-working-knowledge.md) |
| Communication tracking | Dispatches, expected replies, acknowledgments and reporting obligations inferred from received information |
| Command relationships | Subjective understanding of current appointments and authority |
| Logistical estimates | Report-derived estimates and provenance |
| Plans and intentions | Free-form agent-managed notes, not a mandatory schema |
| Hypotheses and analysis | Free-form notes and additional agent-defined records/tools |

Source records are distinct from interpreted beliefs; incompatible reports can coexist. Agents must not automatically obtain corrections from the authoritative world state. They can maintain their own estimation strategies and additional files.

[ADR-0024](../architecture/decisions/0024-participant-storage.md) specifies private SQLite storage, including Markdown documents. [ADR-0038](../architecture/decisions/0038-working-knowledge.md) defines structured GHQ map records.

## 11. Personal chief of staff

### 11.1 Purpose and authority

**Advisory by default; executive by delegation.**

The chief of staff shares all information available to army headquarters with the player, including correspondence and player-issued orders. It does not need its own in-world courier connection to the player.

Its primary responsibilities:

- Organize information and produce briefings from received reports.
- Maintain an evolving intelligence picture and identify conflicts, uncertainties and gaps.
- Track orders, acknowledgments, reporting obligations and command relationships.
- Evaluate plans, estimate marching and communication times, forecast logistics, and identify important developments.
- Challenge assumptions and recommend alternative courses of action.
- Draft or revise natural-language dispatches based on player intent.
- Maintain and annotate the operational map as appropriate.

The player may delegate limited ongoing responsibilities using natural language, such as routine reporting requests. The chief of staff's prompt should resist excessive delegation of consequential player choices. Mechanical dispatches and other executive actions must respect approved or delegated authority and use the normal action interface.

### 11.2 Proactive alerts

The chief of staff processes updates proactively as well as interacting conversationally. It can produce routine information, prominent non-interrupting alerts, and urgent alerts that pause the campaign for human attention. The prioritization policy is guided by agent reasoning and prompts, not a rigid list of all emergencies. Mechanical decisions requiring the player also pause independently.

### 11.3 Analytical tools

Provide curated tools for public map/route queries, correspondence and intelligence retrieval, projected movement and logistics, and visual map annotations where useful. Permit the chief of staff to write and execute its own reusable analysis scripts within its persistent Sprite workspace.

All tools operate only on information available to headquarters. Scripts must not access global hidden state or bypass action authorization. Full hypothetical campaign simulation is not in the MVP.

## 12. Player experience

### 12.1 Hybrid interface

The initial interface centers on both:

- A prominent conversation with the chief of staff.
- A persistent operational map of headquarters' knowledge.

Also provide access to original correspondence, drafts and dispatched orders, notifications, campaign time and speed controls, and contextual mechanical interfaces for headquarters movement and tactical command.

### 12.2 Command workflow

The default, prominent workflow is chief-of-staff mediation: state intent conversationally, discuss assumptions and recommendations, review proposed correspondence, then approve or revise it. Approved messages enter the normal simulated communication system.

The player can also write and send orders or correspondence directly without asking the agent to mediate. The chief of staff sees those actions via shared headquarters knowledge. Distinguish a player's intention, a draft and a dispatch that has actually been sent.

### 12.3 Time and conversation lifecycle

- Routine conversations, updates and dispatch drafting do not automatically pause the campaign.
- The player can pause it manually.
- An urgent alert pauses the simulation and is clearly displayed without replacing, cancelling or interrupting the current conversation.
- The player can finish/end the existing conversation and begin a new one about the urgent issue, including via the notification.
- One active conversation at a time; no concurrent conversation-thread feature.
- Completed conversations are retained as history, and the chief of staff retains its durable knowledge across conversation boundaries.
- The player resumes when ready, subject to required mechanical decisions.

The desired experience does not settle whether interactive and background agent work should actually run concurrently. That is explicitly deferred to a separate architecture discussion.

### 12.4 Operational map

Render the map mostly automatically from report-derived structured intelligence and headquarters' permitted current observations, rather than authoritative formation locations. Clearly distinguish reported or last-observed positions from estimated positions or analytical projections and provide access to report timestamps/provenance.

The chief of staff can add limited markers or overlays to explain analysis. Keep them temporary and aggressively cleaned up; conversation completion should remove conversation-specific overlays by default, and replacement or expiration may remove stale overlays. The player can dismiss annotations. Player-created annotations and a full map-editing system are deferred.

### 12.5 Tactical interface

When the player assumes battlefield command, provide direct mechanical deployment/redeployment controls, reserve management and disengagement options. This is the default tactical workflow, with optional chief-of-staff advice. The view must enforce tactical fog-of-war rules, including hidden enemy reserves and current condition.

## 13. Technical direction (not a finalized architecture)

The system is envisaged as a single authoritative adjudicator and separate persistent Fly Sprites for commander agents, including the player's staff agent. Agent access should be scoped to a participant's permitted data and actions. The adjudicator resolves ticks, mechanics, events and random outcomes without relying on LLM judgment.

The technical architecture discussion will settle languages and services, storage, deployment, API contracts, synchronization, agent scheduling, retries, concurrent work, credentials, isolation and connector selection. Do not interpret this section as a decision on specific implementations, databases or deployment topology.

## 14. Implementation strategy and planned work

**Structural fidelity first; incremental mechanical fidelity thereafter.**

Implement foundational entities, spatial representations, time boundaries, authority and information restrictions compatible with the intended detailed mechanics from the outset. Initially simplify selected numerical rules or policy details only where this will not invalidate foundational models. Reassess simplification choices according to cost, dependencies and tests.

### 14.1 Mandatory prerequisite: complete FotE rules review

Before finalizing the simulation engine specification:

1. Review the relevant complete reference rules and candidate scenarios, using authorized materials supplied or accessed for review.
2. Inventory required mechanical state, triggers, inputs, effects, update phases and inter-subsystem dependencies.
3. Identify discretionary umpire decisions and replace them with explicit original mechanical rules.
4. Record intentional departures, including hex geography, road routing, formation abstraction and tactical eligibility.
5. Classify rules as faithful in concept, adapted, temporarily simplified or deferred; establish permissions for any direct reuse and avoid unauthorized copying of rules text, scenario materials or visual assets.
6. Verify that the foundation supports intended later mechanics before implementation choices become expensive to change.
7. Revise priorities and define testable acceptance criteria after the review.

This is a dedicated planning milestone, not an incidental implementation task. The detailed numerical rules are deliberately not fixed here.

### 14.2 Development scenarios

Create small independently authored fixtures isolating road movement and conflicts, wandering couriers, patrol screening, staged reinforcement, simultaneous battles, fatigue and midnight processing, supply shortages, contradictory intelligence, and urgent player interruptions. Progressively integrate mechanics in playable fictional campaigns before adapting the chosen historical showcase.

### 14.3 Proposed milestone sequence (subject to later planning)

1. Rules review, original scenario format, mechanical architecture and test fixtures.
2. Operational foundation: clock, geography, formation representations and movement.
3. Distributed command, observations, correspondence and unreliable delivery.
4. Reconnaissance, fatigue, morale and supplies within the campaign.
5. Sector battles and their integration with movement, command and communications.
6. Chief of staff, player interface and tactical controls, integrated throughout via smaller vertical slices where practical.
7. Historical showcase selection, fidelity refinement, testing and demonstration.

Avoid large speculative abstractions; establish clear subsystem boundaries and build end-to-end increments. The precise engineering order, estimates and MVP cut line are still pending.

### 14.4 Planned specifications

This document and the Open Decisions Register are the stable starting point. Subsequent work will produce:

- Simulation Engine Specification — precise state, actions, observations, rules, phase order and invariants.
- Agent System Specification — prompts, memory, decision cycle, tools and chief-of-staff workflows.
- Technical Architecture — adjudicator and agent processes, Sprites, connectors, concurrency, persistence and security.
- MVP Implementation Plan — prioritized tasks, dependencies, milestones, scenarios and acceptance criteria.

## 15. High-level acceptance criteria

A successful initial showcase should demonstrate that:

- A human can conduct a short operational campaign with autonomous friendly and enemy commanders.
- The chief of staff materially improves the player's ability to understand reports, evaluate decisions and issue orders.
- Orders and intelligence are incomplete, delayed and potentially lost; no participant gains an omniscient view.
- Corps march and concentrate with meaningful timing, and tactical engagements allow divisions to arrive over time.
- Logistics, morale and fatigue influence campaign decisions.
- Multiple engagements and communications can continue under the common hourly clock.
- The player can advance time, pause, respond to urgent alerts, and optionally personally command battles.
- Each AI commander has its own persistent environment, with an eligible connector used meaningfully.
- The mechanical engine produces valid results without discretionary human or LLM umpiring.

These are product-level criteria, not the final detailed acceptance tests or a schedule commitment.
