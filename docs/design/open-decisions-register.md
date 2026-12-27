# Napoleonic Campaign & Chief of Staff
## Open Decisions Register

**Version:** 0.16 — orchestration, submissions and disclosure delivery

**Date:** 27 December 2026
**Companion:** [Game Design Document](game-design-document.md)

## 1. How to use this register

The high-level game design is sufficiently established to proceed to detailed rules and architecture work. This register identifies unresolved cases, provisional choices that need validation, and intentionally deferred functionality. It does not reopen settled design decisions by default.

Each item has a stable identifier for use in future specifications and engineering tickets.

| Status | Meaning |
|---|---|
| Open | A decision or investigation is necessary. |
| Partial | An ADR records the agreed portion. The remaining questions are open. |
| Provisional | A preferred approach exists but is not final. |
| Deferred | Not necessary for the initial implementation unless deliberately reprioritized. |

Priority is relative to **when the decision must be made**, not an estimate of its implementation cost.

- **Gate:** Resolve before the relevant specification is finalized or foundational work begins.
- **Design:** Resolve in the detailed subsystem specification or technical architecture conversation.
- **Test:** Resolve or tune once an integrated implementation is available.
- **Later:** Out of initial scope; revisit if there is time or after the hackathon.

Status and priority should be updated as decisions are made, with the selected approach, rationale and affected specifications recorded alongside each ID.

## 2. Highest-priority prerequisites

| ID | Status / priority | Decision or investigation | Current position and next action |
|---|---|---|---|
| PRE-01 | Open / Gate | Complete Flight of the Eagle (FotE) rules review | Review the relevant full reference rules before finalizing the engine specification. The user will provide exact details where needed. Inventory rule inputs, required state, update timings, outputs, exceptions and discretionary judgments. |
| PRE-02 | Open / Gate | Adaptation boundaries and materials | Record each intended adaptation, including hex geography and removal of discretionary umpiring. Confirm permission for any direct reuse of protected materials; independently author implementation, terminology, scenario data and assets where appropriate. Historical facts may inform original scenarios. |
| PRE-03 | Open / Gate | Foundational state and dependencies | Use the rules review to establish division and corps state, formation representation, time and authority boundaries, information restrictions and interactions before simplifying numerical rules. |
| PRE-04 | Open / Design | Mechanics and implementation cut line | Classify each rule as retained in concept, adapted, initially simplified or deferred. Balance costs and gameplay value after PRE-01–03. |
| PRE-05 | Open / Design | Technical architecture discussion | Resolve infrastructure, orchestration, concurrency, API, storage, security and connector decisions in the planned separate conversation. |
| PRE-06 | Open / Design | Showcase selection | Review simpler reference campaigns and select a manageable historical subject; use original or authorized scenario materials. Build minimal fictional fixtures regardless of showcase choice. |

**Required outputs of the rules review**

- A mechanics matrix: subsystem; referenced rule; required state; trigger; inputs; result; affected subsystems; discretion/ambiguity; adaptation decision; tests.
- A list of rules whose required state or timing affects the foundational model, rather than merely a formula.
- An explicit list of rules simplified temporarily, rules intentionally changed, and excluded rules.
- A mechanically complete resolution policy for reachable cases, even if it sacrifices some historical realism.
- A revision to the estimated MVP scope and the implementation plan.

The brainstorming discussion established the design direction, not a full audited copy of the rules. Numerical values quoted by the user are reference inputs for this review; they are not independently verified in this document.

## 3. Geography, time and movement

