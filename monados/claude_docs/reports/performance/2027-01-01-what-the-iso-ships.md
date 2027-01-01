<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Performance audit of what the offline ISO ships, 2027-01-01

- Skill: /perf-analizza
- Commit: `8f53337d`, with the `installer/iso/` and the lock of `f32a7521` but for one test

## Summary

- The store of the ISO was 6020 MiB: 444 served no installation, some 212 of the image (computed).
- The heaviest had not been seen: two built initrds, 104 of the image.
- No limit on the size, by decision: tests name what may not come back.
- Worth the most: 1, 2.

## Environment and method

- Sizes: NAR; in the image, `mksquashfs` with the options of the ISO, each set of paths alone.
- Need: a store database with only what the ISO holds, ten hosts unlike its references, one thing out at a time.
- Proof: hosts built and installed in machines with no network.
- CI, `iso` of monadOS Compare, one pair: a size does not depend on the runner; no time is compared.

## Budgets, read or proposed

- Size: none (ADR 0066; the user decided). Read: 64 MiB of repository (ADR 0159); 4 GiB of memory, `least.nix`.

## Baseline

| CI | Before | After 1, 2 |
| --- | --- | --- |
| The image, MiB | CI | CI |
| Its store, compressed, MiB | CI | CI |
| Unpacked, MiB; paths | CI | CI |
| Ten hosts built, s each | 11 to 21 | CI |
| Power to prompt, s | 20 | CI |
| Least memory free of 4 GiB, MiB | 1629 | CI |

## Profiles

Of the image, MiB: firmware 400, NVIDIA's driver 339, LLVM 140, kernel modules 131, a font 124, the initrds 104, gcc 91,
Mesa 59, nixpkgs 48. Each build tool: `source/2027-01-01-what-the-iso-ships/entries.md`.

## Scorecard

| Dimension | Level | Before | Evidence |
| --- | --- | --- | --- |
| 1, 2, 4 | 1 | – | times by `test:iso`, no budget |
| 3 Efficiency | 1 | 1 | by hand |
| 5 Size | 1 | 1 | no limit: user's decision |
| 8 Guard | 1 | – | contents by tests, sizes by hand |

6, 7, 9: not applicable.

## Proposals

Weights: gain 3, security 2, characteristics 2, effort 1; each scored 0 to 3. All two-way, S; way back: revert.

### 1. The format of the disks with no compiler and no ZFS

- -297 unpacked, 95 in the image; in the memory of a cloud server the format takes 76, not 232.
- disko wraps nothing, yet asks for the wrapper that brings gcc; ZFS serves pools that our kernels cannot open.
- disko's script, two inputs changed, 19; ours 14; as it is 11. Out: an overlay of `writers` rebuilds systemd.
- Runner-up's case: `_scripts` is internal to disko. If it changes the evaluation stops; a copy drifts in silence.
- Proof: units on each role; no gcc in the store, `test:iso`.

### 2. The references without what nobody takes

- -147 unpacked, 117 in the image: two initrds, each with the name of its host; the GRUB of i386, which nothing starts;
  outputs that no system chose.
- An empty initrd 19, build inputs alone 13, as it is 11.
- Runner-up's case: nothing unused. But each host would build all that it shares with a reference.
- Risk: a host that asks for one stops at the build, before the erase.
- Proof: a unit for each cut; hosts beside another PC, `test:iso`.

### 3. No cache asked

- 0 MiB: nixpkgs added `cache.nixos.org` to the empty list. In `main` (#660).
- Cost: with a cable, a workstation in Hyper-V or Parallels no longer installs.
- Runner-up, another doc: a cable would change an installation. Proof: a unit.

## Next

- This folder out of the archives, by `export-ignore`: 5 unpacked; a download 7.29 to 5.21 MB.
- The `iso` benchmark in `main`: it is on a trial branch.
- With a cable the ISO asks NixOS's time servers and a fallback DNS.
- Upstream: its own initrd twice, 29.6; static libraries, 570 unpacked.

## Already the best

- The kernel that tries a firewall's rules, 17 in the image: each host has its own; a check takes 0.1 s.
- The server's firmware, 204: 0 in the image, the same files as a PC's.
- nixpkgs' source, 211: the lock holds the hash of it all.
- `zstd` 6: 19 saves 5%, for 23 times the CPU.

## To decide

By `manager-monados`: 1, 2, 3, yes; two prepared firewalls in place of that kernel, no.

## Sources

nixpkgs `0a961f2b`, disko `8eca3aab`, squashfs-tools 4.7.5, Nix 2.35.6, 2027-01-01. Not verified: a disk of ZFS
formatted by 1.
