<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Which disks ran together to the end

By what two legs start as one mirror (ADR 0230): `halves.Choose`, of `program/internal/halves`. md copies nothing between
legs that a start names together, so two halves joined run as a whole mirror whose data differ (real md). Who asks:
`choice.md`; *half* and *leg*: `halves.md`.

## The proof

Each lists the other by its number, and one of these holds:

- both have a number that md gives once, 0 or 1, and their counters are 1 apart at most;
- **one update of md wrote both last**: one counter, one second (`Update Time`) and the same places in each superblock.
  `md_update_sb` sets the three once for every leg (6.18.71). Two halves run in turn, a start of the server between them, so
  they share a second only by a clock that restarted, and by chance.

One number given again is enough to deceive the counters: a leg that a cut left one update behind goes on from there.

What proves nothing:

- counters 1 apart, with the same counter in both bitmaps: a cut leaves a good pair so, and a half too, when it is cut between
  its bitmap and its superblock;
- `Events Cleared`, which md writes late, and may raise;
- the `Device UUID`, as a leg says its own alone, and the roll (`roll.md`), inside the system, still closed.

## A good pair that a cut parted

A cut between the two superblocks, written at the same moment, leaves them 1 apart. With numbers 0 and 1 they start together.
With a later one, nothing tells them from two halves: one starts, the other is copied again by `return.md` when the roll
proves it, or waits for `keep`. The fast data stay closed until the copy begins, and the installer stops (exit 65).

- How often: two updates for each burst of writes, times the lag between the two disks. Beside a hard disk, about one cut in a
  hundred (reckoned: 30 ms, a burst each 5 seconds); beside equal NVMe, none of 120 on real md.
- The start notes, in `/run/monad-disks-behind`, each leg at most 1 apart from all those in use, and 1 from one of them, with
  their `Array State`: so not a disk that md threw out, nor a good one cut as a place changed (stories: 86 of 1152).
  `status` says it while that disk is copied, out or set aside (`trailed`, `eitherWay`, `health.go`), and that two halves can be
  so too. When it enters a second time the note goes (`strike`, `join.go`).

## Who follows it

- The system and the fast data (`choice.md`); the installer, by `--newest`.
- `replace`, and its unit, when they start a closed `md_fast` (`mates`, `replace.go`): it says which one stays out, and stops
  when a superblock does not read.

## Tests

- `halves_test.go`: each fact at its edge. `stories_test.go`, `choose_test.go`: a clock that restarts, cuts between the
  superblocks. At the end each two disks are judged: never joined when their data differ, never parted when one update wrote
  both. Three seeds pass for one by the numbers and counters alone.
- No story needs the places: they hold when a clock stands still.
- `replace_test.go`: a half beside the disk left. `main_test.go`: what `status` says of a disk 1 apart. `disks-places`: two halves that count alike, of both arrays.
- Real md, with dm-integrity: the trials of `claude_docs/reports/designs/2026-12-31-a-start-that-never-joins-two-halves.md`.

## Open points

- Two halves with one counter, one second and the same places start as one: only with both clocks dead and no network, on
  disks already replaced. Accepted (ADR 0230).
- A kernel that numbers or writes otherwise: `disks-places` sees it only for a clean stop.
