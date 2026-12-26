<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0133. A start gives each disk 90 seconds to answer, and goes on without the one that does not

- Status: Accepted
- Date: 2026-12-26
- Area: `modules/disks`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

A disk that opens and answers nothing makes a server restart for ever. Mute as the kernel reads its partitions, it
hides the good ones too (VM). ADR 0124 bounds only the wait for a disk that does not appear; this one wins on
its 120 seconds for LUKS.
Design: `claude_docs/reports/designs/2026-12-26-a-disk-that-gives-no-answer.md`.

## Drivers

1. Resilient: the good disks start the server alone.
2. Deterministic: one time, whatever the disks.
3. Essential, principle 10.

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo | no (VM) | | nothing |
| Shorter limits of the kernel | no: they cut a disk that wakes | by driver | nothing |
| A unit of systemd for each leg | yes (inferred) | yes | a template and its files |
| **A reader for each leg, 90 s** | yes (VM) | yes | 40 lines |

## Decision

- Chosen: the last. The unit asks every leg at once: its ends, 4 KiB at 63 places between, its first 4 KiB written back
  (md leaves them unused), its superblock. A disk with an open leg silent for 90 seconds, opening included, is not
  named to mdadm, unless no other holds the array. An error is an answer; a leg not open after 60 is
  missing alone.
- 90 seconds are the kernel's: a command waits 30 (`sd.h`, `SD_TIMEOUT`), then libata resets the disk for 60 and gives
  up (`ata_eh_reset_timeouts`).
- `module.async_probe=1`: no module waits for the mute disk.
- The LUKS device has 150 seconds: 60 stay between.
- udev in the initrd stops in 5 seconds; the unit, with 120, and the return leave a stuck process alone
  (`KillMode=process`). The return asks the same.
- Why it wins: driver 1.
- Details: `claude_docs/code/modules/disks/halves.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| The kernel's limits | 1 | `virtio_blk.c` has none | each driver had one |
| A unit for each leg | 3 | files between them | the script had to go |
| 60 seconds | 1 | a sound disk can answer later | the kernel's sum fell |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A sound disk is slower | the return asks it again (ADR 0132) | VM |
| It goes mute later, or between two places (1 GiB on `r2d2`) | the kernel ends the request, md reads the other copy; not if virtual | none |
| A write at each start | the same 4 KiB, whole or not at all | `disks-mute` |
| A driver needs a synchronous probe | it says so, and keeps it (`dd.c`) | `VM (hosts)` |

## Confirmation

- `test-disks-arrays`, `modules/disks/tests.nix`, `disks-mute`.

## Critique

- "A sound disk may answer at 90 s": true, it was 60.
- "One mute in the middle passes": true: the places.
- "One whose leg never opens is used": true; its other leg answered it all.

## Consequences

- Such a start lasts 90 s more.

## Revisit when

- The program of the initrd ships.
