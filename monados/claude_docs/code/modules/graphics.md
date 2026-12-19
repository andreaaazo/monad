<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Graphics

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema |
| `report.nix` | what the slice reads of the report: a card, an Intel card, only recent NVIDIA cards; a value, not a module |
| `acceleration.nix` | 3D and video decoding, and the assertion that the report lists a card |
| `initrd.nix` | no driver of a graphics card in the initrd |
| `nvidia.nix` | the driver of NVIDIA |
| `amd.nix` | ABM off for the driver of AMD cards |
| `tests.nix` | the drivers of each mix of cards, Dynamic Boost, the license, the initrd, ABM off, no card |

## How it works

- The workstation turns it on with `battery`; the drivers follow the cards of the report,
  not the host (the user decided):

  | Card | 3D | Video decoding |
  | --- | --- | --- |
  | AMD | Mesa | Mesa |
  | Intel | Mesa | `intel-media-driver` from Broadwell on; the CPU before |
  | NVIDIA from Turing (GTX 16, RTX 20) on | its own driver, open kernel modules | its own driver |
  | older NVIDIA, or old and recent together | `nouveau` and Mesa, no CUDA | Mesa, or the CPU |
  | a virtual card | Mesa | the CPU |

- NVIDIA's driver on a recent card, for CUDA (the user decided); `allowUnfreePackages`
  names its package only. `1e02`, the lowest device of the open modules, is the limit
  (README of the driver), and covers cards to come, whose numbers grow.
- One old card puts every NVIDIA card on `nouveau`, which NVIDIA's driver turns off; such a
  machine is not refused (the user decided).
- `battery` turns on Dynamic Boost (`nvidia-powerd`) with NVIDIA's driver, to share one
  limit of power between processor and card (the user decided); in a VM it stops, with no
  failed unit.
- `initrd.nix` turns off `hardware.facter.detected.graphics`, which put the driver in the
  initrd only when a monitor was listed; the passphrase uses the firmware's display.
- `amd.nix` starts the kernel with `amdgpu.abmlevel=0`: ABM, which dims an AMD panel at the
  cost of its colours, stays off in every profile (the user decided, ADR 0016).
- At 0 the driver creates neither `panel_power_savings`, which `root` writes, nor, from Linux
  6.19, the property "ABM level" a compositor sets (`amdgpu_dm.c`); `root` can still reload
  the driver with -1.
- It has no condition: a stale report would lose the colours in silence, and without an AMD
  card the kernel ignores it; it applies from the next start.
- A unit test holds it with and without a battery, on four mixes of cards, both processor
  makers, real and virtual machines; another on a desktop like `vader`, hibernating, no
  `cppc`, a wide monitor, so a condition on it fails.
- `acpid` is off: NVIDIA's module turns it on, and nothing needs it.
- The power slice sets the profile of `xe` and `amdgpu` cards (`claude_docs/code/modules/power.md`).
- Microcode and the cards' firmware come through facter, on a real machine.

## When another setting is worth it

| Setting | When |
| --- | --- |
| `intel-vaapi-driver` | an Intel card older than 2015, and videos that load the CPU |
| `legacy_580`, with `open = false` | CUDA or games on NVIDIA older than Turing |
| `prime.offload.enableOffloadCmd` | a program stays on the slower of two cards (the user decided without it) |
| a newer kernel | a card newer than the kernel |

## Rejected

| Option | Why not |
| --- | --- |
| The free driver on a recent NVIDIA card | no CUDA (the user decided) |
| A driver in the initrd for each card | it can double the initrd, and the passphrase needs none (the user decided) |
| `NVreg_DynamicPowerManagement=0x00` | the card would never turn off (the user decided, ADR 0004) |
| `NVreg_EnablePCIeGen3=1` | it is for Kepler, which the open modules do not drive (the user decided, ADR 0007) |

## Open points

- No real card is tested, nor suspension and hibernation with NVIDIA (the user decided, ADR
  0008).
- Chosen and not built: `hardware.nvidia.powerManagement.finegrained` with `prime.offload`,
  for a notebook with an Intel or AMD card beside NVIDIA older than GA102, whose card
  otherwise never turns off (the user decided, ADR 0004).
- On the first notebook with an AMD panel: no `panel_power_savings` under its eDP connector.
- Dynamic Boost on the first NVIDIA laptop: whether it qualifies (its README,
  chapter 22), works with the CPU's registers closed (the user decided, ADR 0006), reaches
  `D3cold`, stutters games, or fights `power-saver`'s turbo off.
