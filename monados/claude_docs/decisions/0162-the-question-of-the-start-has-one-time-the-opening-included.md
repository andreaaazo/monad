<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0162. The question of the start has one time, 90 seconds, the opening of a leg included

- Status: Accepted
- Date: 2026-12-29
- Area: `modules/disks`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

A *leg* is the part of an array on one disk. ADR 0124 gave it 60 seconds to open; ADR 0133 put that wait inside a
question of 90. A disk that woke between them was left out, though the start still waited.
Postmortem: `claude_docs/reports/incidents/2026-12-29-disks-mute-a-leg-that-opens-late.md`.

It wins on the 60 s of 0124, and on "a leg not open after 60 is missing alone" of 0133.

## Drivers

1. Resilient: a sound disk that wakes in time stays in.
2. Deterministic: one time, whatever the disk does.
3. Fast: a start with a dead disk.

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo, 60 inside 90 | no (VM) | no | 64 s from the kernel |
| **One limit, of 90, around the whole question** | yes (VM) | yes | 93 s (VM) |
| 60 while the disk is absent, else 90 | not one that appears late | no | 64 s |
| `--timeout=90` inside the 90 | yes | two equal limits race | 93 s |
| 60 for all | no: a sound disk can answer later | yes | 64 s |

## Decision

- Chosen: the second. `udevadm wait` has no limit; `arrays.nix` writes the number once.
- A leg not there at the end is missing alone; one there with no answer makes its disk mute.
- Why it wins: 1 and 2. It loses 30 seconds on 3, until the dead disk is replaced: a server seldom starts, and after 5
  the screen names the disk and the time.
- Details: `claude_docs/code/modules/disks/mute.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | job 160866135364 | no disk woke after 60 |
| 60 while absent | 2 | a SAS disk appears once spun up (`sd_spinup_disk`) | dead disks were common |
| `--timeout=90` | 2 | exit 1 or 137, by chance | `timeout` could not end `udevadm` |
| 60 for all | 1 | `SD_TIMEOUT` 30, resets 60 | the kernel's sum fell |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The unit passes its 120 s | the choice takes 15 at most | VM, a disk absent |
| systemd gives up on an absent partition as the question ends: 90 s, its default | `nofail` | VM, `disks-halves`, with that 90 |
| A dead disk is called mute | only a leg that is there counts | `test-disks-arrays` |
| A leg opens in the last second: its whole disk is out, not that leg alone | the return adds the disk back | `test-disks-arrays` |

## Confirmation

- `test-disks-arrays`: a leg that opens after 70 of the 90 seconds goes to mdadm.

## Critique

- "A leg that opens at 89 takes its whole disk out": true, a risk above.
- "systemd has a limit of 90 too": true; raise both.

## Consequences

- Each start with a disk absent takes 30 seconds more, in the tests too.

## Revisit when

- The program of the initrd ships.
