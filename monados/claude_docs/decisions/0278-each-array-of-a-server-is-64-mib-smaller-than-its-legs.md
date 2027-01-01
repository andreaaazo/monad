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

ADR 0253 gives each leg, the part of an array on one disk, a journal of 8 MiB. Two of its lines change here: an array
refuses a leg with a larger journal; so the size waits for the user before the first server. A real hard disk as partner
may want more: the simulated one writes a large file at 0.57 of the speed with 64 MiB, and counts no seeks.

## Drivers

1. Reversible (principle 17): a size chosen on simulated disks can change on a server with data.
2. Lightweight: 256 MiB of memory for the whole role (spec S18).
3. Essential only (principle 10).

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo: the array fills its legs | btrfs, LUKS, then the array made smaller by hand; out of order it cuts the data (not tried) | 8 MiB a leg | nothing |
| **64 MiB left in each leg** | one leg at a time, by hand, server on | the same; a leg given 64 takes the role past 256 from three disks, one given 32 from seven (computed) | one function at the format, 64 MiB of each array |
| 32 MiB of journal now, for a hard disk as partner | up to 32 | past 256 from seven disks (computed) | a size for each kind |

## Decision

- Chosen: 64 MiB left, and 8 MiB of journal on every leg, as 0253.
- Why it wins: 1. A larger journal on the partner's leg gives the speed back: 0.89 with 32, 1.00 with 64 (run
  53160985859, six runs). It loses on 3, for a few lines.
- Details: `claude_docs/code/modules/disks/format.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | three layers to shrink, in order | – |
| 32 now | 2 | past 256 MiB from seven disks; its speed under the 0.90 set before | a real hard disk loses more than the model |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The array is cut under data | only before LUKS exists, by the question of disko | the unit test of the script |
| One copy while a leg is copied again | as for any disk replaced | none |
| Two fast disks of different size | the smallest leg counts | `disks-halves` |

## Confirmation

- `disks-partner`: the room, then a leg with 64 MiB on a server that runs, and after a restart; the unit tests.

## Critique

- "The remedy passes the memory, unsaid": accepted, said above. "The smaller of two fast disks gets no room": accepted,
  cured.

## Consequences

- No confirmation of the size is waited for before the first server.
- A replaced partner takes 8 MiB again.

## Revisit when

- A large file on a real hard disk as partner is under a quarter of what it writes alone: give its leg more.
