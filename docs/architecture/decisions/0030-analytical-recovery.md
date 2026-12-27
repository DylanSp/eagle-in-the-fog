# ADR-0030 — Analytical execution limits and recovery

Accepted 27 December 2026 · D6c · ARCH-03, ARCH-05–07, ARCH-10, MVP-02

## Execution

Serialize script runs in each [analytical workspace](0029-analytical-tools.md) to reduce interference while staff reasoning continues concurrently. Start with these provisional limits.

| Resource | Limit |
|---|---|
| Execution time | 30 seconds per invocation |
| Returned standard output and errors combined | 64 KiB per invocation |
| File contents returned to the agent | 64 KiB per read |
| Attempts | Within the assigned staff reasoning budget |

Truncate excessive output and report truncation. Return bounded errors for correction. Terminate timed-out work. If processes persist, stop and reset the Sprite. Verify timeouts actually terminate runaway work, including descendants. Test output bounds, host-enforced network denial and scoped operations on deployed Sprites under [ADR-0015](0015-security-verification.md). Investigate enforceable CPU, memory and storage caps before setting values.

## Recovery authority

The launcher creates a clean checkpoint after provisioning Python, approved libraries, calculation tools and static datasets. No routine workspace backups or periodic checkpoints. The workspace is expendable so recovery can proceed independently of campaign state.

Grant GHQ only `sprite.exec`, `sprite.stop`, `sprite.start` and `sprite.restore` against its campaign's analytical Sprite. The trusted harness may automatically reset a corrupted or runaway workspace without player confirmation. It enforces the launcher-supplied checkpoint ID. Do not assume Fly restricts restoration to that ID. Models cannot select checkpoints or invoke infrastructure controls.

Reserve checkpoint creation, destruction and recreation for the launcher. Recreate from original artifacts if restoration fails. Inform staff of lost scripts and data. If recovery fails, report the affected analysis as incomplete and allow ordinary campaigning to continue.
