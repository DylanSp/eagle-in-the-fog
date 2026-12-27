# ADR-0014 — Staff scripting and execution context

Accepted 26 December 2026 · Amended 27 December 2026 · C5 · AG-05, STAFF-01–02, ARCH-03, ARCH-05–08, ARCH-10

## Analytical workspace

Keep built-in analytics in each commander's Sprite. Only the chief of staff may develop supplementary scripts. Run them exclusively in a dedicated analytical Sprite, amending [ADR-0013](0013-mechanical-validation.md). This lets staff reuse work across conversations and assignments without exposing GHQ to generated code. The workspace persists within the campaign and can be restored or recreated independently of GHQ and the simulation.

Provide curated tools to create, inspect, edit, run and reuse scripts and manage working files and results. Start with Python and preinstalled approved libraries. Apply the [ADR-0008](0008-agent-tools.md) exception only here. The trusted GHQ harness manages execution remotely. Treat the entire analytical Sprite as untrusted and expendable, including its runtime and persistent files. No trusted in-guest job service or inner container is required. Keep a clean checkpoint after provisioning so a damaged workspace can be reset independently.

GHQ supplies explicit inputs. Keep trusted provenance and original information cutoffs for supplied datasets in GHQ. Give scripts no credentials, connector permissions, independent network access, access to protected GHQ records or mechanical authority. Bound execution and output. Treat returned content as untrusted data.

## Invocation permissions

The trusted GHQ harness assigns tools by invocation purpose. Allow scripting for player-assigned work during player conversations and persistent player-assigned investigations. Deny it during routine correspondence processing, urgency assessment, routine intelligence maintenance and dispatch feasibility review. Concurrent tasks cannot borrow one another's permissions.

Link persistent assignments to their originating authenticated player instructions. No separate scripting confirmation is required. Staff interpret the scope of an assignment. Preserve distinct origins for player instructions, correspondence, mechanical observations, agent records and script output. Content cannot change its own origin, create player authority or elevate the invocation's permissions.

Prompt injection may still influence decisions within existing authority. A player instruction reference cannot prove a script is relevant to the assignment. [ADR-0007](0007-ghq-delegation.md) and [ADR-0011](0011-command-authority.md) continue to govern releases and mechanical approvals.

## Still open

[ADR-0029](0029-analytical-tools.md) defines exports and tools. [ADR-0030](0030-analytical-recovery.md) defines limits and recovery. Verify scoped transfer and execution, host-enforced network denial, resource limits, output bounds and termination.
