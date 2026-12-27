# ADR-0019 — Mechanical randomness and replay

Accepted 27 December 2026 · D2d–D2e · ARCH-01, ARCH-05, ARCH-07, ARCH-11, TIME-03, MVP-02

## Randomness

Use one seeded mechanical pseudorandom generator per campaign. Specify and version its algorithm, test fixed vectors and persist its state with each committed world. Keep the seed private and use independent secure randomness for credentials. Prefer integer or fixed-point arithmetic with explicit rounding where practical.

A hidden event may consume a draw and change later unrelated outcomes. Accept this trade-off to avoid maintaining event-specific identities and streams. Support predetermined rolls for focused isolation tests under amended [ADR-0015](0015-security-verification.md).

## Replay and verification

Replay from the [resolved scenario](0018-scenario-initialization.md), original seed, matching engine and rules versions, and ordered committed inputs. Include accepted fallbacks and original dispatch contents. Require no live agents, inference or external services. Record build and schema versions. Compatibility across arbitrary engine versions is outside scope.

Retain complete mechanical snapshots at initialization and every hourly boundary for the MVP. Checksum canonical mechanical state including generator state at each boundary. Exclude wall-clock timestamps, incidental row order and credentials. Compare checksums during replay to locate the first divergent hour. Snapshots allow isolated reproduction from the preceding boundary.

Keep replay records and snapshots operator-only. These are independent of Sprite checkpoints and ordinary [crash recovery](0017-campaign-resolution.md). Defer a replay viewer and coordinated campaign branching (ARCH-11). Select the generator and checksum implementation later. PRE-01 informs exact units and rounding.
