<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What a disk holds

`internal/machine/holds.go`: what a person reads before they choose a disk and before its erase, and which disks are of
one set. What the installer does with it:
`claude_docs/code/installer/program/internal/installation/shared.md`.

- `Holds` names each file system and its label. The label is quoted as Go does: one with control characters
  cannot write on a screen. LUKS and dm-integrity are "locked files" (`Locks`).
- `Holding` (`machine.go`) says it under the name of the disk, in the same words for each role: in every list to choose a
  disk or a stick from, and, with the serial number (`Told`), on each screen before an erase. "nothing recognized" is not
  "empty": the disk may hold what `lsblk` does not know.
- `Built` names every device that Linux shows on it: one shown on two disks joins them, whatever their
  kind.
- `Members` says which sets of disks it is part of: btrfs, bcachefs, ZFS, RAID and VMFS
  by their UUID, LVM by its group, which `pvs` alone knows. One whose UUID is missing, as in the RAID
  of a firmware, or of the disk alone, as in bcache and Stratis (trial, `lsblk` 2.42.4), and the disks
  of Windows count as one set with every other of their kind: rather one refusal too many.
- Windows is told by the type of a partition (`formatOf`): Storage Spaces, or a dynamic disk. With a
  table of BIOS the kernel takes the partitions of a dynamic disk from the database of Windows
  (`LDM_PARTITION`), and `lsblk` gives them no type: `partx` reads the table itself (`askTypes`; trial,
  the images of libldm). One that the kernel cuts, on a disk smaller than its table says, has none too.
  Where the table does not read, each that nothing else tells counts as of Windows: a disk that stays stops nothing.
- A volume of LVM is found in `pvs` by its UUID, which a whole copy has too: LVM names one of the two.
  `scan_lvs` names that of a virtual machine, in a logical volume. One that `pvs` does not name stops
  the installer.

## Open points

- A disk of which `lsblk` knows some partitions says those alone: with an ext4 and one of VeraCrypt it says `ext4`. A cure
  adds "and a partition of an unknown kind", on a server too, and leaves out by `PARTTYPE` those that never hold files: the
  reserved one of Windows, that of the BIOS start, the extended one (0x5, 0xf, 0x85). Else each disk with Windows says it.
- A disk of a virtual machine with a table of its own, in a logical volume or a file, is not read: nothing
  says that its sets reach another disk.