| ID | Status / priority | Decision | Current position and next action |
|---|---|---|---|
| GEO-01 | Provisional / Design | Hex scale and map geometry | Working preference: approximately 2–3 km per center-to-center step. Check battle zone size, column footprints, passive sensing and actual showcase dimensions before selecting. |
| GEO-02 | Open / Design | Scenario map schema and named waypoints | Define terrain, road edges, settlements, valid named command locations, crossings and public map representation. All roads are equivalent; strategic movement remains roads-only. |
| GEO-03 | Provisional / Design | Geographic knowledge | Shared static map initially. Exact displayed granularity, reporting location descriptions and whether hidden geographic information is needed later remain open. |
| GEO-04 | Partial / Design | Path tie-breaking and route changes | [ADR-0013](../architecture/decisions/0013-mechanical-validation.md) Route estimates use explicit permitted inputs. Choose deterministic shortest-path tie-breaks, waypoint validation, behavior at an unnamed/mid-edge position, and handling of reversals, route amendments and blocked routes without leaking hidden state. |
| TIME-01 | Partial / Gate | Hourly phase ordering | [ADR-0017](../architecture/decisions/0017-campaign-resolution.md) New decisions wait for the next hour. Define decisions/actions, simultaneous movement, contact, deliveries, sensing, combat, daily accounting and clock advancement; resolve a battle coinciding with midnight. |
| TIME-02 | Open / Design | Movement and contacts within an hour | Ticks must remain one hour, but paths swept during a tick may be examined for collision, observation or delivery. Define a deterministic within-tick ordering/approximation that does not require independent sub-hourly event scheduling. |
| TIME-03 | Open / Design | Activity and duration rounding | Specify how fractional distances and non-whole-hour durations are represented; potential use of integer meters and tick rounding is a proposal rather than a decision. |
| MOV-01 | Open / Gate | Column representation details | Establish head position, traversed route, division length formula, marching speed, occupied intervals, retention of route history and how location eligibility is derived for a division occupying multiple hexes. |
| MOV-02 | Open / Design | Detachments versus corps integrity | Early discussion allowed some limited division splitting; later discussion emphasized that corps must remain together operationally. Determine the exact reference exceptions, whether any are needed for MVP, and avoid general independent division movement. |
| MOV-03 | Open / Design | Formation transitions | Define assembly point selection, concentration geometry, durations, division availability during transitions, road occupation and re-forming an extended column without teleporting troops. |
| MOV-04 | Open / Design | Formation interruption | Define what happens when a road column or reorganizing corps is halted, contacted, attacked, broken or routed; incorporate combat formation and rest states. No extra road-formation effectiveness penalty. |
| MOV-05 | Open / Design | Marching speed and schedules | Review reference speed, march/forced-march rules, rest, relevant effects of exhaustion and composition; choose how the common corps movement rate is computed. |
| HQ-01 | Open / Design | Attached corps commander position | Choose head, fixed offset or another deterministic location within the formation, including combat formation and partial arrival into a battle. |
| HQ-02 | Open / Design | Army HQ formation properties | Define HQ footprint, speed, movement, supply, passive observation, interaction with roads, vulnerability and treatment when an enemy approaches it. It has no independently roaming army commander or active cavalry patrols. |

## 4. Traffic conflicts and direct conferences

| ID | Status / priority | Decision | Current position and next action |
|---|---|---|---|
| TRA-01 | Open / Gate | Road occupancy model | Derive occupied intervals from extended columns; prevent ordinary friendly overlaps. Specify following and stopping behavior, interval boundaries, assembled formations and stationary blocking traffic. |
| TRA-02 | Open / Design | Junction arbitration | Define how merging and crossing columns gain priority, release the junction and resolve same-tick arrivals; determine when commanders can negotiate rather than use an automatic priority rule. |
| TRA-03 | Open / Design | Passing and overtaking | Allow friendly passing with a fixed time cost and controlled occupancy exception. Define how columns physically progress and reestablish non-overlap, including overtaking if supported. |
| TRA-04 | Open / Design | Multiple columns and deadlocks | Specify valid options for >2 formations, pairwise versus grouped encounters, cyclic waits, route alternatives and deterministic fallback if agents cannot agree. |
| TRA-05 | Open / Design | Direct conference conditions | Define proximity, initial finding delay, meeting duration, who can participate and what happens if an ongoing movement or encounter separates them. One-hour initial delay and bounded exchanges are proposals. |
| TRA-06 | Open / Design | Agreement/action protocol | Free-form conference discussion should produce a validated mechanical resolution; determine confirmation, conflicting proposals, timeouts and default actions. |
| TRA-07 | Open / Test | Fixed penalties | Tune waiting, passing, overtaking and reorganization times for meaningful coordination and tolerable pacing. |

## 5. Couriers, intelligence and reconnaissance

