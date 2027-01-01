<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# An unread disk is not a blank one

Decision: ADR 0118.

- The tools that say "blank" hide a read error. With one unreadable sector at 0, at 4096 or at
  the very end, `wipefs` prints nothing and exits 0, and `blkid` finds nothing, of a disk that holds
  btrfs, GPT or LUKS (trial, util-linux 2.42.4: `superblocks.c:416`, `wipefs.c:412`).
  `cryptsetup isLuks` says no when the first header does not read, with the second one good (trial).
- `readable.nix` builds `monad-disk-readable <device>…`: it reads the first and the last 8 MiB of
  each, past the page cache (`iflag=direct`). These tools look at no more: 4 MiB and 4 KiB at the
  start, 1.5 MiB at the end, the same from 64 MiB to 3 TiB (trial).
- A block that does not read, no answer in 60 seconds, or no size: it exits 74, names the
  device and, by `lsblk`, the disks under it, and says what to do.
- Its limit holds the opening too: `timeout --signal=KILL` kills the shell that reads and itself
  (`timeout.c`, coreutils 9.12). A read stuck in the kernel outlives every signal: it is left
  behind, and holds no pipe of the caller, or `monad-disks` would wait for it (trial).

## Who runs it

- `join`, `replace` and `stick`: on the disk, before they claim it and before `wipefs` or `sfdisk`; on each partition of a
  disk cut in its format, before its `wipefs` is believed; on a leg that is open and out of its array, before they look
  for its superblock.
- Each disk of every layout, on every declared disk: a format, which writes one disk after
  the other, stops before the first when one does not read.
- Then each hook before a choice of disko, on the place it writes: `isLuks` before `luksFormat`,
  `blkid` before `mkfs.vfat` and `mkfs.btrfs`, with `-f` for the system. A unit test walks every
  layout, and names the place without it; `test-disk-readable` runs the format of a cloud server.
- The hooks of the server: before the signature of integrity, before `--add-spare`, and before the
  assembly of an array that does not run, which disko creates when none is there.
- A btrfs set reads each of its legs: `mkfs.btrfs` writes them all.

## What it cannot promise

- An install erases first: disko wipes the signatures of every disk before any hook runs.
  So the message says "not formatted", and never that nothing was written.
- A bad sector inside a partition is found when its turn comes, with the partitions before it
  formatted already.

## To use the disk anyway

- `blkdiscard --force --zeroout <disk>`, as the message says: a disk writes its bad sectors again
  elsewhere, and reads after it. `--force`, or it stops on what it cannot read; it skips the
  check that the disk is not in use too, so the message gives it only when `lsblk` shows disks
  and partitions with nothing opened or mounted on them.
- The installer erases first, but `wipefs` writes over no bad sector: a disk with one at its ends
  stops there too.

## Open points

- A bad sector between the ends is not looked for: nothing takes the disk for blank by it.
- The installer shows an unread disk as one with no partitions, and reads none before it erases.
