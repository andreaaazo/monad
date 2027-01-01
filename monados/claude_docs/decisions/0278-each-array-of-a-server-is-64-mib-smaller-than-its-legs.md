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

ADR 0253 gives each leg, the part of an array on one disk, a journal of 8 MiB, and 32 to the fast data on a hard disk. A
leg with a larger journal is smaller, and its array refuses it. And a real hard disk may want yet another size: the
simulated one counts no seeks.

## Drivers

1. Reversible (principle 17): a size chosen on simulated disks can change on a server with data.
2. Lightweight: 256 MiB of memory for the whole role (spec S18).
3. Essential only (principle 10).

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo: the array fills its legs | btrfs, LUKS, then the array made smaller by hand; out of order it cuts the data (not tried) | 8 MiB a leg | nothing |
| **64 MiB left in each leg** | one leg at a time, by hand, server on | the same; a leg given 64 takes the role past 256 from three disks (computed) | one function at the format, 64 MiB of each array |
| 24 MiB left, what 32 needs | never past 32 | the same | the same function |

## Decision

- Chosen: 64 MiB left beside a journal of 8, so that each leg can have 64 in the place of its own. The leg of 32 keeps 40,
  and it is enough.
- Why it wins: 1. The partner's leg on a hard disk writes a large file at 0.89 of today with 32 MiB, and at 1.00 with 64
  (run 53160985859, six runs). It loses on 3, for a few lines.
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