| ID | Status / priority | Decision | Current position and next action |
|---|---|---|---|
| COM-01 | Open / Design | Courier state and route targeting | Define recipient location input from permitted sender knowledge, movement speed, path progress, destination semantics, and encounter conditions for recipient delivery. |
| COM-02 | Open / Design | Formation traces | Automatic generation and acquisition are agreed. Decide exact trace geometry, generation timing, expiry, whether traces occur at every road node, freshness/monotonicity rules and handling of redirects within a tick. |
| COM-03 | Open / Design | Unsuccessful delivery | Wait-then-return is agreed. Choose waiting duration, what new leads can be found while waiting, whether return journeys carry the original dispatch, and how a returning courier follows the sender's traces. |
| COM-04 | Open / Design | Loss, delay and interception | Define probabilities, circumstances, visibility and outcomes for outbound/return/report journeys. Sender never automatically learns true delivery or failure; a separate confirmation or failure report is required. |
| COM-05 | Partial / Design | Dispatch management | [ADR-0011](../architecture/decisions/0011-command-authority.md) Any commander may dispatch to any other friendly commander under normal courier rules. Define IDs, timestamps, acknowledgment references, duplicate/obsolete messages and any practical dispatch limits; initial orders and retransmissions are natural-language messages. |
| COM-06 | Open / Design | Contact and conference information | Clarify what observations of co-located friendly units become available to participants and whether conferencing reveals local mechanical information beyond ordinary messages. |
| REC-01 | Open / Design | Passive observation geometry | User-supplied reference values: 5 km radius if corps includes cavalry, 1 km otherwise. Decide distance basis, coverage around extended units, terrain effects, hourly snapshots and HQ sensing. |
| REC-02 | Open / Design | Sound of the guns | User-supplied reference range: 30 km with direction and approximate intensity, greater precision closer in. Define direction granularity, intensity categories, battle timing and multiple nearby battle sounds. |
| REC-03 | Open / Design | Patrol state and movement | Persistent patrols, road-bound, mechanically controlled, no separate agent. User-supplied reference speeds: patrols 5 km/h and reports 10 km/h. Define destination options (named places, other corps, until contact), movement, holding, return and recall/retasking. |
| REC-04 | Open / Design | Patrol encounter adjudication | Opposing patrols block/bounce; a regular formation may push back a patrol without being slowed. Formalize simultaneous encounters, movement interruption, destruction and subsequent contact state. |
| REC-05 | Open / Design | Patrol availability | Daily deployments limited according to light cavalry/dragoons and corps composition. Confirm exact capacity calculations, midnight reset, losses, recovery and whether the reference rules naturally prevent indefinite buildup of persistent patrols. Concurrent cap or lifetime limits remain optional proposals. |
| REC-06 | Open / Design | Reconnaissance outcome table | User supplied a 2d6 graded information mechanism: low rolls yield no report and imply patrol loss; higher rolls reveal progressively richer location, movement and strength information. Highest result should reveal additional composition information instead of assuming detailed enemy order-of-battle knowledge. Confirm precise implementation and whether passive sensing or regular-unit contact uses the same table. |
| REC-07 | Partial / Design | Continuing contact | [ADR-0012](../architecture/decisions/0012-participant-knowledge.md) Commanders correlate sightings unless mechanics establish continuity. Review continuity under PRE-01. Distinguish first encounter/recontact from ongoing contact. Avoid an automatic independent destruction-risk roll every hour unless deliberately intended; determine when additional reports are generated. |
| REC-08 | Provisional / Design | Patrol report journey reuse | Prefer reusing the courier infrastructure (with appropriate speed/origin). Decide how patrols know where HQ is, when reports dispatch, and whether all ordinary interception, loss and trace rules apply. |
| REC-09 | Partial / Design | Observation and report model | [ADR-0012](../architecture/decisions/0012-participant-knowledge.md) Use independent observation IDs and immutable snapshots with source, observation and receipt times. Define precision, permitted fields, partial identification and organizational intelligence reports. |
| REC-10 | Partial / Design | Initial intelligence | [ADR-0012](../architecture/decisions/0012-participant-knowledge.md) MVP commanders receive full accurate friendly starting dispositions and conditions once, plus a shared complete and accurate enemy corps list. Additional intelligence is scenario-defined. Specify order-of-battle report representation. |

## 6. Fatigue, morale, supply and victory

| ID | Status / priority | Decision | Current position and next action |
|---|---|---|---|
| END-01 | Open / Gate | Fatigue and morale state | Review the reference rules for division-level state, forced marches, rest, recovery and fatigue calculation before finalizing formation models. |
| END-02 | Open / Design | Daily and pre-battle phases | Retain midnight bookkeeping and pre-battle fatigue computation. Establish activity ledger and handling of partial days, consecutive battles, effects already applied and midnight/battle coincidence. |
| END-03 | Open / Design | Routing and recovery | Specify routing mechanics, movement, reorganization, morale recovery and how broken/destroyed/temporarily unavailable divisions differ. |
| LOG-01 | Open / Gate | Supply categories and granularity | Finite carried corps supplies, no independent supply trains. Identify categories, capacity, unit-level versus corps-level accounting requirements and relevant state in the full reference rules. |
| LOG-02 | Open / Design | Resupply and consumption | Select the relevant short-campaign rules; define existing depot mechanics, availability, consumption, transport abstraction and shortage penalties. |
| LOG-03 | Open / Design | Local resources and depots | Decide whether foraging, requisitioning, depot inventories/ownership, and lines of communication are essential for showcase or can be simplified. New depot construction and long-term medical recovery are excluded. |
| VIC-01 | Open / Design | Eligible functional divisions | Victory compares the proportion of starting divisions remaining functional. Define eligible division types, broken/destroyed/temporary condition, handling of scenario reinforcements and recovery, exact evaluation time. |
| VIC-02 | Provisional / Test | Draw rule | [ADR-0018](../architecture/decisions/0018-scenario-initialization.md) Victory thresholds are scenario-specific. Compare functional fractions with a proposed configurable margin (percentage-point difference). Decide margin and whether severe mutual losses require a distinct draw condition. |
| VIC-03 | Deferred / Later | Territorial/objective scoring | Initial outcome uses army condition at a fixed scenario end time. Territorial and asymmetric scoring can be added later; narrative territorial objectives may still guide agents. |

