<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Firmware

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema: the switch only |
| `unused.nix` | the firmware left out |

## How it works

- `modules/firmware/`: `monad.firmware.enable`, on for the workstation and the server at
  home. It drops three folders of `linux-firmware` that no PC uses: `qcom` (ARM chips and
  AI cards of Qualcomm), `mellanox` and `mrvl/prestera` (network switches). On linux-firmware
  20261124, the pinned version, they are about 380 MiB of 850 once compressed with zstd
  as NixOS installs them (measured with `du` on 2026-12-18), on every machine and in the
  ISO.
- It is an overlay: facter and NixOS name `pkgs.linux-firmware` in their lists, so
  without it both the whole package and ours would be on the machine. nixpkgs has no
  option to choose a part.
- The links that pointed into those folders go too, or the build of the system would
  find them broken.
## When another setting is worth it

| Setting | When |
| --- | --- |
| keeping `qcom` | a PC with a chip of Qualcomm, such as a Snapdragon laptop: monados is for `x86_64` only |

## Open points

- The slice has no `tests.nix`: no test checks that the three folders stay out.
