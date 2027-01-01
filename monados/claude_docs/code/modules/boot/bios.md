<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The start by BIOS

Every disk of a server, at home and in the cloud, starts by BIOS and by UEFI, and nobody says which (ADRs 0183, 0210).
The menu, the slots and the keys: `claude_docs/code/modules/boot/server.md`.

## Files

| File | What it holds |
| --- | --- |
| `bios.nix`, `bios.sh` | `monad-boot-bios`, which writes what BIOS loads |
| `bios.cfg` | what the core reads first |
| `entries.nix` | an `efibootmgr` that by BIOS does nothing, not fails |
| `seal.nix`, `align.nix` | the step `bios`; the disk that a start may write |

## What is on the disk

- BIOS reads no file. It runs the first 440 bytes of the disk (`boot.img`); they load the core of GRUB from the gap,
  sectors 34 to 2047, between the table and partition 1. At home no partition holds it; in the cloud partition 3, type
  EF02, since `systemd-repart` runs there.
- The core is `grub-mkimage --format=i386-pc` with `bios.cfg`, our public key and `image-modules.nix`, less the
  modules `efi*`, plus `biosdisk`: 284 KiB. So it asks a signature of each file.
- Two halves of 1007 sectors. Bytes 92-99 of the disk hold the first sector of the half in use, bytes
  500-507 of that core its second one. Bytes 102-103 are `90 90`: the core is on the drive BIOS started.
- `EFI/monados/bios` on the ESP, the stamp: the size of the core, and one hash of the 440 bytes and the core with
  those two numbers at zero: the same on every disk and in either half. What matches its stamp is whole.
- By BIOS alone, bytes 462-477: an active entry of no type in the old table. Some BIOS want one (Arch wiki), UEFI none.
- A disk of 4096-byte sectors is left as it is: no BIOS starts it.
- BIOS starts the first disk of its list alone (SeaBIOS, `boot.c`): when its core finds no menu, `bios.cfg` goes on to
  that of `hd1,gpt1`.

## The step `bios`

- After `image`, before `slot`, at the installation and each switch. It builds the core, and stops when the
  disk is whole with it.
- Else the stamp goes, the other half is written and read back past the cache, then the 440 bytes, and the
  stamp comes back. A cut leaves the old core whole.
- **The half in use is told by bytes 92-99 alone**: the rest changes with GRUB.
- It refuses (1), writing nothing: a partition that begins in the gap and is not EF02, a core larger
  than a half, a GRUB whose three fields do not hold the defaults of 2.14.
- **Started by BIOS, a failure stops the disk before `slot`**: it would not start the version. Started by UEFI, the
  seal names it and goes on, since the disk starts; the stamp goes, so no disk copies a core older than its menu.
- `monad-boot-align-<n>` passes `--from`, the disk whose files it copies: core and `boot.cfg` are of one write.
  With none whole there, a whole one here stays; with neither, it is built.
- From itself, as the one disk of the cloud, or after a copy that failed, it only checks: by BIOS a core not whole fails
  the unit, and the next switch writes it. So the unit may write its disk alone, and only beside another.

## Tests

- `test-seal`, part `bios`, on plain files. In its other parts each disk has 4096-byte sectors.
- `boot-each-disk`: installed by UEFI, then by BIOS (`installer-bios`: reversed); the newest version on a disk
  hidden from it; a blank disk joined, then alone; the first with no ESP.
- `cloud-bios` (`claude_docs/code/installer/vm-test/cloud-bios.md`) alone sees `pgp` missing from the core.
- nix-unit: the unit's devices, in each role.
- `install_server` of `vm-test/steps.py`: what begins before sector 2048, on each kind.

## Open points

- Only SeaBIOS was tried, which starts NVMe too.
- **A core that starts in SeaBIOS and not at the provider leaves no menu**, so no older version to choose. `cloud mend`
  with the same GRUB writes nothing. The way out, in `installer/README.md`: mend from a folder with a release of before
  the last two updates, since the version that started writes the core: `cloud-mended`, on a core that hangs. The old core
  lies whole in the other half, unused.
- An older `boot.cfg` under a newer core, as such a mend leaves it when cut after `image`: inferred to work, never tried.
- Moved from UEFI to a BIOS that wants an active entry: `installer repair` (not tried). `sfdisk` zeroes that entry
  (trial): the next switch puts it back.
- Nothing checks the core before it runs; by UEFI the cloud has no Secure Boot.