## 7. Battles and tactical mechanics

| ID | Status / priority | Decision | Current position and next action |
|---|---|---|---|
| BAT-01 | Provisional / Design | Contact trigger | Same-or-adjacent campaign hexes; include swept movement, not solely endpoint overlap. Tune if excessively frequent. Establish how continuing or previously refused contacts are handled. |
| BAT-02 | Provisional / Design | Battle zone geometry | Prefer central hex and six neighbors. Check physical extent at chosen scale and specify deterministic battle center selection when several contacts occur simultaneously. |
| BAT-03 | Open / Gate | Overlapping zones and battle assignment | Support nearby battles without allowing division duplication. Define which battle eligible uncommitted divisions join, whether choice is automatic or commanded, and how corps-level cohesion constrains choices. |
| BAT-04 | Open / Gate | Battle absorption of road columns | Trailing divisions automatically enter battle reserve on reaching the participation zone. Design how the column compresses and how road occupancy/remaining marching path evolves without turning divisions into autonomous strategic entities. |
| BAT-05 | Open / Design | Division participation criterion | Define when a long division counts as present (representative position, full arrival, partial overlap, etc.) and when a newly available division can deploy in relation to combat rounds. |
| BAT-06 | Partial / Design | Battle command edge cases | Army commander priority, first corps commander and random tie-break at start are agreed; later corps do not supersede and army commander joins at round boundary. [ADR-0011](../architecture/decisions/0011-command-authority.md) Command transfers tactical control only within that battle. Determine what happens if no corps commander has physically arrived, an incumbent departs or is incapacitated, or the HQ could qualify for multiple battles. |
| BAT-07 | Open / Design | Initial deployment and standoff | Both deploy: battle; one deploys: non-deploying side loses and pursuit; neither deploys: blocked standoff. Determine simultaneous decision protocol, standoff state, retry/withdrawal and reinforcement behavior. |
| BAT-08 | Open / Design | Round ordering and mechanical formulas | Two-hour sector rounds integrated with the hourly clock. Review precise redeployment timing, modifiers, morale effects, breaks, empty-sector control, results, terrain and possible end-of-round interactions. |
| BAT-09 | Provisional / Design | Corps integrity validation | Retain adjacency-based deployment for divisions of same corps, no umpire-imposed geographic sector restrictions. Clarify meaning of engaged/uncommitted corps, simultaneous redeployments and fragmentation caused by combat (prefer a deployment constraint, not invalidating involuntary state). |
| BAT-10 | Open / Design | Disengagement, losses and pursuit | Review reference mechanics and define tactical choice timing, final round, post-battle losses and return to strategic state; specify physical positions, restoration of road/combat formation, retreat and routing. |
| BAT-11 | Partial / Design | Tactical information contract | [ADR-0011](../architecture/decisions/0011-command-authority.md) All participating friendly commanders share tactical visibility until participation ends. Preserve received records. Define exact event and result fields protecting enemy reserves, condition and pending decisions. |
| BAT-12 | Open / Test | Battle-zone tuning | Ensure same-or-adjacent contact and local participation zones support nearby concurrent engagements without trigger loops or unrealistic automatic mass engagements. |

## 8. Commander agents and personal staff

