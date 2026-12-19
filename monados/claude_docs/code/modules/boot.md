<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Boot

- Budget: 1000 words (the user decided, 2026-12-19)

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema: the switch only |
| `loader.nix` | GRUB, the entries of its menu, and the assertion that the ESP is mounted |
| `splash.nix` | Plymouth |
| `tests.nix` | the unit test of the assertion |

## How it works

- `monad.boot.enable`, turned on by the workstation. A slice, not part of `core/`: a
  server may want another boot loader.
- The boot loader is GRUB, UEFI only as the ISO, and Plymouth draws the boot after the
  choice (the user decided): it starts in the initrd and covers the rest, the prompt for
  the passphrase included (trial).
- `configurationLimit = 3`: the menu shows the last 3 generations (the user decided), so
  after three bad rebuilds only the ISO gets back in; `nixos-rebuild test` tries a change
  without adding one.
- The Nix slice reads this number, so it never deletes a generation of the menu
  (`claude_docs/code/modules/nix.md`).
- The kernels are copied to the ESP, since GRUB cannot read them on the encrypted disk:
  48 MiB per generation for vader (measured).
- `timeout = 2`, not 5: the menu was the longer wait of the boot (trial); any key stops
  the countdown.
- `Windows` is an entry of our own in `extraEntries`: GRUB looks for
  `/EFI/Microsoft/Boot/bootmgfw.efi` on every disk at every boot, so the entry follows
  the disk without a rebuild (trial, with a stand-in).
- GRUB sees only the disks the firmware started: with a "fast boot" one can be missing.
- `Firmware` restarts into the settings of the firmware (`fwsetup`), the way to any other
  system.
- The ESP must be mounted at `boot.loader.efi.efiSysMountPoint`, or GRUB would be written
  in `/`, which the next boot empties: an assertion refuses the host.
- `grub.enable = true` needs no `mkForce`: the perlless profile of `core/` turns GRUB off
  with `mkDefault` (pinned source, `profiles/perlless.nix`).
- `UseSimpledrm=1`: without it Plymouth ignores the display of the firmware for 8
  seconds, waiting for the graphics driver, which the graphics slice keeps out of the
  initrd. It may flicker when the driver takes over; the benchmark holds it.
- The themes are the defaults of NixOS until the look of monadOS is approved; a theme is
  then one more file, `theme.nix`.

## Why GRUB

- Chosen for its look (the user decided): a theme places every element freely through
  `theme.txt`, with one icon per entry, any font, images with transparency and rounded
  boxes (trial).
- GRUB animates nothing but the countdown (pinned source, `gfxmenu`), so the animations
  belong to Plymouth, never to a patched GRUB.
- It costs about 138 MiB in the closure, against 13 for Limine; part of it is Perl, which
  the install script of NixOS needs at every rebuild, not at boot
  (`claude_docs/code/core.md`).

## Secure Boot with GRUB

- `boot.loader.grub` has no option for Secure Boot: it goes through
  `extraGrubInstallArgs` and `extraInstallCommands`, with signatures of our own renewed
  at every rebuild.
- It worked in a VM on an image of `grub-mkstandalone`, not through the NixOS module,
  built with `--disable-shim-lock`, `--pubkey` and its modules inside (`pgp`,
  `gcry_rsa`, `gcry_sha512`): a missing one cannot be loaded later (trial).
- The Secure Boot key signs GRUB and the kernel; a GPG key signs every file GRUB reads,
  with `check_signatures=enforce`: an unsigned GRUB or kernel, and a changed
  configuration or initrd, are refused.
- GRUB then refuses a system without a signature of ours, so Windows too, and has no
  command to restart into an entry of the firmware.

## Benchmark

- `task bench:boot`, about 3 minutes: two machines, Plymouth as NixOS turns it on and
  the slice, with a `/boot` in memory to meet its assertion. Its result is in
  `docs/benchmarks/boot.md`.
- The prompt is there when the screen that QEMU photographs has not changed for 12
  seconds, and a key typed then must change it; a screen still changing after 2 minutes
  fails.
- Nothing is typed before: the key would be lost, and the machine would wait until the
  limit of 20 minutes.
- Only the question is there, from `systemd-ask-password` before `sysroot.mount`, without
  an encrypted disk, whose time does not depend on this slice.
- The limit, seen to fail without `UseSimpledrm`: over three starts each, the median of
  the slice is at least 2 seconds before the default; the median, because on a busy PC
  one start took twice as long.

## Rejected

| Option | Why not |
| --- | --- |
| Limine | the look of GRUB (the user decided); Limine has Secure Boot and restarts into Windows by name, but its menu is text, and icons need undocumented tricks |
| A GRUB patched for animations (`a1ive/grub`) | not maintained since 2023; Plymouth animates the boot instead |
| lanzaboote | it is built on systemd-boot, and the boot loader is GRUB |
| `useOSProber` | it looks for other systems at the rebuild, not at boot, so the menu depends on the disks connected then |
| A password for GRUB | without Secure Boot a USB stick gets around it; the encryption of the disk protects the data |
| `default = "saved"` | an old generation would start again without a word |

## Open points

- Secure Boot and Windows on another disk exclude each other as tried: the user decides
  which one matters, or how to have both.
- Not tested: real hardware, NVIDIA and a real Windows.
- Hibernation works with GRUB in a VM: the machine came back with its memory after the
  menu and the passphrase; the watchdog then restarts the VM
  (`claude_docs/code/modules/disks.md`).
