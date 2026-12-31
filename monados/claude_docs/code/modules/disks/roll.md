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
  bitmap, which md moves at a write of a whole array only. To give a number away takes three updates (a disk leaves, one
  is added, it takes a place), and md merges two at most (`md_update_sb`): 2 is refused.
- `Events Cleared` of the leg in use lies between the two: past them, that one was whole with another.

One lost within seconds of a start, or of the end of a copy, is further than 1, as md had not yet written the moment: it
stays out.

## The roll

`/var/lib/monad-disks/<array>-roll`, `program/internal/sets/roll.go`: the `Device UUID` of each leg that the array has,
spares too. mdadm draws it at each add (`write_init_super1`), so a disk added again is another one. Two halves, each whole
again with other disks, may stand at one count: only the roll tells them apart.

- `add` writes it before `--add-spare`, without the other legs that are out, and after it, with the new identity: so
  `join`, `replace`, `keep` and the return all do. When the first write fails, nothing is added. It still names the leg
  that enters when it did before, or an add that fails would take its proof away.
- `return-disks` writes it again when the array is whole, or has a leg that the roll lacks, as after a cut between the
  two. A server from before it starts with none, and gets it at its first whole start.
- **`since`**: at a reduced start it also keeps `Events Cleared` of the legs in use. Moved at the next one, the array was
  whole meanwhile with a leg that no roll has, by an `mdadm` by hand or an older version: the roll starts again from the
  legs in use. A stale bitmap moves it too (`md-bitmap.c`), which only shortens the roll.
- A leg of the array that does not read voids it for that run: the journal says so, and an old disk may stay out.
- The legs are those of sysfs, asked at once: an undeclared one counts too, a faulty one does not.

## A spare

It stays out when a copy on it may have been cut (ADR 0129): it lists a free place (`R`: held twice), or its bitmap is not
all marked, as `mdadm` writes it (`write_bitmap1`) until md writes its own (`md_start_sync`). A new disk that a power cut
stops before its place lists one too.

- The free place does not count when a whole leg in use vouches (`Vouches`): its number is 0 or 1, never given again, and
  the spare lists it, so it has no write of its own.
- The bitmap always counts: part of a copy may be the last good one of a block that the disk in use no longer reads
  (`read.md`), and no read goes before a spare.
- Beside later numbers alone both signs hold, and the journal gives the command. That one update of md wrote both, by its
  second and count, does not prove it: two halves whose clocks restart may share both (a story loses a write, ADR 0226).

## Tests

- `halves_test.go`: each fact at its edge, 2 past refused, which no story tells from 1; one second and count.
  `stories_test.go`, `cut_test.go`: a rule without one fact loses a write.
- `roll_test.go`: when it is written, what voids it, a cut around an add; a spare cut before its place.
- `disks-spares`: a second return, beside numbers 3 and 4; a number given to another, three times, each 2 past or more;
  a cut before the place, beside 0, where it comes back, and beside 2.

## Open points

- `since` guards from the first reduced start on: a disk added by hand, whole and gone in the very run in which the old
  disk left, is not seen. No story of 2800000 lost a write by it: accepted.
- The roll of `md_fast` is in the system, maybe of another half. To lose a write, that system must have missed the adds on
  both halves of the fast data, and these stand at one count: accepted (ADR 0204).
- Of two old disks at once, the first that enters voids the second, which waits for `keep`.
- A real disk, and dm-integrity under these cuts: not tried.
