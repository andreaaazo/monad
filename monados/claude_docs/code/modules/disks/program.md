<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The program of the disks of a server

`monad-disks`, in Go, in `program/`; `monad-arrays`: `choice.md`. In its tests, late changes follow `synctest.Wait`.

## How it works

- `monad-disks status` compares `/etc/monad-disks/layout.json` with the kernel, and each
  ESP's mount, for any account. btrfs counts a repaired block as lost, so each error is a
  fault until a scrub and a reset, stored by the next write (trial). Exit 3: ADR 0074. What it
  says, and in which order: `disks/status.md`; how it reaches each leg: `disks/names.md`.
- Each month `btrfs-scrub@` of nixpkgs reads `/` and each set, and `record-scrub` keeps the
  result: btrfs's own is root's.
  - A scrub is full when it exits 0 or 3 (a block with no good copy) with every disk in the
    btrfs: it exits 0 without one, 3 with one pulled (trial).
  - A cut one keeps the last full date; a power cut, or `btrfs` by hand, records nothing.
- A scrub reads one copy of an md mirror: each month `monad-disks-md-check@` reads both.
  `KillMode=mixed`, or a stop kills its `tee` to md (`unit.c`, 262.2).
  - A check is full when `sync_max`, a number before, is `max` again, reset only at the
    end (`md.c:9916`), with two disks: a reduced mirror reads nothing.
  - Copies differ where md dropped a TRIM, on an HDD partner (`raid1-10.c:125`).
  - 64 KiB that no copy reads whole cut every check, and no spare takes a place until a disk
    is added or a reboot (`raid1.c:2315`): the journal names the `dd` (trial).
  - `join` and `replace` refuse during one, and drop its date when they add a copy.
- `sudo monad-disks join <disk>`: a disk declared last and deployed enters its sets. The
  JSON gives its commands, from the hooks' strings and disko's LUKS settings, but
  `extraOpenArgs`.
  - Before it writes, it refuses a trial (`boot/confirm.md`), an update (`disks/turn.md`), a set not whole, at work or with
    disks not declared; a disk in use, unread, signed or too small for md; a member open
    elsewhere; a wrong passphrase.
  - On btrfs: LUKS, the passphrase, `device add`, then two balances, the data first: with
    no room it stops, the metadata untouched, until some is freed (trial).
  - A canceled balance exits 0 (`cmds/balance.c`), so `join` wants its `Done`. A mount resumes a cut one.
  - Cut halfway, it leaves devices open, `integritysetup`'s temporary one too. The next join closes
    them, then asks a `wipefs`, the partitions first: under a new table an old superblock returns
    (trial).
  - A member not grown is added again: a reboot changes the newest spare.
  - Last, as `replace` does, it reloads systemd and mounts the new ESP. Both say, once it is in a
    set, that a version from before starts without it, its data unmounted (VM).
- `monad-disks missing-from <version> <known>...`, for `boot/confirm.md`: the disks in use, spares
  too, of the known versions, that `<version>` does not declare.
- `sudo monad-disks replace <old> <new>`: a blank disk, declared in the place of a dead one
  and deployed, takes its copies, the data in use. Cut, it goes on.
  - The deploy waits 90 s for the new ESP (trial).
  - It refuses as `join` does; also `<old>` there or declared, a btrfs that misses a second
    disk, whose place it could take, and, unmounted, one not open.
  - md is measured by `component_size`, once it runs: the dead disk may be the smallest (trial).
  - A spare that took the place gives it back; the dead LUKS is `<name>-old`.
  - It works through `/run/monad-disks/<set>`, mounted `degraded`: on a lost mount point, a
    command acts on the system's btrfs (trial).
  - systemd takes a LUKS whose file system cannot be read as not ready
    (`99-systemd.rules:35`), and unmounted the data (trial): a udev rule keeps what the
    disk held. `x-systemd.device-bound=no` does nothing: btrfs names `/dev/dm-<n>`.
  - btrfs tells udev of the old disk only (`volumes.c:2282`): without `udevadm trigger` the
    mount waits for the new one.
  - No space, and why SYSTEM moves first: `disks/room.md`.
  - btrfs counts no block that it cannot read (`scrub.c`, v6.18): keep the old disk until
    `status` exits 0.
  - First it stops the scrub of each btrfs it copies, and drops its date, synced: none read
    the new disk. The kernel refuses in one by hand (`scrub.c:3112`), its cancel named.
- A disk put back: `disks/return.md`. `return-disks` reads each superblock once, for 15 seconds, with
  `dd iflag=direct`: md writes past the cache. A disk in use counts when `in_sync` before and after: md leaves that
  of a faulty one whole (`md_update_sb`). It names one that does not read, and fails when no other vouches.

## Open points

- `join` names a scrub with a disk missing, and keeps its old date. No `dd` mends a
  page bad on both. A check stopped before its save is lost.
