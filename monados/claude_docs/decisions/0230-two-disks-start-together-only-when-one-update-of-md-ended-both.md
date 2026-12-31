<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0230. Two disks start together only when one update of md ended both

- Status: Accepted
- Date: 2026-12-31
- Area: `modules/disks`
- Decided by: the manager session, on the user's delegation

## Context

- The start left the fast data to mdadm, which compares counters and places, never numbers: it joins two halves in 4297 of
  280000 random stories, and on real md. The system did in 8: legs that list each other by number, 1 apart at most, and md
  gives a number from 2 up again.
- This ADR wins on mdadm for the fast data, and behind the program, in 0144.
- Design: `claude_docs/reports/designs/2026-12-31-a-start-that-never-joins-two-halves.md`.

## Drivers

1. No write lost, a constraint of the user.
2. No good disk left out.
3. Essential (principle 10), native (8).

## Options

280000 stories, 82214 good pairs.

| Option | 1: stories that join | 2: good pairs parted | 3 |
| --- | --- | --- | --- |
| Status quo | 4297, and 8 | 0 | nothing |
| Numbers given once | 0 | 70691 | 1 line |
| **One update: counter, second, places** | 0 | 2615, each by a cut between two superblocks | 5 lines |
| The same, or 1 apart and one counter in both bitmaps | 2 of 900000 with 4 disks | 0 | 10 lines, a block more read |
| The same, no second before the array was made (`ctime`) | 0, a clock that never moves too | 1323 of 1931, clock dead, no network; 153, mended by it; 370, not until the next start; 34 without | 3 lines |
| The roll, or a mark of ours | not counted | none | the keys at each start, or a format |

## Decision

- Legs that list each other start together with numbers 0 and 1, as before; or with one counter, second and list of
  places.
- A good pair that a cut parted starts from one disk; the other is copied again, and `status` says why.
- `monad-arrays` judges the fast data too, and `replace` its own start of them. When the program fails, the start takes the
  legs that mdadm shows written last by one update, then each alone.
- Why it wins: driver 1. It loses on 2 by a cut of milliseconds, beside a disk replaced or back.
- Details: `claude_docs/code/modules/disks/together.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | the table, real md | md gave each number once |
| Numbers given once | 2 | the table | no disk were replaced |
| The bitmaps | 1 | a half cut after them, beside one that ended there | they held the second |
| `ctime` | 2 | such a server copies a disk at each start; made with a clock ahead, any server does | a dead clock were told otherwise |
| The roll, a mark | 3 | it is inside the system; ADR 0204 | such cuts were common |

ADR 0226 refused one second and count to let a spare in. Here they only refuse more than before.

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Two halves share all three: both clocks dead and no network, on disks already replaced | accepted | stories: 0 of 280000, 1 with a clock that never moves |
| A kernel writes otherwise: good pairs part | none | `disks-spares`, whose later numbers start whole |

## Confirmation

- `halves_test.go`, `choose_test.go`, `replace_test.go`; `test-disks-arrays`; `disks-spares`.

## Critique

- "The bitmaps join two halves", by two critics apart. Accepted: they went.

## Consequences

- In stories half of the disks so parted wait for `keep`; the fast data stay closed meanwhile, and the installer stops.