| ID | Status / priority | Decision | Current position and next action |
|---|---|---|---|
| AG-01 | Partial / Gate | Agent hourly cycle | [ADR-0020](../architecture/decisions/0020-hourly-synchronization.md) One final accepted batch per autonomous commander per hour. Inexpensive rules and possibly decision-model filtering determine need for full LLM reasoning. Choose mandatory decisions, escalation triggers, batch input format and continuation/no-op behavior. |
| AG-02 | Open / Design | Mission command prompts | Mission command is agreed but driven by prompts. Design and version prompts, scenario briefings, reporting obligations, role instructions and behavior when information or orders conflict. Tune during testing. |
| AG-03 | Partial / Design | Knowledge schema | [ADR-0004](../architecture/decisions/0004-staff-execution.md) Version assessments to avoid stale overwrites and preserve immutable sources and provenance. [ADR-0010](../architecture/decisions/0010-trust-model.md) Each command stores and retrieves its own source history and beliefs. [ADR-0012](../architecture/decisions/0012-participant-knowledge.md) Harnesses preserve and index original sources with provenance. Agents manage assessments with optional evidence links. Define remaining automation and schemas for identity uncertainty, conflicting reports, obligations, logistics and command relationships. |
| AG-04 | Partial / Design | Orders and objectives records | [ADR-0011](../architecture/decisions/0011-command-authority.md) Operational appointments are subjective, with no adjudicator registry or permission changes. Refine representation of natural-language originals, interpretations, source, constraints, task status, updates, revocation and competing operational authority. Plans/intentions remain free-form agent-managed. |
| AG-05 | Partial / Design | Agent tools | [ADR-0008](../architecture/decisions/0008-agent-tools.md) prioritizes built-in tools for economical models. Autonomous commanders cannot script. [ADR-0012](../architecture/decisions/0012-participant-knowledge.md) Provide local evidence retrieval and assessment storage tools. [ADR-0013](../architecture/decisions/0013-mechanical-validation.md) Run built-in analytics inside the commander Sprite with explicit inputs only and no external requests. Deterministic libraries may be shared. Define role-specific interfaces, feedback tools and validation after rules review. |
| STAFF-01 | Partial / Design | Chief-of-staff tools and scope | [ADR-0004](../architecture/decisions/0004-staff-execution.md) [ADR-0006](../architecture/decisions/0006-correspondence-review.md) Limit initiative to routine administration and assigned work. Check timing and expected replies to avoid premature alerts. [ADR-0008](../architecture/decisions/0008-agent-tools.md) limits supplementary scripting to assigned staff work in a curated environment. [ADR-0013](../architecture/decisions/0013-mechanical-validation.md) Scripts retain explicit-input restrictions. [ADR-0014](../architecture/decisions/0014-staff-script-isolation.md) Allow scripting only in conversation and persistent investigation contexts for player-assigned work. Prefer Python. Specify estimates, overlays, runtime and limits. No full hypothetical campaign simulations in MVP. |
| STAFF-02 | Partial / Design | Delegated responsibilities | [ADR-0007](../architecture/decisions/0007-ghq-delegation.md) GHQ enforces one explicitly confirmed, revocable correspondence grant across conversations. Natural-language duties preserve flexibility but cannot constrain prose mechanically. [ADR-0011](../architecture/decisions/0011-command-authority.md) GHQ identifies actors from trusted context and checks delegation at release. Staff may propose mechanical actions but only players approve them. [ADR-0014](../architecture/decisions/0014-staff-script-isolation.md) Link persistent assignments to authenticated player instructions. Define storage and enforcement interfaces. |
| STAFF-03 | Partial / Design | Notification policy | [ADR-0005](../architecture/decisions/0005-staff-alerts.md) Three severities preserve attention. Urgent alerts pause independently and resuming dismisses them. Specify alert fields and grouping. |
| STAFF-04 | Open / Test | Assessment quality | Evaluate distinction between observations and inference, provenance, staleness, map accuracy, estimates and willingness to challenge uncertain assumptions and unnecessary reconsideration or interruptions. |

## 9. Technical architecture — separate discussion

The following items are **tracked separately from the high-level gameplay discussion**. Do not lock them down merely to complete this document.

