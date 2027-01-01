<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The monthly reads of a server's disks

`modules/disks/upkeep.nix`, and `record-scrub` and `check-array` of `monad-disks`: each month all that the disks hold is
read, so that damage is found while a good copy is there.

## What runs

- Each month `btrfs-scrub@` reads `/` and each set; `record-scrub` keeps the
  result: btrfs's is root's.
  - A scrub is full when it exits 0 or 3 (a block with no good copy) with every disk in the
    btrfs: it exits 0 without one, 3 with one pulled (trial).
  - A cut one keeps the last date; a power cut, or one by hand, records nothing.
- A scrub reads one copy of md: each month `monad-disks-md-check@` reads both.
  `KillMode=mixed`, or a stop kills its `tee` to md (`unit.c`, 262.2).
  - A check is full when `sync_max` is `max` again, reset at the
    end (`md.c:9916`), with two disks: a reduced mirror reads nothing.
  - Copies differ where md drops a TRIM: an HDD (`raid1-10.c:125`). Bad blocks: `disks/bad-blocks.md`.
  - 64 KiB that no copy reads whole cut every check, and no spare enters until a disk
    is added or a reboot (`raid1.c:2315`): the journal names the `dd` (trial).
  - `join` and `replace` refuse during one, and drop its date when they add a copy.
- Timers elapse together; md sees none below dm-integrity (`md.c:2532`): a slice runs each alone;
  `After=` waits for no scrub. They have no limit of starts: systemd counts each try of one that
  waits, and dropped the fifth of five short reads (`service_test_startable`, `service.c`, 262.2).
  - `monad-disks-asked@` dates the stamp 1970, the read, beginning, now: one waiting at a stop is
    asked again, one that crashes the machine not. Workaround: its path (`timer.c`).
  - One that hangs holds the others: told after 35 days.

## What it leaves to a service

- A scrub reads at most 200 MB/s of each disk, as md holds its checks by itself (`md.c:133`, 6.18.71).
- With no `--limit` it takes all a disk gives: a service beside it kept 0.17 of its operations, and lost none with the
  scrub held at half of the disk, one of 200 MiB/s (CI, one pair). Beside a check, which takes all of such a disk, it kept
  0.32, and 0.73 at half. A faster disk, where 200 is less than half, was not tried, nor a service on a hard disk.
- The speed goes by the command: `btrfs scrub start` undoes one written in sysfs, and puts the old one back at its end
  (`cmds/scrub.c`, 7.3), so a replace, which obeys it too, is not held.
- It costs hours: 4 TB of an SSD, full, take 5.6, not 2. A hard disk gives no more than the limit: 12 TB take 17, with
  it or without, so the read does not end in the night (computed).
