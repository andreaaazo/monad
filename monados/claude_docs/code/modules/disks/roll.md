<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Who was in an array, and until when

What lets a disk back beside one with a number above 1, which md may have given to another (ADRs 0204, 0226; the rule:
`return.md`; words: `halves.md`).

## A disk that had a place

`Return` lets it back when all of these hold:

- **the roll names it**;
- it lists the leg in use as active, by the number that this one has;
- **it went no further than its last whole moment**: `Events` of its superblock at most 1 past `Events Cleared` of its
  bitmap, which md moves at a write of a whole array. To give a number away takes three updates (a disk leaves, one
  is added, it takes a place), and md merges two at most (`md_update_sb`): 2 is refused.
- `Events Cleared` of the leg in use lies between the two: past them, that one was whole with another.

One lost within seconds of a start or a copy is further than 1: its moment was not written yet.

## The roll

`/var/lib/monad-disks/<array>-roll`, `program/internal/sets/roll.go`: the `Device UUID` of each leg that the array has,
spares too. mdadm draws it at each add (`write_init_super1`), so a disk added again is another one. Two halves, each whole
again with other disks, may stand at one count: only the roll tells them apart.

- `add` writes it before `--add-spare`, without the other legs that are out, and after it, with the new identity: so
  `join`, `replace`, `keep` and the return all do. When the first write fails, nothing is added. It still names the leg
  that enters when it did before, or an add that fails would take its proof away.
- `return-disks` writes it again when the array is whole, or has a leg that it lacks, as after a cut between the two.
- **`since`**: at a reduced start it also keeps `Events Cleared` of the legs in use, 0 too. Moved at the next one, the
  array was whole meanwhile with a leg that no roll has, by hand or an older version: the roll starts again.
- **A raised moment** (`parting`): after a cut that left the bitmap behind the superblock, md gives `Events Cleared` the
  count of the start (`md-bitmap.c`). So when that of the legs in use is not below their count before the start
  (`monad-disks-ran`), the names count only for a disk last written at that very second and count, as in a clean stop.
  The roll keeps both beside `since`; with no line there, it starts again.
- A leg of the array that does not read voids it for that run: the journal says so, and an old disk may stay out.
- An undeclared leg counts too, a faulty one does not.

## A spare

It stays out when a copy on it may have been cut (ADR 0129): it lists a free place (`R`: held twice), or its bitmap is not
all marked, as `mdadm` writes it (`write_bitmap1`) until md writes its own (`md_start_sync`). So does a new disk
cut before its place.

- The free place does not count when a whole leg in use vouches (`Vouches`): its number is 0 or 1, never given again, and
  the spare lists it.
- The bitmap always counts: part of a copy may be the last good one of a block that the disk in use no longer reads
  (`read.md`).
- Beside later numbers alone both signs hold, and the journal gives the command. That one update wrote both, by its second and
  count, proves nothing: two halves whose clocks restart may share both (ADR 0226).

## Tests

- `halves_test.go`: each fact at its edge, 2 past refused, which no story tells from 1; one second and count.
  `cut_test.go`: without any one fact, the raised moment too, its own story loses a write.
- `roll_test.go`: when it is written, what voids it, a cut around an add; a cut spare.
- `disks-spares`: a second return; a cut before the place; a number given to another, where the limit and the raised
  moment each hold the disk out: a wrong limit alone stays green (VM).

## Open points

- `since` guards from the first reduced start on: a disk added by hand, whole and gone in the very run in which the old
  disk left, is not seen (accepted: no story lost by it).
- The roll of `md_fast` is in the system, maybe of another half: a loss wants the adds on both halves of the fast data
  missed there, at one count (accepted, ADR 0204).
- The first old disk that enters voids a second one, which waits for `keep`.
- Not tried: a real disk, dm-integrity under these cuts.