| ID | Status / priority | Architecture decision | Questions to resolve |
|---|---|---|---|
| ARCH-01 | Partial / Gate | Adjudicator process and stack | [ADR-0016](../architecture/decisions/0016-application-structure.md) One Go module builds five executables. A single modular adjudicator owns world state and sequences authoritative operations. Share explicit-input calculations and gameplay contracts while keeping world types private. [ADR-0017](../architecture/decisions/0017-campaign-resolution.md) Single-owner loop, fresh state per hour. [ADR-0018](../architecture/decisions/0018-scenario-initialization.md) Self-contained JSON scenarios and common Go rules. [ADR-0019](../architecture/decisions/0019-mechanical-replay.md) One seeded generator, version-matched replay and hourly snapshots. Define schemas, algorithms and mechanical interfaces after PRE-01 where applicable. |
| ARCH-02 | Partial / Gate | Hourly orchestration and synchronization | [ADR-0001](../architecture/decisions/0001-campaign-pacing.md) sets playback ceilings. [ADR-0002](../architecture/decisions/0002-hourly-decisions.md) establishes simultaneous hourly collection and commitment so inference speed cannot change reaction time. [ADR-0013](../architecture/decisions/0013-mechanical-validation.md) Keep individual submission status private and resolve conflicts between independently legal actions after commitment. [ADR-0015](../architecture/decisions/0015-security-verification.md) Hide per-commander processing status. Accept aggregate timing inference. [ADR-0016](../architecture/decisions/0016-application-structure.md) The adjudicator coordinates hourly decisions. [ADR-0017](../architecture/decisions/0017-campaign-resolution.md) Resolve atomically and defer new decisions to the next boundary. [ADR-0020](../architecture/decisions/0020-hourly-synchronization.md) Notify concurrently, collect final autonomous batches and explicit GHQ readiness before unpaused commitment. Define prompts, conferences and integration with TIME-01 and ARCH-10. |
| ARCH-03 | Partial / Gate | **Chief-of-staff interactive/background invocations** | [ADR-0004](../architecture/decisions/0004-staff-execution.md) [ADR-0005](../architecture/decisions/0005-staff-alerts.md) Permit independent concurrent tasks for timely escalation. Share versioned knowledge, bound reconsideration and deliver complete replies. [ADR-0009](../architecture/decisions/0009-staff-failure.md) suspends play during broad staff outages and transfers failed urgency assessments to the player. [ADR-0014](../architecture/decisions/0014-staff-script-isolation.md) Bind tool access to each invocation independently. [ADR-0016](../architecture/decisions/0016-application-structure.md) GHQ schedules staff work independently of autonomous commander workflows. [ADR-0020](../architecture/decisions/0020-hourly-synchronization.md) Staff work can continue during pauses with simulated deadlines frozen. Define scheduling and invocation budgets. |
| ARCH-04 | Partial / Gate | Player actions during advancing time | [ADR-0002](../architecture/decisions/0002-hourly-decisions.md) makes correspondence approved outside an open player window irrevocable to prevent retroactive recall. Dispatch occurs at the next eligible hourly boundary. Correspondence approved within an open window remains revisable until commitment. Manual pause cannot reopen input while other agents reason. [ADR-0006](../architecture/decisions/0006-correspondence-review.md) governs approval checks. [ADR-0009](../architecture/decisions/0009-staff-failure.md) permits explicit feasibility bypass on failure and manual approval of failed autonomous dispatches. [ADR-0011](../architecture/decisions/0011-command-authority.md) Require explicit approval of exact mechanical requests and renewed approval after edits. [ADR-0013](../architecture/decisions/0013-mechanical-validation.md) Acceptance confirms validity without predicting outcomes. [ADR-0021](../architecture/decisions/0021-submission-ordering.md) Campaign owner orders requests. Standing instructions roll forward unchanged. HQ movement is irrevocable on issuance, delegated dispatches on durable GHQ release. Specify remaining action classifications and transaction details. |
| ARCH-05 | Partial / Gate | Information isolation and security | [ADR-0007](../architecture/decisions/0007-ghq-delegation.md) GHQ enforces staff authority internally to keep the adjudicator participant-scoped. [ADR-0010](../architecture/decisions/0010-trust-model.md) Authenticate each participant and enforce permissions at the adjudicator. Restrict gameplay clients even when the player is the trusted operator. [ADR-0011](../architecture/decisions/0011-command-authority.md) Use campaign-scoped command identities, replaceable opaque bearer credentials, encrypted transport and private service grants. [ADR-0012](../architecture/decisions/0012-participant-knowledge.md) Deliver strategic observations as events only. Retain past disclosures after visibility expires. [ADR-0013](../architecture/decisions/0013-mechanical-validation.md) Validation and action lists may reveal only permitted constraints. Resolve hidden circumstances through gameplay. [ADR-0014](../architecture/decisions/0014-staff-script-isolation.md) Preserve content origin and deny scripts credentials, connectors, network requests and authority. [ADR-0015](../architecture/decisions/0015-security-verification.md) Discussion C settles security policy, including operator-only diagnostics and restricted network access. [ADR-0020](../architecture/decisions/0020-hourly-synchronization.md) Private notification-only invocation and authenticated HTTPS/JSON gameplay. [ADR-0022](../architecture/decisions/0022-disclosure-delivery.md) Audit every substantive disclosure. Specify detailed API contracts, credential handling and network enforcement in D and provider isolation in E. |
| ARCH-06 | Partial / Design | Sprite topology and lifecycle | [ADR-0010](../architecture/decisions/0010-trust-model.md) Launch locally with operator credentials. Dedicate one Sprite to the adjudicator, one per autonomous commander and one to player GHQ. Route all inter-command communication through gameplay. [ADR-0014](../architecture/decisions/0014-staff-script-isolation.md) Add a dedicated persistent analytical Sprite. [ADR-0015](../architecture/decisions/0015-security-verification.md) Deny unnecessary connectivity by default and keep administrative credentials with the launcher where possible. [ADR-0016](../architecture/decisions/0016-application-structure.md) The portable local launcher manages infrastructure. Deploy compiled Linux binaries directly to Sprites. Evaluate optional Docker packaging for the launcher in D5 or D7. Define provisioning, UI placement, wake/sleep, persistence and checkpoint use. |
| ARCH-07 | Partial / Design | Persistence and recovery | [ADR-0010](../architecture/decisions/0010-trust-model.md) Deliver current permitted state and events. Retain disclosure history for recovery and audit without general historical queries. [ADR-0014](../architecture/decisions/0014-staff-script-isolation.md) Recover the analytical workspace independently and preserve saved data cutoffs. [ADR-0017](../architecture/decisions/0017-campaign-resolution.md) Private relational campaign database with typed JSON and separate decision records. [ADR-0019](../architecture/decisions/0019-mechanical-replay.md) Persist RNG state, replay inputs, hourly snapshots and checksums. [ADR-0021](../architecture/decisions/0021-submission-ordering.md) Persist scoped request IDs and results. [ADR-0022](../architecture/decisions/0022-disclosure-delivery.md) Archive unsolicited events before acknowledgment. Define storage, transactions, retries, backups, recovery and possible archive reconstruction in D4. |
| ARCH-08 | Partial / Design | Connector and model choices | [ADR-0015](../architecture/decisions/0015-security-verification.md) Restrict connectors by Sprite and operation. Share provider credentials only with participant isolation. Verify retention and isolation alongside current Fly connector capabilities and Hack-mas requirements. Evaluate Jev as hourly decision filter or other typed decisions; distinguish low-cost evaluation from full LLM calls. Decide other eligible connectors and verify costs/access. |
| ARCH-09 | Partial / Design | Player-facing integration | [ADR-0011](../architecture/decisions/0011-command-authority.md) GHQ links staff recommendations to structured mechanical requests for player review and editing. Specify proposal presentation, UI/backend API, notification transport, complete conversational replies without token streaming, persistence of completed conversations and artifacts, draft approvals, tactical views, map data and temporary overlays. |
| ARCH-10 | Partial / Design | Agent failure and runaway work | [ADR-0003](../architecture/decisions/0003-agent-failure-policy.md) adopts ARCH-10.1–10.4. Debug suspends on exhausted recovery. Production permits validated isolated fallbacks and suspends on systemic failure or missing valid fallbacks. [ADR-0009](../architecture/decisions/0009-staff-failure.md) defines isolated staff recovery and broad suspension. [ADR-0013](../architecture/decisions/0013-mechanical-validation.md) Corrections and retries preserve ordinary disclosure limits. [ADR-0014](../architecture/decisions/0014-staff-script-isolation.md) Bound script execution and output. [ADR-0021](../architecture/decisions/0021-submission-ordering.md) Reconcile uncertain acceptance by status or identical retry. Define recovery criteria, resource limits, commander fallbacks, failure thresholds and negotiation impasses. |
| ARCH-11 | Provisional / Later | Full campaign checkpoints/branching | Potential Sprite showcase capability; coordinated restoration and nondeterministic external inference complicate exact reproduction. Evaluate after core workflow. |

