<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The trials of a start that never joins two halves, 2026-12-31

## Real md

A NixOS VM of `flake.lock`: Linux 6.18.71, mdadm 4.6. Each leg of 40 MiB: a file, a loop device, `dm-linear` (where the power
goes), dm-integrity (crc32c, 4096-byte sectors, its journal, as a server), and above it a table that can hold back the 8
sectors of the superblock. Arrays by the words of `server.nix`, with a bitmap chunk of 1 MiB. A power cut: both `dm-linear`
suspended, the two files copied, the copies opened through dm-integrity, which replays its journal, and read.

*Same*: one counter, and the same second and places. *Apart*: counters 1 apart, the bitmaps at one counter.

| Trial | Result |
| --- | --- |
| Two legs with numbers 3 and 2: running, stopped, started with nothing written | same, each time |
| 4 cuts with the superblock of one held back 1.5 s | apart, 4 of 4: the seconds 0 to 4 apart |
| 2 cuts with the bitmap of one held back | same, 2 of 2: no superblock moves before both bitmaps are written |
| 4 changes asked at once, 3 times, one superblock held back 1 s | the counter moves by 3 for the 4; 12 cuts meanwhile, all apart |
| 120 cuts at random, under writes, a spare that comes and goes and forced updates, 252 updates in 23 s | same, 120 of 120 |
| The same, one superblock 30 ms later than the other, 203 updates | 91 same, 29 apart |
| One counter with another second or places | never, in 258 cuts |
| Two halves, numbers 3 and 2 on both, brought to one counter; `mdadm --assemble --run` of one leg of each | "started with 2 drives", `degraded` 0, `idle`: 24 blocks of 4096 bytes differ, and still do after |
| One leg that ran alone, number 0, beside one whole again with a new disk, number 1, at one counter | "has wrong state in superblock, but … seems ok", then started with both |

In one more run the two halves were written in the same second, as nothing restarts between them there: the rule would join
them. On a server a start stands between two halves.

## The kernel

- `md_update_sb` (`md.c`) sets `utime` and `events` once, then `sync_sbs` writes both, and the places of every leg, in each
  superblock (`super_1_sync`). It writes the bitmap of each leg and waits (`bitmap_update_sb`), then the superblocks.
- Each leg with a place is written at each update: `sb_events` starts at 0 at each assembly, and `can_decrease_events` too, so
  no superblock keeps an older second at the counter of the others.
- `super_1_validate` takes a leg with the counter of the others by its own places, and one a step behind by those of the
  newest. mdadm (`Assemble.c`) looks at the place, never at the number.

## The stories

`stories_test.go` of `program/internal/halves`, 40000 seeds for each of seven shapes, Go 1.27.5. The power goes in one update of
32. A clock moves by 0 or 1 second at an update, and starts again from 0 at one start in four. At the end each two whole disks,
replaced ones included, are offered alone. A story counts once.

| Rule | Stories that join two halves | With 2 disks and 2 places | Good pairs parted, of 82214 | With 2 and 2, of 3866 |
| --- | --- | --- | --- | --- |
| mdadm and the kernel, which chose the fast data | 4297 | 129 | 0 | 0 |
| numbers, and counters 1 apart: the system | 8 | 0 | 0 | 0 |
| only numbers given once | 0 | 0 | 70691 | 2631 |
| one counter | 1 | 0 | 2615 | 79 |
| one `Events Cleared` | 5 | 0 | 2518 | 187 |
| one counter and second | 0 | 0 | 2615 | 79 |
| **one counter, second and places** | 0 | 0 | 2615 | 79 |
| the same, a clock that never moves | 1 | 0 | 2615 | 79 |
| the words of mdadm, when the program fails | 3 | 0 | 3150 | 122 |

- Of the 2615, 1252 come back alone by the rule of the return; of the 79, 45.
- With the power gone in one update of 6: 4094, 6 and 0 stories, for mdadm, the system and this rule. A critic found 0 in
  1539384 more.
- **The bitmap as a proof failed**: with one counter in both bitmaps let in too, no pair was parted, and 2 of 900000 stories
  with 4 disks and 2 places joined halves (two critics, apart): one half was cut after its bitmaps, the other had ended at that counter.
