<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What no cache has

`tests/test_cached.py`: what a machine builds by itself, since no public cache holds it, and what it downloads for that alone.

## Why

A server builds its own updates (ADR 0087), and the weekly cleanup takes the tools that build them. So a small thing of ours may
cost a large download at each update, which no limit on the size of a host sees: an overlay of `linux-firmware` made every AMD
machine build its microcode, 609 MiB to download for 0.3.

## How it works

- `OURS` lists what each host builds: a package by its name, and a file of the system, which has no version, by that of its recipe, when it asks
  for something that the machine does not keep. A new one is red and says what it asks for: take it from nixpkgs as it is, or list it, once you
  know what it downloads (`claude_docs/code/modules/boot/compile.md`).
- `TOOLS` lists, for the two servers, every package asked only to build: the whole firmware, the drivers of the kernel, Go. So a recipe that is
  listed and asks for one more is red too, as `monad-disks` with a C compiler again (`stdenv-linux`).
- What a machine keeps is what a text of its system names, or a folder of links: a unit, a script, `system-path`.
- It asks no cache. Nix gives the recipe of each package of nixpkgs as it is, and those of a bare NixOS: a package with the same recipe is in the
  cache, and a file that asks for no more than that of the bare NixOS is its usual cost, unlisted.
- nixpkgs is searched by name. One whose attribute has another name goes in `ELSEWHERE`, or its set in `sets`: in neither, it is red by
  mistake, never green by mistake.
- It asks `nix` alone: the tests run with no `nix-store` in their path.
- Seen red with the microcode as it was, with a compiler back in `monad-disks`, and with a new file that asks for gcc.
- `kitty`, `mesa`, `plymouth` and `xdg-desktop-portal` are copies of what the cache has, made lighter by `modules/lighter.nix`: nothing is
  compiled for them.
- `CARRIED`, `grub-i386-pc` and `unicode.pf2` are the parts of GRUB and GnuPG that the start calls
  (`claude_docs/code/modules/boot/carried.md`): nothing is compiled, but a new version of both downloads them whole, 58 MiB unpacked.
- `bluez` is compiled on each workstation for the fixes of security that nixpkgs lacks (`modules/bluetooth/fixes.nix`): it leaves the
  list with them.

## Not seen

- How large a download is: it needs the network. What `TOOLS` held on 2027-01-01, in MiB to download (narinfo of `cache.nixos.org`): `linux-firmware`
  609, `linux^modules` 128, `python3` 54, `go` 48, `grub` 5, `gnupg` 3, the others together under 2.
- A large download that a cache has and the machine keeps, as the kernel.
- A file of NixOS that a workstation has too, and that asks for more there: its name is unlisted, and a workstation has no `TOOLS`.
- What nixpkgs holds and its cache does not, as an unfree package or one whose build failed there.
