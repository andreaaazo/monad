<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The read before a disk comes back

Before a copy erases an old disk, `monad-disks read-disks` reads all that the disks in use hold: a block that no longer
reads there may read only on the old one (ADR 0139). In `program/internal/sets`: `read.go`, `scrubbing.go`. The fast data,
closed meanwhile: `opening.md`. Design, its increments 1 and 2:
`claude_docs/reports/designs/2026-12-26-the-read-before-a-disk-comes-back.md`.

## How it works

- `monad-disks-return` adds the spares, as they hold nothing. With two whole disks in use it adds any disk: md takes a
  block that does not read from the other (`fix_sync_read_error`).
- For a disk that had a place, with one whole disk in use, it starts `monad-disks-read`, which no target wants and
  nothing waits for.
- The unit judges each old disk by the rule of `return.md`, reads, judges again from a fresh superblock, adds it. It
  drops its record just before `--add-spare`.
- It reads 17 MiB by `dd`, past the cache: the header of LUKS and the start of btrfs, which a scrub skips. Then all of
  btrfs, by `BTRFS_IOC_SCRUB` on 16 GiB at a time, with the flag that writes nothing.
- A part counts once its call ended with nothing lost, and the disks in use are the same before and after: with two,
  md reads from either.
- The record, `/var/lib/monad-disks/<array>-read.json`, holds the disks, the day, the parts read and those that lost a
  block, and how it ended. Other disks or a day in the future void it; after 7 days all is read again. A restart reads
  only what is left, and again each part that lost a block.
- **Lost** is a block with no good copy, or a super block (`uncorrectable_errors`, `super_errors`, `malloc_errors`).
  `unverified_errors` is never set in 6.18. A tree of btrfs with no good copy ends the call instead, with `EIO` or
  `EUCLEAN`: that part is lost too.
- A block lost: it reads the rest, then fails, and says so whatever ends it; the leg of the old disk stays out,
  unwritten. The journal names files, not each when they are many (`scrub.c:1008`).
- The message names the leg, not the disk: another leg of that disk may be in use, so it says to leave it connected.
- A mark of md on the disk in use keeps the other out only until the read: after a clean one it lies in free space.
- It writes nothing on btrfs, so `ProtectSystem=strict` stands: with that flag the call asks no mount to write
  (`ioctl.c:3142`).

## With other work

- `join` and `replace` stop it, and drop its record, before they write. `look` stops it too, and keeps the record;
  it ends `look`, which holds the old disk (`look.md`).
- A scrub of the month that runs is stopped, its date kept; one that starts later waits (`After=`). One that a person
  began stops the read, which says how to end it.
- A stop asks the kernel to cancel, 0.14 seconds in the trial. It is no failure: the next start goes on.
- A swap file: a scrub skips its block groups and says nothing (`scrub.c:2821`). So a server of two disks or more takes
  none, and the unit refuses one that a person added.

## Tests

- `read_test.go`: each part, the record and what voids it, a disk that dies in the read or after it, each end of the
  call, a stop, a new disk. nix-unit: the unit, against that of the return; the swap file.
- `disks-read`: a bad block in a file. The old disk stays out, its checksum the same after a power cut, and the journal
  names the file.
  - The file deleted, a slow read: a cancel by hand is a failure and keeps the disk out, logins open, a scrub waits, a
    stop. Then the disk comes back whole. The fast data after it: `opening.md`.

## Open points

- `replace` measures a disk of md once the array runs: too small, it is refused with the read stopped, and its record gone.
- `status` does not say that a disk waits, nor how much is left, though the record holds it (increment 4).
- The message says that the journal names files, also when only the first 17 MiB did not read (increment 4).
- The read runs at the priority of any service, while a scrub of the month is idle: its weight on a start is not measured.
- Not tried: `EIO` of a tree in a VM; `EINPROGRESS` against a scrub of `btrfs` by hand on a real disk; a system of more than one part in a VM.
