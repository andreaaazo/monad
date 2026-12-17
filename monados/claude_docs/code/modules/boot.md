<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Boot

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the option |
| `loader.nix` | GRUB, the entries of its menu, and the assertion that the ESP is mounted |
| `splash.nix` | Plymouth |

## How it works

- `modules/boot/`: one option, `monad.boot.enable`, turned on by the
  workstation. It is a slice and not part of `core/`, because a server may
  want another boot loader.
- UEFI only, as the installer ISO. `efi.canTouchEfiVariables` writes the entry
  of GRUB in the firmware.
- `configurationLimit = 3`: the menu shows the last 3 generations (the user
  decided). The older ones stay on the disk until the Nix slice collects
  them, but after three bad rebuilds in a row only the ISO gets back in.
  `nixos-rebuild test` tries a change without adding a generation.
- The kernels are copied to the ESP: GRUB cannot read them on the encrypted
  disk, and NixOS copies them when `/boot` is another file system. Kernel and
  initrd of vader are 48 MiB per generation.
- `timeout = 2`: the menu waits 2 seconds instead of 5, and any key stops the
  countdown. After the passphrase the system is up in 2.5 seconds in a VM, so
  the menu was the longer wait.
- `Windows` is an entry of our own in `extraEntries`: GRUB looks for
  `/EFI/Microsoft/Boot/bootmgfw.efi` on every disk at every boot, so the entry
  comes and goes with the disk, without a rebuild. GRUB sees only the disks
  the firmware has started: with a "fast boot" one can be missing.
- `Firmware` restarts into the settings of the firmware (`fwsetup`), the way to
  any other system.
- The ESP must be mounted at `boot.loader.efi.efiSysMountPoint`, or GRUB would
  be written in `/`, which the next boot empties: an assertion refuses the host.
- `UseSimpledrm=1`: Plymouth ignores the display of the firmware for 8 seconds,
  waiting for the driver of the graphics card, which the graphics slice keeps
  out of the initrd. Without the option the prompt for the passphrase came after
  9.9 seconds; with it, after 2.1. The price is a possible flicker when
  the driver takes over.
- The themes are the defaults of NixOS until the look of monadOS is approved.
  A theme is then one more file, `theme.nix`.

## The choice of GRUB

- The boot loader is GRUB, and Plymouth draws the animations (the user
  decided). GRUB shows the menu; Plymouth starts after the choice, in the
  initrd, and covers the rest of the boot.
- GRUB is chosen for its look. A theme places every element freely, with one
  icon per entry, any font, images with transparency and rounded boxes, all
  through `theme.txt`. A monadOS theme was drawn and run in a VM.
- GRUB itself animates nothing but the countdown (the source of `gfxmenu` in
  2.14 has no animation). So the animations belong to Plymouth, never to a
  patched GRUB.
- Verified in a VM with UEFI (GRUB 2.14, Plymouth 26.134.222): the whole
  install of vader with the script of disko and two encrypted disks, then the
  menu, the passphrase typed in Plymouth and the system up with no failed unit;
  and apart, a stand-in for Windows on a second disk found and started. The ESP
  was 512 MiB and there was no swap, to fit the disks of the test. `/` was in
  RAM then; with `/` on the disk, `task run` goes through the same steps.
- `grub.enable = true` is enough: perlless turns GRUB off with `mkDefault`,
  so no `mkForce` is needed.

## What GRUB costs

- About 138 MiB in the closure of a machine, against 13 for Limine. Part of
  it is Perl, which the install script of NixOS needs at every rebuild; it
  does not run at boot. `profiles.nix` already empties the list that would
  refuse Perl.
- `boot.loader.grub` has no option for Secure Boot. It can be added through
  `extraGrubInstallArgs` and `extraInstallCommands`, with signatures of our
  own to renew at every rebuild.

## Secure Boot with GRUB

Tried on GRUB 2.14 in a VM with throwaway keys, on an image made by
`grub-mkstandalone`, not through the NixOS module:

- The image is built with `--disable-shim-lock`, `--pubkey` and the modules
  it needs inside, `pgp`, `gcry_rsa` and `gcry_sha512` among them: a missing
  module cannot be loaded later.
- Two keys. The Secure Boot key signs GRUB and the kernel, which the
  firmware checks. A GPG key signs every file GRUB reads (configuration,
  kernel, initrd, fonts), with `check_signatures=enforce`.
- With both, the kernel starts and reports Secure Boot on. The firmware
  refuses a GRUB or a kernel that is not signed, and GRUB refuses a changed
  configuration or initrd.
- GRUB refuses to start another system that has no signature of ours, so
  Windows too (tried with a stand-in, not with Windows). GRUB 2.14 has no
  command to restart into an entry of the firmware.

## Benchmark

- `task bench:boot` takes about 3 minutes. Two machines with UEFI, whose
  graphics card has its driver outside the initrd: Plymouth as NixOS turns it on,
  and the slice.
- It measures when the passphrase is asked, from the power on, on the screen that
  QEMU photographs: the prompt is there when the screen stops changing, and a key
  typed then must change it. Nothing is typed before that: the key would be lost,
  and the machine would wait until the limit of 20 minutes.
- Only the question is there, without an encrypted disk, whose time does not
  depend on this slice. GRUB is not started either: its wait is a number in
  `loader.nix`.
- The limit, seen to fail without `UseSimpledrm`: the median of the slice is at
  least 2 seconds before the one of the default. It is the median, because on a
  busy PC one start of three can take twice as long.

## Open points

- Secure Boot and Windows on another disk exclude each other as tried. The
  user decides which one matters, or how to have both.
- Not tested: real hardware, NVIDIA and a real Windows. Hibernation works with
  GRUB in a VM: `systemctl suspend-then-hibernate` turned the machine off, and
  after the menu and the passphrase it came back with its memory. The watchdog
  then restarts the VM (see the open points of `claude_docs/code/modules/disks.md`).
