<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The start of a server

The seal, the keys and GRUB's image are those of `claude_docs/code/modules/boot.md`. Here
is what `monad.boot.server` changes, by ADR 0095.

## Files

| File | What it holds |
| --- | --- |
| `server.nix` | the assertions, that each partition is mounted and the first of its disk; the timeout |
| `menu.nix` | puts our menu in place of NixOS's: the hook |
| `mirror.nix`, `mirror.sh` | the hook, which runs one seal for each disk, with `server.cfg` as the dispatcher |
| `grub/server.cfg` | the menu, read from every disk at each start |
| `vm-test/server.nix` | `test:slice`, `boot-server` |

- A "no" to ADR 0095 redoes `menu.nix`, the steps in `mirror.nix` and `grub/server.cfg`.

## How it works

- `server.partitions`, set, turns NixOS's menu and Plymouth off; not set, the machine is a
  workstation. A role, none yet, passes it `monad.disks.startPartitions`.
- `monad.boot.versions` is 2, the slots of a disk, which the Nix slice reads.
- The hook runs on each switch and at the installation; when it fails, they fail.
- The hook computes one serial for every disk: the highest found, plus one, or the same
  when every newest slot already holds this version.
- Then one seal for each partition, in order: `image`, `entry`, `slot`. The slot makes the
  version start, so it goes last: a disk that fails before it starts what it did. The next
  disk waits.
- A disk not mounted, or whose seal fails, is named with its device, and left out. The
  switch goes on: it fails (70) when no disk took the version, or, with the disks written,
  when a root or an old firmware entry cannot be changed.
- The firmware entry `monadOS <n>` of a disk left out is deleted, or the firmware could
  start an old GRUB first. The next switch makes it again. `canTouchEfiVariables` stops
  neither.
- Each version a slot holds is a root of the store, in
  `/nix/var/nix/gcroots/monad-boot/<n>-<slot>`: a dead disk keeps its roots; one no longer
  declared loses them.

## The menu

- `server.cfg` reads `parameters`, signed, of `(*,gpt1)/monados/?`: the first partition
  alone, for speed.
- It lists the slots by serial, the newest first, whatever disk it runs from, and waits
  the seconds the newest holds.
- An entry tries its copy, then every other one by serial, then `exit`, to the firmware's
  next entry: without it GRUB starts the kernel it loaded, with no initrd (trial). GRUB's
  own `fallback` takes numbers and checks no bound (`menu.c`), so the menu does not use it.
- A slot with damaged parameters is not listed; a damaged kernel or initrd is refused when
  it loads (trial, Secure Boot on).

## Tests

- `test-seal` runs the hook on two folders, with stand-ins of `findmnt`, `lsblk` and
  `efibootmgr`: the same serial on both, a disk out and back, none, one that keeps a wrong
  byte, a full firmware, a cut before six of its files. It models `server.cfg` in Bash, and
  GRUB checks its syntax.
- `boot-server`, with Secure Boot on: an install on two disks, one of 4096-byte sectors; a
  start from each alone; an update with one pulled; a start without it, from it once back,
  and with the newest copy damaged. After nh cleans, the versions of both disks are roots
  Nix honours; nothing is collected, since the store is the host's.
- nix-unit: no part of NixOS's menu, the assertions.

## Open points

- Two disks that each ran without the other: no serial says which version is newer. What
  copies slots to a disk that returns must settle it first.
  - With both connected, the half of the system whose disk opens first wins, not the newer;
    in 3 starts of 6 md then wrote over the other, unasked (trial). GRUB may pick a version
    that half lacks: the start stops (inferred).
  - Seen: each switch warned that a disk is left out. `monad-disks status` never says that
    a disk holds writes of its own (trial).
  - To do: never start with both. Start with the disk to keep alone: its data stay
    unmounted (trial). Do not add the other: after `mdadm --re-add` some files did not
    read, and `status` said whole (trial). The first server waits for a procedure.
- A `boot.cfg` damaged, or unsigned by who writes that disk, falls to its slot `a`, maybe
  the older. ADR 0048 accepts as much: GRUB's command line is open.
- A `boot.json` that lacks a field names every disk left out, after the seal's own error.
- GRUB waits up to 10 seconds for a key after some errors (trial).
- Not tested: real hardware, more than two disks; in CI, every copy damaged (trial).
