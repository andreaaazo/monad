<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Graphics

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema |
| `report.nix` | what the slice reads of the report; not a module |
| `acceleration.nix` | 3D, video decoding, an error with no card |
| `initrd.nix` | no graphics driver in the initrd |
| `nvidia.nix` | NVIDIA's driver, its card off when idle or suspended |
| `amd.nix` | ABM off for AMD cards |
| `unused.nix` | what no PC uses of Mesa and LLVM, left out |
| `tests.nix` | the unit tests |

## How it works

- The drivers follow the report, not the host (the user decided):

  | Card | 3D | Video decoding |
  | --- | --- | --- |
  | AMD | Mesa | Mesa |
  | Intel | Mesa | `intel-media-driver` from Broadwell on; the CPU before |
  | NVIDIA from Turing (GTX 16, RTX 20) on | its own driver, open kernel modules | its own driver |
  | older NVIDIA, alone or with a recent one | `nouveau` and Mesa, no CUDA | Mesa, or the CPU |
  | a virtual card | Mesa | the CPU |

- `unused.nix` copies LLVM without its static archives, 387 MiB, and Mesa without the Vulkan drivers
  this kernel has no module for, 99 (measured), by `lighter` (ADR 0261). A unit test names Mesa's
  drivers, to judge a new one.
- NVIDIA's driver on a recent card, for CUDA (the user decided); `1e02` is the lowest device
  of the open modules. `allowUnfreePackages` names its package only.
- One old card puts them all on `nouveau`, which NVIDIA's driver excludes; such a machine is
  not refused (the user decided).
- `battery` turns on Dynamic Boost (`nvidia-powerd`), one limit of power for processor and
  NVIDIA card (the user decided); in a VM it stops cleanly.
- `battery` turns off an idle NVIDIA card from `1f80` to below `2200` (TU117, TU116) beside
  one Intel or AMD card: below, an RTX 20 or Quadro RTX may not wake; from `2200` on the
  driver does (the user decided, ADR 0004, 0055).
- It is `finegrained` of nixpkgs: a module parameter and four udev rules.
- `prime` is under `lib.mkIf`: Nix reads a condition after `//` even with the slice off, and
  a server has no `battery`.
- `acpid`, from NVIDIA's module, is off: unneeded.
- `battery` turns on S0ix from `2200` on: a card awake in suspend to idle can keep the
  machine from its deepest sleep (the user decided, ADR 0060). The driver checks RTD3,
  self-refresh, which Turing lacks, and S0 idle in the firmware, where Linux picks s2idle
  but on few machines. Over 200 MB in use it stays on, over 256 its memory.
- `initrd.nix` turns off `hardware.facter.detected.graphics`, which put the driver there only
  with a monitor.
- `amd.nix` starts the kernel with `amdgpu.abmlevel=0`: ABM, which dims an AMD panel at the
  cost of its colours, stays off (the user decided, ADR 0016), whatever the report.

## When another setting is worth it

| Setting | When |
| --- | --- |
| `intel-vaapi-driver` | Intel before 2015, when videos load the CPU |
| `legacy_580`, with `open = false` | CUDA or games on NVIDIA older than Turing |
| `prime.offload.enableOffloadCmd` | a program stays on the slower card (the user decided) |

## Rejected

| Option | Why not |
| --- | --- |
| A driver in the initrd | the passphrase needs none (the user decided) |
| `AQ_DRM_DEVICES` | it cuts the outputs of the other card |
| `NVreg_DynamicPowerManagement=0x00` | the card would never turn off (the user decided, ADR 0004) |
| `mem_sleep_default=s2idle` | Linux picks it where S0ix works (ADR 0060) |
| `NVreg_EnablePCIeGen3=1` | for Kepler, not in the open modules (the user decided, ADR 0007) |

## Open points

- No real card is tested (ADR 0008), nor hibernation with NVIDIA, which can hang with a browser playing
  (issue 1329). On the first AMD or Intel: `vulkaninfo --summary` names it, a video decodes on it.
- On the first TU117 or TU116: `runtime_status` of the idle card is `suspended`; after an undock and a suspend, the journal has no `gpu_suspend.c`,
  `Xid` or `status=0x11` (issue 1372).
- On the first from GA102 on: S0ix is `Enabled` in `/proc/driver/nvidia/gpus/*/power`;
  `/sys/power/mem_sleep` has `[s2idle]`; then `/sys/power/suspend_stats/last_hw_sleep`
  is over 0 and the screen is back (issue 1637).
- On the first AMD panel: no `panel_power_savings`.
- Dynamic Boost on the first NVIDIA laptop: whether it qualifies (chapter 22 of its
  README), works with the CPU's registers closed (the user decided, ADR 0006), lets the
  card reach `D3cold`, stutters games, or fights `power-saver`'s turbo off.
