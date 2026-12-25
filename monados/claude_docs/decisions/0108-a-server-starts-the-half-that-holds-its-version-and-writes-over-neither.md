<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0108. A server whose disks ran apart starts the half that holds its version, and writes over neither

- Status: Accepted
- Date: 2026-12-25
- Area: `modules/disks`, `modules/boot`
- Decided by: the session `manager-sessioni-claude`, which the user delegated; **the command that
  erases a half, and the risk on btrfs, to be confirmed by the user before the first server**

## Context

- Disks that each ran alone, and wrote, are joined by md at the next start in silence: in 3 starts of 6
  one was written over (trial).
- GRUB starts the newest version that any disk holds (ADR 0095): the half may lack it.
- Analysis: `claude_docs/reports/designs/2026-12-25-the-halves-of-the-disks-of-a-server.md`.

## Drivers

1. Resilient, a design characteristic: no write lost in silence, and the server starts alone.
2. Deterministic: the same disks give the same start.
3. Essential (principle 10).

"Never lose data", of the owner, is a constraint; ADR 0035 stays.

## Options

| Option | Resilient | Deterministic | Essential |
| --- | --- | --- | --- |
| Status quo: udev assembles | 3 joins of 6 (tried) | the first leg wins | nothing |
| mdadm picks among every leg, by its counter | intact with two disks only; the start stops if that half lacks the version | yes | one unit |
| Stop until the owner chooses | intact, but down | yes | one message |
| **A program names the half that holds the version; mdadm picks when it fails** | intact, and it starts (tried) | yes | a program in the initrd |

## Decision

- Chosen: udev assembles nothing. Of the disks that hold the version GRUB loaded, the half used last
  starts. Once the system is open, a disk merely old comes back alone; one that wrote alone, or in
  doubt, is set aside until a person chooses.
- The person sees the other half from GRUB's menu, and erases it with `monad-disks keep`, shipped last.
- Why it wins: the first two drivers. It costs a program.
- Details: `claude_docs/code/modules/disks/halves.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1, 2 | the trials | mdadm kept its lock until the array runs |
| mdadm alone | 1 | counters of two halves have no order | GRUB showed one disk only |
| Stop until a choice | 1 | the owner is away | someone were there |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A btrfs set mounted reduced, by hand, on both halves loses files (tried) | accepted; `status` warns | none: a hope |
| Until the program ships, with three disks, near counters join two halves, and files break: 340 of 990000 starts (model) | no server before | a VM of three disks |
| `keep` erases the wrong half | only what does not run, after a word typed | a VM test |
| The program fails, and the versions differ: the start stops | the message names the menu | a unit test |

## Confirmation

- The slice `disks-halves`.

## Critique

- mdadm gives a number twice: the first rule could write over a half. Accepted: only the numbers never
  given again count.

## Consequences

- With a disk dead, each start waits 30 seconds.

## Revisit when

- The user does not confirm `keep`.
