<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The program of the disks of a server

Go, in `program/`; `read-disks`: `read.md`; `look`: `look.md`;
`monad-arrays`: `choice.md`. Tests: changes after `synctest.Wait`.

## How it works

- `monad-disks status` compares `/etc/monad-disks/layout.json` with the kernel, and each
  ESP's mount, for any account. btrfs counts a repaired block as lost, so each error is a
  fault until a scrub and a reset, stored by the next write (trial); over md each
  disk in use is named. Exit 3: ADR 0074. Words: `disks/status.md`; legs: `disks/names.md`.
- Each month `btrfs-scrub@` reads `/` and each set; `record-scrub` keeps the
  result: btrfs's is root's.
  - A scrub is full when it exits 0 or 3 (a block with no good copy) with every disk in the
    btrfs: it exits 0 without one, 3 with one pulled (trial).
  - A cut one keeps the last date; a power cut, or one by hand, records nothing.
  - At most 200 MB/s of each disk, as md holds its checks by itself (`md.c:133`). With no `--limit` it takes all a disk
    gives: a service beside it kept 0.17 of its operations, and lost none with the scrub held at half of a disk of
    200 MiB/s (CI, one pair); at 200 a faster disk was not tried. `btrfs scrub start` undoes a speed written in sysfs, and
    puts the old one back at its end, so a replace is not held. A hard disk gives no more: 12 TB take 17 hours, with it
    or without (computed).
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
- `sudo monad-disks join <disk>`: a disk declared last and deployed enters its sets. The
  JSON gives its commands, from the hooks' strings and disko's LUKS settings, but
  `extraOpenArgs`.
  - First, it refuses a trial (`boot/confirm.md`), an update (`disks/turn.md`), a set not whole, at work or with
    undeclared disks; a disk in use, unread, signed or too small for md; a member open
    elsewhere; a wrong passphrase.
  - `sgdisk` runs in `udevadm lock`, or udev adds the partitions first, with no PARTUUID in `uevent`, for good when one
    is open as `sgdisk` reads the table (trial).
  - On btrfs: LUKS, the passphrase, `device add`, then two balances, data first: with
    no room it stops there (trial).
  - A canceled balance exits 0 (`cmds/balance.c`): `join` wants its `Done`. A mount resumes one.
  - For 90 s from the start, systemd waits to check and mount the new ESP, and unlock a btrfs disk. `join` and
    `replace` stop each just before the table, or `fsck` writes beside `mkfs` (CI).
  - Cut, it leaves devices open, the ESP mounted at the next start. The next closes them, asks
    `umount` and `wipefs`, partitions first: an old superblock returns.
  - A member not grown is added again.
  - Last, both mount the new ESP, and say that an older version starts without it, its data
    unmounted (VM).
- `monad-disks missing-from <version> <known>...`: the disks of the known versions that `<version>` lacks,
  spares too.
- `sudo monad-disks replace <old> <new>`: a blank disk, declared in place of a dead one
  and deployed, takes its copies, the data in use. Cut: `disks/resume.md`.
  - The deploy waits 90 s for the new ESP (trial).
  - It refuses as `join` does; also `<old>` there or declared, a btrfs that misses a second
    disk, whose place it could take, and, unmounted, one not open.
  - md is measured by `component_size`, once it runs: the dead disk may be the smallest (trial).
  - A spare that took the place gives it back; the dead LUKS is `<name>-old`. No space: `disks/room.md`.
  - It works through `/run/monad-disks/<set>`, mounted `degraded`: on a lost mount point, a
    command acts on the system's btrfs (trial).
  - systemd takes a LUKS whose file system cannot be read as not ready
    (`99-systemd.rules:35`), and unmounted the data (trial): a udev rule keeps what the
    disk held. `x-systemd.device-bound=no` does nothing: btrfs names `/dev/dm-<n>`.
  - btrfs tells udev of the old disk only (`volumes.c:2282`): without `udevadm trigger` the
    mount waits for the new one.
  - btrfs counts no block it cannot read (`scrub.c`): keep the old disk until
    `status` exits 0.
  - First it stops the scrub of each btrfs it copies, and drops its date. In one by hand the
    kernel refuses (`scrub.c:3112`), its cancel named.

## Open points

- `join` names a scrub with a disk missing, and keeps its date. No `dd` mends a
  page bad on both. A check stopped before its save is lost.
