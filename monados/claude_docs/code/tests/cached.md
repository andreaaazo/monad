<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What no cache has

`tests/test_cached.py`: each package that a machine builds for itself, since no public cache holds it.

## Why

A server builds its own updates (ADR 0087), and the weekly cleanup takes the tools that build them. So a small package of ours may
cost a large download at each update, which no limit on the size of a host sees: an overlay of `linux-firmware` made every AMD
machine build its microcode, 609 MiB to download for 0.3.

## How it works

- `OURS` lists the packages of each host. A new one is red by its name: take it from nixpkgs as it is, or list it, once you know what
  building it downloads (`claude_docs/code/modules/boot/compile.md`).
- It asks no cache: it takes the recipe of every package of each system, and finds the same recipe in an unchanged nixpkgs, or in the
  system of a bare NixOS. A package of ours and one of nixpkgs that an overlay or a module changes have another recipe.
- nixpkgs is searched by name. One whose attribute has another name goes in `ELSEWHERE`, or its set in `sets`: in neither, it is red by
  mistake, never green by mistake.
- Red too when the list names a package that its host no longer builds.
- Seen red with the microcode as it was, on `r2d2` alone.
- `kitty`, `mesa` and `xdg-desktop-portal` are copies of what the cache has, made lighter by `modules/lighter.nix`: nothing is compiled for them.
  The test named them the day they came in.
- `CARRIED`, `grub-i386-pc` and `unicode.pf2` are the parts of GRUB and GnuPG that the start calls
  (`claude_docs/code/modules/boot/carried.md`): nothing is compiled, but a new version of both downloads them whole, 58 MiB unpacked.
- `bluez` is compiled on each workstation for the fixes of security that nixpkgs lacks (`modules/bluetooth/fixes.nix`): it leaves the
  list with them.

## Not seen

- A large download that a cache has, as `linux-firmware` at each of its versions, or the kernel's drivers, 128 MiB.
- What has no version, as the files of a system, its initrd and the images of the start: each system builds them.
- What nixpkgs holds and its cache does not, as an unfree package or one whose build failed there.
