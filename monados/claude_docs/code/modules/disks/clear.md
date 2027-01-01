<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What the format closes and wipes first

Why: ADR 0284. The format itself: `claude_docs/code/modules/disks/format.md`.

## How it works

- `script.nix` gives disko's options `_legacyDestroy` and `_destroy` our program, `monad-disk-clear` of `clear.nix`, with each
  disk to erase and the names that the layout makes in `/dev/md` and `/dev/mapper`. So no script of a host runs disko's
  `disk-deactivate`: that of the workstation, of a server at home, of a cloud one, of `test:host`, nor one typed by hand.
- It acts by paths of the kernel, never by the name of a group, and calls no tool of LVM or ZFS:
  1. it shows every disk, for the log;
  2. it refuses a device that is on a disk that stays too;
  3. it frees what stands on the disks from swap and mounts, then closes it, children first: `dmsetup remove`, `mdadm --stop`.
     A btrfs of more disks is mounted by one, and holds all. `lsblk --raw` prints an array under each of its disks
     (util-linux 2.42.4, `lsblk.c`), so the list read from its end has children first; each is released and closed once;
  4. it looks again, and refuses what is open or used, and a name of the layout that another disk has, as `format` would write
     there;
  5. it claims each disk, by a table of the device mapper that never starts: the kernel refuses it while a part is held. That
     finds a btrfs mounted by its other disk, which `lsblk` does not show;
  6. it wipes the signatures of each partition twice: first without `--force`, the last net, since the kernel then refuses one in
     use; then with it, or a table inside a partition stays, and a new start partition at its place is not formatted (trial);
     last those of each disk, and its boot code.
- It ends with 117 when it refused, before the first wipe and for nothing else. No other program of the format ends so, and
  the installer then says that no disk was erased. A server in the cloud ends with 4, and the PC says how to start again. Any later
  stop says that the erase began.

## What to know

- Each refusal says its cure. A restart cures the use: the ISO starts no array, no bcache and no mount of an old disk. A device
  on a disk that stays is refused before, at the question (`shared.md`).
- At home the key stick is written before the format, so the words say that what it held is lost.
- `wipefs --types none` wipes all, and `--no-act` opens to write: udev then reads the table again (trials).
- disko wiped what an array held before it stopped it. Ours does not: each array is on dm-integrity, whose format writes zeros
  (a unit test).

## Tests

- `disks-cleared`: a group `data` on a disk that stays, beside `data_`, `_data`, `data.`, `data+`, `my_data`; two groups of one
  name; a `dd` copy; all that can stand; each refusal. Red with disko's program from the first.
- `test-disk-clear`: a wipe that fails does not end with 117; a swap met under two disks is turned off once. `erase_test.go`:
  what each end says.

## Open points

- The key stick could be written once the disks are known to be free: today a refusal costs the key that it held.
- A disk whose table alone was wiped by hand: its old parts are not seen, and the new table shows them again. An old LUKS at the
  same place is not formatted, and its opening fails after the erase began. The same command typed again cures it (read).
