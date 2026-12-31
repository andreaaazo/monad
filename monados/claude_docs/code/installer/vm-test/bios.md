<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The installer started by BIOS

SeaBIOS starts the machines. Under test: `claude_docs/code/installer/program/internal/installation/bios.md` and
`claude_docs/code/modules/boot/bios.md`.

## The ISO

First in `task test:iso` (`refuse_by_bios` of `machines.py`), after the merge alone: SeaBIOS starts the real ISO from its
stick, by isolinux.

- `installer install` refuses a workstation twice: chosen at the question of the role, then from a whole `host.nix`, which
  asks nothing before the erase.
- No disk was written: the time of the last write of each image is the one of before. Any write of QEMU moves it (trial).
- That a server installs by BIOS from the image itself is not tried: `installer-bios` runs its modules.
- Its red: "the console never said Welcome to NixOS" is an ISO that BIOS does not start; "installer ended", a workstation
  let through, which asks the next question.

## installer-bios

`server.nix` with `bios = true`: a test of its own, and no piece of `installer-server`, whose machine starts by UEFI. Its
job runs before the merge.

- The pair of `installer-server`, a SATA disk and an NVMe one, is installed by the same steps, up to `Done`: only then
  each disk has its start. The screens say that BIOS started the PC, that disk 1 alone starts it, and that this one goes
  before any USB stick.
- The server starts from those disks three times, and the owner enters:
  1. by BIOS, whole;
  2. by BIOS with the NVMe disk taken away, on images that keep nothing: SeaBIOS starts an NVMe too, a real BIOS does not;
  3. by UEFI with blank variables: the disks moved to another PC.
- The SATA disk is first for SeaBIOS (`bootindex=1`: 0 is the kernel that QEMU gives the machine of the ISO).
- `graphics=off`: SeaBIOS and GRUB print on the serial port, so a start that fails shows where
  (`claude_docs/code/installer/vm-test/cloud-bios.md`).
- `node.nix` turns off the start by BIOS of the ISO: the tests give no overlay to a machine, and nothing builds the image.
