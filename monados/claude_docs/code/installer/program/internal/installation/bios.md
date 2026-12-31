<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How the installer works when BIOS started it

What changes then, in `bios.go` here and in `internal/interview/`, `internal/layout/starts.go` and
`internal/machine/start.go`. By UEFI no word changes. The start of the server: `claude_docs/code/modules/boot/bios.md`.

## Which disks start the PC

- BIOS started it when Linux has no `/sys/firmware/efi` (`efisubsys_init`, Linux 6.18.68). `ReadPlaces` does not read
  it: a cloud server starts by either.
- `NotByBIOS` says why BIOS cannot start a disk: an NVMe, an eMMC or SD card (inferred), sectors not of 512 bytes.
  Any other only "may": its card needs a program of its own, which the settings of the PC alone show.

## What it asks and says

| When | What |
| --- | --- |
| first, `repair` and `enroll` too | the settings may have UEFI: choose it, and start again |
| the role | a workstation is refused, also with a whole `host.nix`: it starts by UEFI alone (ADR 0086) |
| what a server needs | a disk that BIOS may start |
| the disks | those it cannot start, each with why; chosen or in `host.nix` with none that it may, they are asked again |
| before the build | no Secure Boot: goes on only on a yes |
| the layout, then the last screen | the disks that may start the server; what the death of the only one means |
| each ending with a server that starts, and `repair` | those disks go before any USB stick in the start order: the stick of the key stays, and stops a PC that tries it first (trial); one with no start yet stops it too, so it goes after the others |

- `repair` names the disks it wrote, not one left out, and nothing of Secure Boot, nor `installer enroll`, which stops.

## While md fills the copy

- A disk still filled has no start (`installation.md`). When it is the only one that BIOS may start, as a SATA disk
  beside an NVMe, nothing starts the server in this PC until its start is written, after the copy: the wait says so,
  until `Done`, and Ctrl+C is an error.
- `startsHere` tells that state, then and in `judgeCopies`: the server is installed, and this PC cannot start it. The
  steps go from what loses nothing, UEFI, then `repair` (inferred: not tried there), to a new installation. A copy with
  blocks that do not read is said first: its data are at risk.
- The core is not read back here: by BIOS its step stops the seal before the slot, whose files are read.

## Open points

- No real BIOS was tried. In a machine (`claude_docs/code/installer/vm-test/bios.md`) the disk that BIOS may start is
  never the one md fills: only unit tests see that state, and `repair` and `enroll` by BIOS.
