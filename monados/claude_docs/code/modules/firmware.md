<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Firmware

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the option |
| `unused.nix` | the firmware left out |

## How it works

- `modules/firmware/`: one option, `monad.firmware.enable`, turned on by the
  workstation. It drops three folders of `linux-firmware` that no PC uses: `qcom`
  (ARM chips and AI cards of Qualcomm), `mellanox` and `mrvl/prestera` (network switches).
  They are 380 MiB of 839, on every machine and in the ISO.
- It is an overlay: facter and NixOS name `pkgs.linux-firmware` in their lists, so
  without it both the whole package and ours would be on the machine. nixpkgs has
  no option to choose a part.
- The links that pointed into those folders go too, or the build of the system
  would find them broken.

## Open points

- A PC with a chip of Qualcomm, such as a Snapdragon laptop, needs `qcom`:
  monados is for `x86_64` only.
