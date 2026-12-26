<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The start of a server

What `monad.boot.server` changes in `claude_docs/code/modules/boot.md`, by ADR 0095; its way back
is in `guard.md`, who writes in `confirm.md`.

## Files

| File | What it holds |
| --- | --- |
| `server.nix` | the assertions; what a failed start does |
| `menu.nix` | no menu of NixOS, `monad-boot-align-<n>` for each disk |
| `mirror.nix`, `mirror.sh` | what the hook runs; with `--align`, the unit |
| `grub/server.cfg` | the menu |
| `vm-test/{server,parts}.nix` | `test:slice`: `boot-each-disk`, `boot-server`, `boot-parts` |

## How it works

- `server.partitions`, set, turns NixOS's menu and Plymouth off. Both servers pass
  `monad.disks.startPartitions`.
- `monad.boot.versions` is 2, the slots of a disk, which the Nix slice reads.
- The hook, at the installation and each switch, gives every disk one serial: the highest
  found, plus one, or the same when every newest slot holds this version.
- Then it seals each partition: `image`, `entry`, `slot`, last, as it makes the version
  start.
- A disk not mounted, or whose seal fails, is named, left out, and loses its firmware
  entry, or an old GRUB could start first. The switch fails (70) when no disk took the
  version, or a root or an old entry cannot be changed.
- `/nix/var/nix/gcroots/monad-boot` holds a store root for each slot, a dead disk's too,
  and the record, `newest-<serial>`: the last version written, synced before any slot.

## A disk that returns

- `monad-boot-align-<n>` starts with the mount of its partition: at each boot, and at the
  end of `monad-disks join` or `replace`. A disk plugged in by hand waits for the next boot.
- On a version this store did not write, or a partition that does not read, the unit fails and
  touches nothing. A switch writes over both.
- With fewer than two signed slots it reads the partition whole, past the cache, before and
  after its wait: on a FAT an unread slot looks missing, also once it reads again,
  until `ls -l` asks each name anew (trial).
- It waits until the md member of that disk is `in_sync`, or a free spare of a whole array,
  unless alone.
- Then it gives the disk its firmware entry and, for what is older, damaged or missing, the
  files of a disk whose newest slot is the record. With none whole, it fails. It never signs.

## A start that fails

- Before the disks open it restarts the server, with no limit, as a panic does. A wrong
  passphrase never does.
- Once they are open both stop (ADR 0112): a udev rule sets `kernel.panic` to 0, and
  `monad-boot-stopped` says on the screen what is missing, and to choose another number: the
  next entry may be the same version on another disk. It stays off the network.
- After the initrd what fails is left out, and the person logs in.

## The menu

- `server.cfg` reads the signed `(*,gpt1)/monados/?/parameters`: the first partition alone.
  It lists the slots by serial, the newest first.
- An entry tries its copy, then the others by serial, then `exit`: without it GRUB starts
  the kernel it loaded, with no initrd (trial).
- A slot with damaged parameters is not listed; a damaged kernel or initrd does not load
  (trial).

## Tests

- `test-seal`, on folders: each state above, a wrong byte, a full firmware, cuts.
- `boot-each-disk`: each disk alone, one of 4096-byte sectors. `boot-server`: an update with
  one pulled; that disk back, then alone; a blank one, by `monad-disks replace`, alone with no
  restart between; damaged copies.
- `boot-parts`: four wrong passphrases; a disk and a service that fail; the person logs in
  on another board, with no screen; a start that fails before the unlock, and after, the
  version or `/nix` missing; a panic after it.
- nix-unit: no part of NixOS's menu, the assertions, the unit, the kernel's line.

## Open points

- Two disks that each ran without the other: no serial says which version is newer
  (`claude_docs/code/modules/disks/halves.md`).
- `monad-disks status` says neither that both wrote (trial), nor which version a disk starts.
- After the unlock no fault restarts the server: increment 4 counts restarts, tested by a
  panic at each start.
- Each panic writes up to 10 KiB in the firmware, until 5 are left (`efi-pstore.c`).
- A switch writes the partition of a disk out of md too, whose store lacks that version.
- A damaged `boot.cfg` falls to its slot `a`, maybe the older: accepted, as in ADR 0048.
- A `boot.json` lacking a field leaves every disk out.
- After some errors GRUB waits 10 s (trial).
- A RAID card renames disks (inferred).
- Not tested: hardware, three disks, `mpt3sas`, `megaraid_sas`.
