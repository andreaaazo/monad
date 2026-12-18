<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Boot

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema: the switch only |
| `loader.nix` | GRUB, the entries of its menu, and the assertion that the ESP is mounted |
| `splash.nix` | Plymouth |
| `tests.nix` | the unit test of the assertion |

## How it works

- `modules/boot/`: `monad.boot.enable`, turned on by the workstation. A slice and not part
  of `core/`, because a server may want another boot loader.
- The boot loader is GRUB, UEFI only as the ISO, and Plymouth draws the boot after the
  choice (the user decided). GRUB shows the menu; Plymouth starts in the initrd and
  covers the rest, the prompt for the passphrase included.
- `efi.canTouchEfiVariables` writes the entry of GRUB in the firmware.
- `configurationLimit = 3`: the menu shows the last 3 generations (the user decided). The
  older ones stay on the disk until the Nix slice collects them, but after three bad
  rebuilds in a row only the ISO gets back in. `nixos-rebuild test` tries a change
  without adding a generation. The Nix slice reads this number, so it never
  deletes a generation of the menu (`claude_docs/code/modules/nix.md`).
- The kernels are copied to the ESP: GRUB cannot read them on the encrypted disk, and
  NixOS copies them when `/boot` is another file system. Kernel and initrd of vader took
  48 MiB per generation (measured).
- `timeout = 2`: the menu waits 2 seconds instead of 5, and any key stops the countdown.
  After the passphrase the system was up in 2.5 seconds in a VM, so the menu was the
  longer wait.
- `Windows` is an entry of our own in `extraEntries`: GRUB looks for
  `/EFI/Microsoft/Boot/bootmgfw.efi` on every disk at every boot, so the entry comes and
  goes with the disk, without a rebuild. GRUB sees only the disks the firmware has
  started: with a "fast boot" one can be missing.
- `Firmware` restarts into the settings of the firmware (`fwsetup`), the way to any other
  system.
- The ESP must be mounted at `boot.loader.efi.efiSysMountPoint`, or GRUB would be written
  in `/`, which the next boot empties: an assertion refuses the host.
- `grub.enable = true` needs no `mkForce`: the perlless profile of `core/` turns GRUB off
  with `mkDefault` (`profiles/perlless.nix` of nixpkgs).
- `UseSimpledrm=1`: Plymouth ignores the display of the firmware for 8 seconds, waiting
  for the driver of the graphics card, which the graphics slice keeps out of the initrd.
  Without it the prompt came after 9.9 seconds in a VM; with it, after 2.1. The price is
  a possible flicker when the driver takes over. The benchmark holds it.
- The themes are the defaults of NixOS until the look of monadOS is approved; a theme is
  then one more file, `theme.nix`.
- Verified in a VM with UEFI (GRUB 2.14 and Plymouth 26.134.222, the pinned versions):
  the install of vader with the script of disko and two encrypted disks, the menu, the
  passphrase typed in Plymouth, the system up with no failed unit; and apart, a stand-in
  for Windows on a second disk, found and started.

## Why GRUB

- Chosen for its look (the user decided). A theme places every element freely, with one
  icon per entry, any font, images with transparency and rounded boxes, all through
  `theme.txt`. A monadOS theme was drawn and run in a VM.
- GRUB animates nothing but the countdown (the source of `gfxmenu` in 2.14 has no
  animation), so the animations belong to Plymouth, never to a patched GRUB.
- It costs about 138 MiB in the closure of a machine, against 13 for Limine. Part of it is
  Perl, which the install script of NixOS needs at every rebuild; it does not run at
  boot. `core/profiles.nix` empties the list that would refuse Perl.

## Secure Boot with GRUB

- `boot.loader.grub` has no option for Secure Boot. It can be added through
  `extraGrubInstallArgs` and `extraInstallCommands`, with signatures of our own to renew
  at every rebuild.
- Tried on GRUB 2.14 in a VM with throwaway keys, on an image made by
  `grub-mkstandalone`, not through the NixOS module:
  - the image is built with `--disable-shim-lock`, `--pubkey` and the modules it needs
    inside, `pgp`, `gcry_rsa` and `gcry_sha512` among them: a missing module cannot be
    loaded later;
  - two keys: the Secure Boot key signs GRUB and the kernel, which the firmware checks; a
    GPG key signs every file GRUB reads (configuration, kernel, initrd, fonts), with
    `check_signatures=enforce`;
  - with both, the kernel starts and reports Secure Boot on. The firmware refuses a GRUB
    or a kernel that is not signed, and GRUB refuses a changed configuration or initrd;
  - GRUB refuses to start another system that has no signature of ours, so Windows too
    (tried with a stand-in). GRUB 2.14 has no command to restart into an entry of the
    firmware.

## Benchmark

- `task bench:boot`, about 3 minutes. Two machines with UEFI, whose graphics driver is
  outside the initrd, the default of NixOS: Plymouth as NixOS turns it on, and the slice,
  with a `/boot` in memory to meet its assertion.
- It measures when the passphrase is asked, from the power on, on the screen that QEMU
  photographs: the prompt is there when the screen has not changed for 12 seconds, and a
  key typed then must change it. A screen that never stops changing within 2 minutes
  fails. Nothing is typed before: the key would be lost, and the machine would wait until
  the limit of 20 minutes.
- Only the question is there, from `systemd-ask-password` before `sysroot.mount`, without
  an encrypted disk, whose time does not depend on this slice. GRUB is not started
  either: its wait is a number in `loader.nix`.
- The limit, seen to fail without `UseSimpledrm`: over three starts each, the median of
  the slice is at least 2 seconds before the one of the default. The median, because on
  a busy PC one start of three took twice as long.

## Rejected

| Option | Why not |
| --- | --- |
| Limine | the user prefers the look of GRUB (the user decided). Limine has Secure Boot as an option and restarts into Windows by name, but its menu is text: icons and free placement need undocumented tricks |
| A GRUB patched for animations (`a1ive/grub`) | no longer maintained, its code stops in 2023; Plymouth animates the boot instead |
| lanzaboote | it is built on systemd-boot, and the boot loader is GRUB |
| `useOSProber` | it looks for other systems at the rebuild, not at boot, so the menu depends on the disks connected at that moment |
| A password for GRUB | without Secure Boot a USB stick gets around it; the encryption of the disk protects the data |
| `default = "saved"` | an old generation would start again without a word |

## Open points

- Secure Boot and Windows on another disk exclude each other as tried: the user decides
  which one matters, or how to have both.
- Not tested: real hardware, NVIDIA and a real Windows.
- Hibernation works with GRUB in a VM: `systemctl suspend-then-hibernate` turned the
  machine off, and after the menu and the passphrase it came back with its memory. The
  watchdog then restarts the VM (`claude_docs/code/modules/disks.md`).
