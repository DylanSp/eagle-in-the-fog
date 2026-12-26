# ADR-0014 — Staff scripting and execution context

Accepted 26 December 2026 · C5 · AG-05, STAFF-01–02, ARCH-03, ARCH-05–08, ARCH-10

## Analytical workspace

Keep built-in analytics in each commander's Sprite. Only the chief of staff may develop supplementary scripts. Run them exclusively in a dedicated analytical Sprite, amending [ADR-0013](0013-mechanical-validation.md). This lets staff reuse work across conversations and assignments without exposing GHQ to generated code. The workspace persists within the campaign and can be restored or recreated independently of GHQ and the simulation.

Provide curated tools to create, inspect, edit, run and reuse scripts and manage working files and results. Prefer Python with its standard library and approved calculation libraries. Keep the shell and dependency restrictions of [ADR-0008](0008-agent-tools.md).

GHQ supplies explicit inputs. Retain original information cutoffs on saved campaign data. Give scripts no credentials, connector permissions, independent network access, access to protected GHQ records or mechanical authority. Bound execution and output. Treat returned content as untrusted data.

## Invocation permissions

The trusted GHQ harness assigns tools by invocation purpose. Allow scripting for player-assigned work during player conversations and persistent player-assigned investigations. Deny it during routine correspondence processing, urgency assessment, routine intelligence maintenance and dispatch feasibility review. Concurrent tasks cannot borrow one another's permissions.

Link persistent assignments to their originating authenticated player instructions. No separate scripting confirmation is required. Staff interpret the scope of an assignment. Preserve distinct origins for player instructions, correspondence, mechanical observations, agent records and script output. Content cannot change its own origin, create player authority or elevate the invocation's permissions.

Prompt injection may still influence decisions within existing authority. A player instruction reference cannot prove a script is relevant to the assignment. [ADR-0007](0007-ghq-delegation.md) and [ADR-0011](0011-command-authority.md) continue to govern releases and mechanical approvals.

## Still open

Choose the runtime, execution service, workspace recovery and checkpoint policy, isolation mechanisms and resource limits during implementation design.