### Architecture constraint summary

The accepted player experience requires ordinary conversations to continue while simulation time can advance, urgent issues to pause the simulation without replacing the ongoing conversation, and a means to end that conversation before starting another. This **does not require that two LLM invocations actually run concurrently**. ADR-0004 permits concurrent invocations when needed for responsiveness.

## 10. UI, testing and delivery

| ID | Status / priority | Decision | Current position and next action |
|---|---|---|---|
| UX-01 | Open / Design | Interface layout | Hybrid, prominent chief-of-staff conversation and operational map; accessible correspondence, battle controls and time controls. Exact visual design and navigation remain open. |
| UX-02 | Partial / Design | Draft approval and dispatch workflow | [ADR-0006](../architecture/decisions/0006-correspondence-review.md) [ADR-0007](../architecture/decisions/0007-ghq-delegation.md) Require exact UI approval to avoid inferred consent unless independent dispatch is authorized. Preserve drafts across conversations. Define controls and review presentation. |
| UX-03 | Open / Design | Intelligence map projection | Auto-generated from report-derived structured intelligence. Select symbol conventions, uncertainty and timestamps, reported vs projected locations, stale markers and access to provenance; never display authoritative hidden positions. |
| UX-04 | Provisional / Design | Temporary overlay lifecycle | Conversation-scope by default, aggressive cleanup, replacement/expiration, individual or clear-all dismissal. Define allowed marker/region/route types and how overlays created outside conversations expire. |
| UX-05 | Partial / Design | Conversation and urgent alert lifecycle | [ADR-0005](../architecture/decisions/0005-staff-alerts.md) One active conversation with permanent read-only history avoids stale resumption. Alerts preserve active work. Define UI handling of multiple alerts and pending mandatory decisions. |
| UX-06 | Open / Design | Tactical interface | Direct deployment/redeployment, reserves and disengagement; optional staff advice. Define representation of simultaneous actions, command changes, mandatory decisions and hidden attributes. |
| MVP-01 | Open / Design | Milestones and estimates | Establish a prioritized task list after rules/architecture review. Build structural foundations then increase fidelity selectively. Avoid spending the entire hackathon on the game engine before trying the staff workflow. |
| MVP-02 | Partial / Design | Test strategy | [ADR-0015](../architecture/decisions/0015-security-verification.md) Automate authorization and visibility tests, integrate GHQ recovery tests, verify deployed Sprite restrictions and run separate adversarial model playtests. [ADR-0019](../architecture/decisions/0019-mechanical-replay.md) Compare deterministic participant outputs at equivalent boundaries without inference. Control rolls as needed. Allow stochastic divergence between different worlds. Verify identical-input replay using hourly checksums. [ADR-0016](../architecture/decisions/0016-application-structure.md) Evaluate Docker for local development and testing in D7. Define scenario fixtures and expected outcomes, including isolated staff failures, broad suspension and uncertain dispatch acceptance. |
| MVP-03 | Partial / Design | Showcase success criteria | [ADR-0001](../architecture/decisions/0001-campaign-pacing.md) targets 1–2 hours per seven-day campaign and a short demonstration of one major staff-assisted decision. Select the historical subject, scope, authorized or original data, starting conditions and demo sequence showing coordination challenges. |
| MVP-04 | Open / Test | Playtesting priorities | Agent autonomy and reporting quality, traffic delays, loss/interception frequency, fatigue and supply constraints, combat frequency, victory margin, alert frequency, merging important and urgent levels, intrusive draft warnings, inference cost and player pacing. Review scripts, tool usage and agent reports of missing capabilities and defects under [ADR-0008](../architecture/decisions/0008-agent-tools.md). |

