<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What a machine carries of GRUB and GnuPG

The seal calls few programs of two large packages: a server holds those alone, 65 MiB less with what leaves beside
them. A workstation loses GRUB, 30 MiB: its portal keeps the whole GnuPG, by `ostree`. A part of `claude_docs/code/modules/boot.md`.

## Files

| File | What it holds |
| --- | --- |
| `grub.nix` | `grub-mkimage` and `grub-editenv`; of a platform, the modules of `image-modules.nix` and those they need, by GRUB's own `moddep.lst`; the font of the menu of a workstation, where NixOS's adds 36 MiB |
| `gnupg.nix` | `gpg`, `gpg-agent`, `gpgconf`, `gpg-connect-agent`, by which `gpgconf` stops the agent, and `gpgv`, for the installer alone |

## How it works

- A workaround (principle 8): nixpkgs gives neither in parts, and its `gnupgMinimal` has no agent, so it cannot sign.
  Compiled here, each would build for minutes on a server.
- Copies, whose path of the whole package is taken out by `removeReferencesTo`, as ADR 0261 says for a build of ours; the build
  refuses one that stays.
- So the seal gives `grub-mkimage` its `--directory`, and `gpgconf.ctl` gives GnuPG its root, by GnuPG's own way.
- A module that is missing stops `grub-mkimage`, by name.
- `flake-modules/installer.nix` gives the same copy to the installer, which makes the key: a cloud server holds 16 MiB less in
  its memory while it installs.

## What it costs

- A server builds its updates: one that changes GRUB and GnuPG still downloads them whole, 58 MiB unpacked, not 52, and
  holds 65 more at its peak, not 54. Cleaned, a version keeps 7 of them, not 54 (computed from the closures).

## Tests

- `test-seal`, in `seal-test/tools.nix`: on the programs in the `PATH` of the seal, the same image bit for bit by UEFI and BIOS as
  the whole GRUB; each program of GnuPG in the copy; its agent, and its end. In `damage.nix`: a damaged key.
- `test:host` refuses a whole GRUB by name. A whole GnuPG on a server it names by its weight, as `tests/sizes.json` lists none: systemd's
  import service brings a `gpg` of 1.3 MiB with the same name. In the installers the unit tests of the ISO and
  of the system in memory do, and `test-installer-memory` by its limit.
