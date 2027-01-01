<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What the installer reads of the machine

`Read` gives the facts that no question asks for. A file or a program it cannot read stops the
installer: not read is never "there is none".

## The disks (`machine.go`)

- `lsblk` lists them, with how each is connected (`TRAN`). The medium the ISO started from is not
  listed: the one on `/iso` or, with none there, as once an ISO is copied to the RAM, the one with its
  volume label (`installer.json`), which each ISO of a release has.
- `Why` says why a disk of `Unnamed` or of `Small`, the USB ones under 1 GiB, is not offered.
- A disk is a name in `/dev/disk/by-id` that no other here claims (`udevadm`), the serial's
  first: `ata-`, `nvme-`, `mmc-` (ADR 0109). Never the maker's number or `lvm-pv-uuid-`, which
  the format erases.
- Every screen writes a disk the same way (`String`), for someone who does not know disks: brand
  and model, size as sold, kind as a shop writes it, and its place.
- The place is `ID_PATH` of udev, in words: the port of a SATA or SAS controller, with the PCI
  address that tells two controllers apart, or USB. An NVMe has none: Linux gives a PCI address,
  which no board prints.
- The brand is the vendor that SCSI gives apart from the model: `ATA` is no brand, and for a
  SATA or NVMe disk the model holds it.
- A disk is `Monados` by the label of an encrypted partition: `homeLabels`, or `cloudLabel`, which makes it `Cloud` too.
  `testKnowsEachDiskOfEachRoleByAPartition` matches both with what each role writes.
- It is `Open` when such a partition has a child in `lsblk`: something here holds it.

- `ReadPlaces` reads the disks alone, by their names in `/dev/disk/by-path`, of a machine where only programs run,
  by SSH: with none of its files, no disk has a `Claim`.

## What a disk holds (`holds.go`)

- `Holds` names each file system and its label, for the screen before the erase. The label is quoted
  as Go does: one with control characters cannot write on that screen. LUKS and dm-integrity are
  "locked files" (`Locks`).
- `Built` names every device that Linux shows on it: one shown on two disks joins them, whatever their
  kind.
- `Members` says which sets of disks it is part of: btrfs,
  bcachefs, ZFS and RAID by their UUID, LVM by its group, which `pvs` alone knows. One whose UUID is
  missing, as in the RAID of a firmware, or of the disk alone, as in bcache and Stratis (trial, `lsblk`
  2.42.4), counts as one set with every other of its kind: rather one refusal too many.
- A volume of LVM that `pvs` does not name stops the installer.

## The kind of a disk (`kind.go`)

| Connected by | Type |
| --- | --- |
| NVMe | `nvme` |
| virtio, eMMC | `ssd` |
| SATA | what it states: a rotation rate of 1 is `ssd`, of 0x401 or more `hdd` |
| USB, a SAS or RAID card, anything else; SATA that states nothing | none: the owner is asked |

- The rate is in bytes 4 and 5 of the page `vpd_pgb1`, as Linux read it from the disk. Never
  `ROTA`: Linux sets it for each SCSI disk that states nothing (pinned source, `sd.c`), and it
  reads no page from most USB disks (`scsiglue.c`).
- An adapter or a card can answer in the place of its disk. `Claim` keeps what it said, which the
  question shows; `Type` stays empty, never guessed.
- Read back on the kernel of the ISO, in a virtual machine with a disk for each row but SAS and
  eMMC: every type as the table says. A USB disk stated its rate only behind an adapter with UAS.

## The parts (`parts.go`)

- The battery: a `Battery` in `/sys/class/power_supply` whose `scope` is not `Device`.
- The processor, from `/proc/cpuinfo`: its maker, its name, its threads.
- The memory is `MemTotal`: what Linux finds, less than what is installed.
- `Wired` counts the network cards for a cable: in `/sys/class/net`, with a device behind them,
  of type Ethernet and with no radio (`phy80211`).
- A card with no driver has no disk and no network to show: `DiskCards` and `WiredCards` hold
  the PCI ids of those, by class (`0x01`, `0x0200`).

- Whether BIOS started the machine, and which disks it cannot start (`start.go`): `installation/bios.md`.

## Open points

- The virtual network card of a server's own management (iDRAC, iLO) counts as a cable.
- A RAID card that shows its volume as a SATA disk with a rate is believed: Linux shows no
  difference.
