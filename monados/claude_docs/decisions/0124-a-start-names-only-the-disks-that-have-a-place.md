<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0124. A start names to mdadm only the disks that have a place, and the spares come back after it

- Status: Accepted
- Date: 2026-12-25
- Area: `modules/disks`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- The start named every disk. mdadm never compares the counter of a spare, and the kernel finds its
  role by a number that md may have given again: old blocks counted as a whole copy, and `status`
  said whole (trial).
- A spare from before a `--grow` made mdadm refuse every disk: the server started on one (trial).

## Drivers

1. Resilient: no old block read as data, and the server starts alone.
2. A good disk that is slow loses no place.
3. The person knows what is missing, and reads no false fault.

## Options

| Option | Resilient | Slow disk |
| --- | --- | --- |
| Status quo: every disk, 30 s | old blocks as data | out after 30 s |
| **Only disks with a place, 60 s; then the spares, by `--add-spare`** | whole (trial) | in its place until 60 s (trial) |
| The same, 30 s, and a wait in stage 2 | whole | out after 30 s, copied whole |
| A spare only at an equal counter | equal by chance too | out after 30 s |

## Decision

- Chosen: the second. After 5 s the screen names the missing disks.
- In stage 2 a unit adds each spare that ADR 0123 lets back. Others stay out, named.
- Logins wait for it, 90 s at most; the services do not. A state "arriving" in `status` lost: a cut
  would leave it, and hide a true fault.
- systemd waits 120 s for `/dev/md/system`, not 90. With a dead disk it was there after 60.3 (trial):
  59 are left, as before.
- A server whose system is missing restarts about 133 s after its kernel starts, 30 later than before.
- It wins on "each start waits 30 seconds" of 0108.
- Details: `claude_docs/code/modules/disks/halves.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1, 2, 3 | `disks-spares` on the old script | mdadm compared that counter |
| 30 s, and a wait in stage 2 | 2 | a late disk is copied whole | none were late |
| Equal counter | 1 | halves have no common order | they had one |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Someone names a spare again | the test says why | `test-disks-arrays` |
| The unit hangs or fails | the server serves; `status` gives the command | `disks-spares` |
| A disk later than 60 s loses its place | accepted | none |
| An open disk that gives no answer stops the start, as before | no server in use until then | open point |

## Confirmation

- `test-disks-arrays`, `disks-spares`.

## Critique

- The wait left 29 s of the 90, so slower hardware could restart for ever. Accepted: 120 s.
- One mute disk kept out each spare after it. Accepted: 15 s each.

## Consequences

- With a disk dead, each start takes 60 s more.

## Revisit when

- mdadm or the kernel checks the counter of a spare.
