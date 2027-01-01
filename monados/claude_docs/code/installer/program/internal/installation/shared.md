<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How the installer spares the files of the disks that stay

`internal/installation/shared.go`: one rule for every role, since a disk joined to others takes
their files with it when it is erased. What a disk shares is read by `machine.md` (`Sets`, `Locks`).

| What the disk to erase holds | What the installer does |
| --- | --- |
| a part of a btrfs, ZFS, RAID or LVM set that a disk that stays holds too | stops, and names both sides, each with its number or its place, and what it holds |
| what locked files (LUKS, dm-integrity) may hide of a set: either side is locked, and the other is too or holds a part of a set (`MayShare`) | goes on: the last question names the disks that stay, as nobody can tell without the key |
| a set of its own, or one whose disks are all erased | nothing |
| LVM whose group `pvs` does not tell | stops |

- `spare` is the rule. `checkShared` calls it on the ISO, for a workstation and a server, whose stick of the key counts
  among the erased; `findPlace` on a cloud server.
- It refuses, with no yes to go on: who needs nothing of the others unplugs them, or chooses them too.
- On the ISO it runs twice: before the build, which takes minutes, and on the disks read again right before the last
  question, so a disk plugged in meanwhile counts. The stick is found again too: one whose name another disk took
  meanwhile stops it.
- A whole copy of a disk has its UUID, and counts as joined to it: rather one refusal too many. The words say so.
- The words say first to copy the files: a disk unplugged from a set can lose them too.

## Open points

- A disk of the set that is not connected, or does not read, goes unseen.
- Only those four kinds are known: not bcache, bcachefs, nor the pools of Windows.
- A disk under 1 GiB is not listed (`machine.go`), so what it shares is not either.
