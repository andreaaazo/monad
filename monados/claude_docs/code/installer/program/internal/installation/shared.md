<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How the installer spares the files of the disks that stay

`internal/installation/shared.go`: one rule for every role, since a disk joined to others takes
their files with it when it is erased. What a disk shares: `machine/holds.md`.

| What the disk to erase holds | What the installer does |
| --- | --- |
| a part of a set, or of one device of Linux, that a disk that stays holds too | stops, and names both sides, each with its number or its place, and what it holds |
| what locked files (LUKS, dm-integrity) may hide of a set: either side is locked, and the other is too or holds a part of a set (`MayShare`) | goes on: the last question names the disks that stay, as nobody can tell without the key |
| a part of a set with more parts than the disks to erase hold, or that does not say how many it has | goes on: the last question names the set and how many parts are missing, as one not connected or not read (`machine/missing.go`) |
| a set of its own, or one whose disks are all erased | nothing |
| LVM whose group `pvs` does not tell, or a set whose tool fails | stops |

- `spare` is the rule. `checkShared` calls it on the ISO, for a workstation and a server, whose stick of the key counts
  among the erased; `findPlace` on a cloud server.
- It refuses, with no yes to go on: who needs nothing of the others unplugs them, or chooses them too.
- It runs twice: at the start, and on the disks read again right before the last question, so a disk plugged in or
  swapped meanwhile counts. The stick is found again too: one whose name another disk took meanwhile stops it.
- A whole copy of a disk has its UUID, and counts as joined to it: rather one refusal too many. The words say so.
- The words say first to copy the files: a disk unplugged from a set can lose them too.

## How many parts a set has

Asked only of the disks to erase, once no other here shares with them, so a disk that stays and does not read stops
nothing.

| Set | Who says it | Which part this is |
| --- | --- | --- |
| btrfs | `num_devices`, by `btrfs inspect-internal dump-super` (btrfs-progs 7.3, `print-tree.c`) | `dev_item.uuid`: a whole copy counts once |
| RAID of Linux | `Raid Devices`, by `mdadm --examine` (mdadm 4.6, `super1.c`, `super0.c`) | `Device Role`, or the line `this` of metadata 0.90: `--export` tells neither. A spare or a replacement is no part, and alone it loses nothing; a journal is no part |
| LVM | `pv_count`, by `pvs` of the whole group (LVM 2.03.41, `columns.h`) | `pv_uuid`, the same on a whole copy |
| ZFS, bcachefs, bcache, Stratis, VMFS, the disks of Windows, the RAID of a firmware, a volume in use with no group written on it (`pv_in_use`) | nobody here | the question says that the set does not say it |

- It names the missing disks when the set does: LVM alone, by `pv_device_id`, written when the group was made with a file
  of devices. Its `/dev/sdX` is not told, since another disk may have it now; btrfs and md keep no name.
- Each of these would take a program of its own, which the installer does not have at hand.
- `cloud-server` brings btrfs-progs and mdadm to a cloud server: nothing more goes into its memory, since the script of
  the format has both already (measured on the closure of `lando`).

- Tried on true sets in a virtual machine, one disk of each taken off before the start: each said the right count, and LVM
  the serial number of the disk that was off. `pvs` ends with 0 there, so an absent disk stops nothing. bcachefs, bcache
  and Stratis: put together, taken apart, and with a disk off.
- No system of the installer puts a bcache together: one in use holds its disks, and the format fails (trial).

## Open points

- Locked files hide a set whose other disks are all unplugged too.
- Not tried: a true disk of Storage Spaces, and of VMFS, whose UUID its parts share (vmfs-tools, `vmfs_lvm.c`).
- A disk under 1 GiB that is not USB is not listed (`machine.go`): of a set that says its parts, it counts as missing.
- disko releases no Stratis pool in use, which would hold its disk: no system of the installer starts one.
