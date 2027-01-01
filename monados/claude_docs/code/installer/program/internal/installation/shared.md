<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How the installer spares the files of the disks that stay

`internal/installation/shared.go`: one rule for every role, since a disk joined to others takes
their files with it when it is erased. What a disk shares is read by `machine.md` (`Members`, `Locks`).

| What the disk to erase holds | What the installer does |
| --- | --- |
| a part of a btrfs, ZFS, RAID or LVM set that a disk that stays holds too | stops, and names both sides, each with its number or its place, and what it holds |
| what locked files (LUKS, dm-integrity) may hide of a set: either side is locked, and the other is too or holds a part of a set (`MayShare`) | goes on: the last question names the disks that stay, as nobody can tell without the key |
| a part of a set of btrfs, RAID or LVM with more parts than the disks to erase hold | goes on: the last question says how many parts are missing, as one not connected or not read (`machine/missing.go`) |
| a set of its own, or one whose disks are all erased | nothing |
| LVM whose group `pvs` does not tell, or a set that does not say how many parts it has | stops |

- `spare` is the rule. `checkShared` calls it on the ISO, for a workstation and a server, whose stick of the key counts
  among the erased; `findPlace` on a cloud server.
- It refuses, with no yes to go on: who needs nothing of the others unplugs them, or chooses them too.
- On the ISO it runs twice: before the build, which takes minutes, and on the disks read again right before the last
  question, so a disk plugged in meanwhile counts. The stick is found again too: one whose name another disk took
  meanwhile stops it.
- A whole copy of a disk has its UUID, and counts as joined to it: rather one refusal too many. The words say so.
- The words say first to copy the files: a disk unplugged from a set can lose them too.

## How many parts a set has

Asked only of the disks to erase, once no other here shares with them, so a disk that stays and does not read stops
nothing.

| Set | Who says it | Which part this is |
| --- | --- | --- |
| btrfs | `num_devices`, by `btrfs inspect-internal dump-super` (btrfs-progs 7.3, `print-tree.c`) | `dev_item.uuid`: a whole copy counts once |
| RAID of Linux | `Raid Devices`, by `mdadm --examine` (mdadm 4.6, `super1.c`) | `Device Role`: a spare, a journal or a replacement is no part; `--export` does not tell them |
| LVM | `pv_count`, by `pvs` (LVM 2.03.41, `columns.h`) | `pv_uuid` |

- The words name the set, as its owner did, not the missing disk: btrfs and md keep no name of it, and LVM only the
  `/dev/sdX` it had then, which another disk may have now.
- `cloud-server` brings btrfs-progs and mdadm to a cloud server: nothing more goes into its memory, since the script of
  the format has both already (measured on the closure of `lando`).

## Open points

- ZFS and the RAID of a firmware do not say how many disks are missing: for ZFS it takes a program that the ISO lacks.
- Locked files hide a set whose other disks are all unplugged too.
- Only those four kinds are known: not bcache, bcachefs, nor the pools of Windows.
- A disk under 1 GiB is not listed (`machine.go`): of a set that says its parts, it counts as missing.
