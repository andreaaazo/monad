<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What a disk holds

`internal/machine/holds.go`: what the last screen shows, and which disks are of one set. What the installer does with it:
`claude_docs/code/installer/program/internal/installation/shared.md`.

- `Holds` names each file system and its label, for the screen before the erase. The label is quoted
  as Go does: one with control characters cannot write on that screen. LUKS and dm-integrity are
  "locked files" (`Locks`).
- `Built` names every device that Linux shows on it: one shown on two disks joins them, whatever their
  kind.
- `Members` says which sets of disks it is part of: btrfs, bcachefs, ZFS, RAID and VMFS
  by their UUID, LVM by its group, which `pvs` alone knows. One whose UUID is missing, as in the RAID
  of a firmware, or of the disk alone, as in bcache and Stratis (trial, `lsblk` 2.42.4), and the disks
  of Windows count as one set with every other of their kind: rather one refusal too many.
- Windows is told by the type of a partition (`formatOf`): Storage Spaces, or a dynamic disk. With a
  table of BIOS the kernel takes the partitions of a dynamic disk from the database of Windows
  (`LDM_PARTITION`), and they have no type: that absence tells it (trial, the images of libldm).
- `pvs --all` names a whole copy of a volume too, and `scan_lvs` the volume of a virtual machine in a
  logical one. One that LVM cannot read has no UUID there: it stops the installer, as one not named.
