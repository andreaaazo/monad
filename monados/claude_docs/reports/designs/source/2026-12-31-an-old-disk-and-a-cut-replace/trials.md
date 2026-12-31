<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The trials of an old disk and a cut replace, 2026-12-31

`E` is `Events` of a superblock, at byte 200; `C` is `Events Cleared` of its bitmap, at byte 32 of the block after it.

## Real md

A NixOS VM of `flake.lock`: Linux 6.18.71, mdadm 4.6. Legs of 64 MiB, `dm-linear` on loop devices in a tmpfs; arrays by
the words of `server.nix`, with a bitmap chunk of 1 MiB. A disk dies by `dmsetup wipe_table --noflush`; a power cut is the
legs as they are on the disk at that moment, put back after the stop. A Python script reads the raw blocks.

| # | Story | Result |
| --- | --- | --- |
| 1 | A number 0, B back as number 2. A dies as it runs, after 0 to 20 writes, with and without a restart before: 14 times | `E - C`: 0 (six times), 1 (four), 2 (three), 21; `C` of B between the two each time. The 2 and the 21: A died within 2 seconds of a start or of the end of a copy, before md wrote `C` on the disk (5 seconds) |
| 2 | The same, A absent at a start: 6 times | 0 or 1 |
| 3 | A goes on alone, by a start or by `--fail`; C, blank, is added and takes number 2; the copy is cut; B then runs alone: 8 times | A lists number 2 at the place of B each time; `E - C` 5, 7, 8, 10, 5, 7, 8, 8 |
| 4 | The same, the copy whole, with and without a write after: 8 times | `E - C` 1 in seven, and `C` of B is 21 to 45 lower; 20 in the one with no write |
| 5 | A blank disk is added while `sync_action` is `frozen`, then a cut: 3 times, beside number 0, then 2 | the new disk: spare, `A.`, 63 chunks of 63 dirty; its time and count are those of the disk in use, 3 of 3; its data start with zeros |
| 6 | A cut 0 to 20 ms after an add: 12 times | the new disk has its place each time |
| 7 | A spare gives its place back by `--replace`, then a cut before it is added again | it says a place; number 0 vouches for it; the count and moment do not |
| 8 | A third disk takes the place of A, and is whole | `C` of B is 23 past that of A: A is not proven |
| 9 | A cut 0 to 30 ms after an add, then `--assemble` with no `--run`: 30 times | it starts, each time |
| 10 | The disk in use says that the new one has a place, the new one does not | "assembled from 1 drive - need all 2 to start it (use --run to insist)"; with `--run`, started |
| 11 | B leaves and is added again, its old superblock still there; then a restart | a new `Device UUID` at the add, the same after the restart |

## The stories

A scratch copy of `program/internal/halves`, Go 1.27.5. What the model of the repository lacked, and has now:

- The counter moves as `md_update_sb` moves it: one step back when a whole array goes clean, one ahead otherwise; `C`
  moves at a write of a whole array, and reaches the disk at an update, or by chance before.
- A write that comes as a disk is added goes dirty in the update of the add.
- At one start in three a disk that a person replaced is declared again, in the place of another.
- The record of the running system is data of the array: a copy brings it.
- A spare whose copy never began can hold new writes.

A story loses a write when a return erases its only copy. The shapes: 2 disks of 2 places, 3 of 2, 4 of 2, 3 of 3, 4 of 3.

| Rule for a disk that had a place | Stories | Lost by such a disk | Lost by a spare |
| --- | --- | --- | --- |
| today | 500000 | 0 | 34 |
| **the three facts** | 2000000 | 0 | 145 |
| no record | 500000 | 18 | 35 |
| no limit on `E - C` | 500000 | 2111 | 40 |
| `C` of the disk in use not between | 500000 | 319 | 35 |
| the disk in use not listed | 500000 | 2081 | 36 |

- One add in four typed by a person, with no record: 0 of 300000.
- The first rule had no record, but asked that every other disk be back and every place listed: 1 of 2000000. On each
  half a person had replaced the other disk; the two taken out were declared again, at one count.
- The losses by spares are those of ADR 0129: 7 in 100000, as today.

What stays out with nothing of its own, in 40000 stories of a server that writes after each event, no replaced disk back:

| Disks, places | Today | The three facts | A list on each leg |
| --- | --- | --- | --- |
| 2, 2 | 5638 | 2887 | 2547 |
| 3, 2 | 37406 | 33895 | 27827 |
| 4, 2 | 105938 | 102081 | 91799 |
| 3, 3 | 32392 | 30366 | 17307 |

Most of the rest ran alone and wrote nothing, which no real server does.

Spares, 120000 stories: left out with nothing of their own 90694 today; 29940 as a number 0 or 1 vouches; 25961 with the
last moment too. In 280000 stories neither fact let back a spare with a write of its own. The model gives each update its
own time: a clock that restarts is not in it. With no look at the clock, by count alone, 5 of 140000 lose one (a critic).

No LUKS header where the data start, as a sign that no copy began: 33 of 200000 stories lose a write, against 17.
