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
| `server.nix` | the assertions: each partition mounted, the first of its disk |
| `menu.nix` | the hook, in place of NixOS's menu, and `monad-boot-align-<n>` for each disk |
| `mirror.nix`, `mirror.sh` | the hook, one seal for each disk; with `--align`, what the unit runs |
| `grub/server.cfg` | the menu, read from every disk at each start |
| `vm-test/server.nix` | `test:slice`, `boot-server` |

## How it works

- `server.partitions`, set, turns NixOS's menu and Plymouth off. A role, none yet, passes it
  `monad.disks.startPartitions`.
- `monad.boot.versions` is 2, the slots of a disk, which the Nix slice reads.
- The hook, on each switch and at the installation, gives one serial to every disk: the
  highest found, plus one, or the same when every newest slot holds this version.
- Then one seal for each partition: `image`, `entry`, `slot`, last, since it makes the
  version start: a disk that fails before it starts what it did.
- A disk not mounted, or whose seal fails, is named and left out. The switch fails (70)
  when no disk took the version, or a root or an old entry cannot be changed.
- The firmware entry `monadOS <n>` of a disk left out is deleted, or the firmware could
  start an old GRUB first, whatever `canTouchEfiVariables` says.
- `/nix/var/nix/gcroots/monad-boot` holds a root of the store for each slot, `<n>-<slot>`, a
  dead disk's too, and the record, `newest-<serial>`: the last version written, synced
  before any slot.

## A disk that returns

- `monad-boot-align-<n>` starts with the mount of its partition, at each boot. A disk
  plugged in, or put in by `monad-disks replace`, while the server runs waits for the next:
  restart before you trust it.
- A version this store did not write means that the disk worked alone: the unit fails,
  names it, touches nothing. A switch writes over it.
- It waits until the md member of that disk is `in_sync`, or a free spare of a whole array:
  alone, the disk would start a version its store lacks.
- Then it gives the disk its firmware entry and, for what is older, damaged or missing, the
  files of a disk whose newest slot is the record, the newest first. With none whole, it
  fails.
- It never signs, nor writes to a device. It can read raw disks, not the files of the keys.

## The menu

- `server.cfg` reads `(*,gpt1)/monados/?/parameters`, signed: the first partition alone,
  for speed.
- It lists the slots by serial, the newest first, whatever disk it runs from.
- An entry tries its copy, then every other one by serial, then `exit`, to the firmware's
  next entry: without it GRUB starts the kernel it loaded, with no initrd (trial).
- A slot with damaged parameters is not listed; a damaged kernel or initrd is refused when
  it loads (trial, Secure Boot on).

## Tests

- `test-seal` runs both on folders, the disks, md and the firmware faked: each state above,
  a wrong byte, a full firmware, cuts. It models `server.cfg` in Bash.
- `boot-server`, Secure Boot on, one disk of 4096-byte sectors: a start from each alone; an
  update with one pulled; that disk back, then alone; a blank one, by `monad-disks
  replace`, then starting; a damaged disk repaired; every newest copy damaged.
- nix-unit: no part of NixOS's menu, the assertions, the unit.

## Open points

- Two disks that each ran without the other: no serial says which version is newer.
  - With both connected, one half of the system starts, always the same, maybe not the newer;
    the other stays as it was (`claude_docs/code/modules/disks/halves.md`). GRUB may pick a
    version that half lacks: the start stops before the unit (inferred).
  - Seen: the unit failed; `monad-disks status` never says that both wrote (trial).
  - To do: start with the disk to keep alone: its data stay unmounted (trial). Do not add the
    other: after `mdadm --re-add` some files did not read (trial). The first server waits for
    its procedure.
- A switch writes the partition of a disk that is out of md too: alone, that disk would
  start a version its store lacks.
- A `boot.cfg` damaged, or unsigned by who writes that disk, falls to its slot `a`, maybe
  the older: accepted, as in ADR 0048.
- A `boot.json` lacking a field names every disk left out.
- After some errors GRUB waits 10 seconds (trial).
- Not tested: hardware, three disks.