## 11. Explicitly deferred features

These are outside the initial scope or only candidates for later consideration, rather than omissions requiring immediate implementation.

| ID | Feature |
|---|---|
| DEF-01 | Granular road quality, road class modifiers, general strategic cross-country movement |
| DEF-02 | Individually pathfinding each division or general free-maneuver tactical map |
| DEF-03 | Different commanders' static geographic knowledge maps |
| DEF-04 | Strategically independent supply trains, construction of depots, long-term hospitals and recruitment |
| DEF-05 | Territorial control scoring and extensive asymmetrical victory logic |
| DEF-06 | Independent army-HQ cavalry patrols (intentionally omitted to preserve reliance on subordinate reporting) |
| DEF-07 | Full hypothetical campaign simulation for staff analysis |
| DEF-08 | Conversation threads and manually created player annotations |
| DEF-09 | Rich historical rank arbitration, explicit personality/loyalty mechanics or enforcement of obedience |
| DEF-10 | Sophisticated checkpoint-based alternative timelines, if not needed for core showcase |

## 12. Recommended next sequence

1. Preserve the two high-level design files as the baseline; record changes by decision ID.
2. Hold the **separate technical architecture discussion**, focusing especially on ARCH-02–05.
3. Conduct the full reference rules review (PRE-01–04) before freezing the simulation engine state/detailed rules.
4. Write the mechanical engine and agent system specifications, resolving their dependent open items.
5. Write the technical architecture and detailed implementation plan, incorporating the review results, chosen connectors and feasible milestone cut line.
6. Reassess numerical values and provisional game design choices using fictional scenarios and the historical showcase.

The architecture conversation and rule review can inform one another. No exact sequence of detailed specification work has been mandated beyond completing the rules review before finalizing foundational mechanical choices.
