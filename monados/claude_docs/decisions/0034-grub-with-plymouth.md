<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0034. GRUB draws the menu, Plymouth the animations

- Status: Accepted
- Date: 2026-12-13
- Area: `modules/boot`
- Decided by: user

## Context

The boot loader is chosen for its look: a monadOS theme with icons and free placement.

## Decision

- GRUB, UEFI only, and Plymouth after the choice (the user decided).
- The menu shows the last 3 generations (the user decided), waits 2 seconds, and has
  entries of our own for Windows and the firmware.
- Details: `claude_docs/code/modules/boot.md`.

## Rejected

| Option | Why not |
| --- | --- |
| Limine | the user prefers the look of GRUB. Limine has Secure Boot as an option and restarts into Windows by name, but its menu is text: icons and free placement need undocumented tricks |
| A GRUB patched for animations (`a1ive/grub`) | no longer maintained, its code stops in 2023; Plymouth animates the boot instead |
| lanzaboote | it is built on systemd-boot, and the boot loader is GRUB |
| `useOSProber` | it looks for other systems at the rebuild, not at boot, and the menu depends on the disks connected at that moment |
| A password for GRUB | without Secure Boot a USB stick gets around it; the encryption of the disk protects the data |
| `default = "saved"` in GRUB | an old generation would start again without a word |

## Consequences

- About 138 MiB in the closure of a machine, against 13 for Limine.
- Secure Boot and Windows on another disk exclude each other as tried: an open point of
  the boot slice.
