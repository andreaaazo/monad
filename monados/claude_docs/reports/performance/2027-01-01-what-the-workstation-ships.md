<!--
SPDX-FileCopyrightText: 2027 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Performance audit of what the workstation ships and starts, 2027-01-01

- Skill: /perf-analizza
- Commit: `8f53337d`

## Summary

- The size holds its limit: `vader` weighs 3381 MiB, 3474 allowed.
- 696 serve nobody. Without them download, memory and start stay the same.
- @@REST@@
- Worth the most: 4, 3, 2.

## Environment and method

- `vader` built whole with nixpkgs `0a961f2`, and each variant beside it: NAR sizes of the two closures
  compared, never summed. 4 was built alone, its difference computed.
- Who holds a path: every reference traced to its files, over 1037 paths.
- Disk: estimated, zstd 1 by 128 KiB. Download: `FileSize` of `cache.nixos.org`.
- @@VMENV@@
- The PC was at load 40 to 160: no time here is a figure. No real machine.

## Budgets, read or proposed

Read: `tests/sizes.json` and its 5%. Least gain, set before: 10 MiB by an option, 50 by code of ours.

## Baseline

MiB; the download of `vader` is 818.

| Change | At rest | On a disk | More at the peak |
| --- | --- | --- | --- |
| 1 | -11.2 | -5 | 0 |
| 2 | -74.3 | -25 | 83 |
| 3 | -117.8 | -45 | 3 |
| 4 | -492.8 | @@D4@@ | 368 |

- The peak lasts until the weekly cleanup, which drops the originals.
- @@RESTTABLE@@

## Profiles

| What | MiB | Who needs it today |
| --- | --- | --- |
| LLVM, Mesa | 861 | the screen, but for 4 |
| The font | 232 | user's decision (ADR 0064) |
| The sources | 211 | a workstation evaluates (ADR 0171) |
| Python | 138 | kitty; others name it too |
| ffmpeg | 84 | `libspa-videoconvert`, which PipeWire loads for video |
| Perl | 55 | TLP's settings, GRUB's menu |
| binutils | 37 | Hyprland's crash report |
| gettext, iso-codes | 46 | Git and home-manager; GTK and GStreamer |
| Dev outputs | 33 | nobody: hyprtoolkit and aws-c-cal have no `dev` |
| The second systemd | 20 | nobody (3) |

## Scorecard

| Dimension | Level | Before |
| --- | --- | --- |
| 3 Efficiency | 1: rest by hand | 1 |
| 4 Start | 3, not run again | 3 |
| 5 Size, 8 Guard | 3: a limit by role | 1, 3 |
| The rest | not applicable: out of this focus | |

## Proposals

Weights: gain 3, readability and security 2, characteristics 2, effort 1. All: Bloat-free; two-way door, a
revert, effort S; each lowers `tests/sizes.json`. The choice between the ways to copy: ADR 0261.

### 1. No nixos-option on any role

- It alone brings man-db and groff: `system.tools.nixos-option.enable`. Runner-up, `monad.nix.tools = false`: 0.9
  less, for dix.

### 2. kitty without the compiler of its shaders

- `slangc` runs for `custom_shaders` alone, which nobody sets (`kitty/shaders/slang.py`).

### 3. The portal without Flatpak, ModemManager and a second systemd

- Only `GI_TYPELIB_PATH` of its wrapper names flatpak, geoclue and umockdev; its programs, in C, read none.
- Runner-up, compiled here: 179 MiB more of tools. Without its tests it loses SVG icons and WAV sounds (trial).

### 4. LLVM without its archives, Mesa without the drivers of no PC

- 215 archives that only a compiler links; drivers this kernel has no module for. Found by
  `monados-ships-second`: my search read only the names of the outputs.
- No real AMD or Intel card has run it.

2, 3 and 4: @@PROOF@@

## Next

- For nixpkgs, six texts the owner may send: the four above, hyprtoolkit 27.7, aws-c-cal 5.1; the headers in each
  setuid wrapper, 7.3, have PR 532581.
- On every role: bcache, three commands; `host` 5.7, `nc` 3.0.

## Already the best

- PipeWire: both portals and WirePlumber hold the original, so a copy saves nothing.
- The GTK portal built here: 175 MiB for 11 s.

## To decide

By `manager-monados`, for the user: all four yes, 1 with the work that removes `monad.nix.tools`, kitty too though
its copy weighs 9 more than it saves. Waiting for the user: the texts.

@@CRITIQUE@@

## Sources

nixpkgs `0a961f2`, eight of its files on `master` `9b7b6359`, its PRs 162607 and 178007; kitty 0.51.1, the portal 1.22.1,
Mesa 26.3.3; Hydra 358919136.
