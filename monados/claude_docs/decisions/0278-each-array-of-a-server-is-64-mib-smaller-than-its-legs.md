<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0278. Each array of a server is 64 MiB smaller than its legs

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/disks`
- Decided by: the session `manager-monados`, on the delegation of the user

## Context

By ADR 0253 each leg, the part of an array on one disk, has a journal of 8 MiB on a server with two fast disks, and the 64
of the kernel on any other. A leg with a larger journal is smaller, and its array refuses it: so a lone disk, or one of 8
MiB that meets another kind, could not change. And a real disk may want another size.

## Drivers

1. Reversible (principle 17): a size chosen on simulated disks can change on a server with data.
2. Lightweight: 256 MiB of memory for the whole role (spec S18).
3. Essential only (principle 10).

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo: the array fills its legs | btrfs, LUKS, then the array made smaller by hand; out of order it cuts the data (not tried) | 8 MiB a leg | nothing |
| **64 MiB left in each leg** | one leg at a time, by hand, server on | the same; a leg given 64 takes the role past 256 from three disks (computed) | one function at the format, 64 MiB of each array |
| 24 MiB left | never past 32 | the same | the same function |

## Decision

- Chosen: 64 MiB left on every server, so that each leg can have a journal of 64, the most that the kernel takes by itself, in
  the place of its own.
- Why it wins: 1. A disk with 64 can enter an array of 8, and a size can be chosen again on real disks. It loses on 3, for a
  few lines.
- Details: `claude_docs/code/modules/disks/format.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | three layers to shrink, in order | – |
| 24 | 1 | a real hard disk could ask for more, and not have it | 40 MiB of an array mattered |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The array is cut under data | only before LUKS exists, by the question of disko | the unit test of the script |
| One copy while a leg is copied again | as for any disk replaced | none |
| Two fast disks of different size | the smallest leg counts | `disks-halves` |

## Confirmation

- `disks-partner`: the room and the journal of each leg hold 64 MiB together, then a leg with 64 on a server that runs, and
  after a restart; the unit tests.

## Critique

- "The remedy passes the memory, unsaid": accepted, said above. "The smaller of two fast disks gets no room": accepted,
  cured.

## Consequences

- No confirmation of the sizes is waited for before the first server.
- A disk that replaces one takes the size of 0253 again.

## Revisit when

- A large file on a real hard disk as partner is under a quarter of what it writes alone: give its leg more.
