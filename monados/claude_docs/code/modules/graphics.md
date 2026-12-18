<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Graphics

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema |
| `report.nix` | what the slice reads from the facter report: whether it lists a card, an Intel card, and only recent NVIDIA cards. A value, not a module |
| `acceleration.nix` | 3D and video decoding, and the assertion that the report lists a card |
| `initrd.nix` | no driver of a graphics card in the initrd |
| `nvidia.nix` | the driver of NVIDIA |
| `tests.nix` | the unit tests: the driver chosen for each mix of cards, Dynamic Boost, the license, the initrd, a report without a card |

## How it works

- `modules/graphics/`: turned on by the workstation, which passes its setting `battery`.
  The host chooses no driver: it follows from the cards of the report (the user decided).

  | Card | 3D | Video decoding |
  | --- | --- | --- |
  | AMD | Mesa | Mesa |
  | Intel | Mesa | `intel-media-driver` (49 MiB, 26.3.5), from Broadwell (2015) on; the CPU before |
  | NVIDIA from the GTX 16 and RTX 20 (Turing) on | its own driver, with the open kernel modules | its own driver |
  | older NVIDIA, or one old and one recent together | `nouveau` and Mesa, without CUDA | Mesa, or the CPU |
  | a virtual card | Mesa | the CPU |

- The driver of NVIDIA and not the free one on a recent card: it has CUDA, for the local
  models (the user decided). It added about 1.1 GiB (measured). `allowUnfreePackages`
  names its package only, so no other program without a free license enters.
- Turing is the limit because the open modules support nothing older: `1E02` is the
  lowest device in their list (README of driver 620.85.02, the pinned one). The number
  grows with each generation, so a card that does not exist yet is already covered.
- One old card is enough to use `nouveau` for all: the driver of NVIDIA turns `nouveau`
  off, and the old card would have none. A machine with an old card is not refused:
  `nouveau` makes it work (the user decided: every hardware).
- `battery` turns on Dynamic Boost (`nvidia-powerd`) with the driver of NVIDIA (the user
  decided): in a laptop the processor and the card share one limit of power, and it goes
  to the one that needs it. It is for laptops only (README of 620.85.02, chapter 22), so
  a desktop does not get it. In a VM without the card the service stops by itself and no
  unit fails.
- `initrd.nix` turns off `hardware.facter.detected.graphics`, which puts the driver in the
  initrd only when the report lists a monitor (`facter/graphics/default.nix` of nixpkgs):
  the same machine gave two systems, depending on a cable. The prompt for the passphrase
  uses the display of the firmware (`claude_docs/code/modules/boot.md`), and the driver
  comes after it. The initrd stayed at 28 MB instead of 61 with `amdgpu` (measured).
- `acpid` is off: the module of NVIDIA turns it on with `mkDefault`, and nothing here
  needs it.
- The power of an Intel card on `xe` and of an AMD card on `amdgpu` in each profile is
  set by the power slice, through TLP, its only owner (`claude_docs/code/modules/power.md`).
- Microcode and the firmware of the cards come from NixOS, through facter, when the report
  says that the machine is not virtual (`facter/firmware.nix`).
- Verified on the pinned nixpkgs: ten machines evaluated without a warning (AMD, Intel and
  NVIDIA, old and recent, two laptops with two cards, a virtual one), and the laptop with
  Intel and NVIDIA and the one with an old NVIDIA were built. The whole of vader in a VM,
  with its driver out of the initrd: the prompt, the login, Hyprland, no failed unit. The
  driver of NVIDIA in a VM without its card: no failed unit.

## When another setting is worth it

| Setting | When |
| --- | --- |
| `intel-vaapi-driver` | an Intel card older than 2015 and videos that make the CPU work too much |
| `hardware.nvidia.branch = "legacy_580"`, with `open = false` | CUDA or games on an NVIDIA card older than Turing |
| `hardware.nvidia.prime.offload.enableOffloadCmd` | a laptop with two cards, when a program stays on the slower one: it adds the command `nvidia-offload` to choose. Without it the system chooses (the user decided): the desktop uses the card of the built-in screen, and CUDA the one of NVIDIA. Offload itself, without the command, adds no way to choose (`nvidia.nix:299-306,786-795` of nixpkgs) |
| `hardware.nvidia.powerManagement.finegrained`, with `prime.offload` and without its command | a notebook with exactly two cards, one Intel or AMD and an NVIDIA card older than GA102 (a device ID below `0x2200`), whose card otherwise never turns off: chosen, not built yet (the user decided, ADR 0004). From GA102 on, the driver does it by itself on a notebook (`dynamic-power.c` at 620.85.02; README of the driver, chapter 21) |
| a newer kernel | a card that came out after the kernel in use |

## Rejected

| Option | Why not |
| --- | --- |
| The free driver for a recent NVIDIA card | no CUDA (the user decided) |
| A driver in the initrd for each card | it can double the initrd, and the prompt for the passphrase does not need it (the user decided) |
| `NVreg_DynamicPowerManagement=0x00`, the intent of the README's "Power Management Disabled" | the card would never turn off, and no source gives the wake-up latency it saves (the user decided, ADR 0004) |
| `NVreg_EnablePCIeGen3=1`, as the README asks | it exists for Kepler cards, "completely unsupported" (`nv-reg.h` at 620.85.02), and the open modules drive nothing older than Turing (the user decided, ADR 0007) |

## Open points

- No real card is tested, nor the suspension and the hibernation with NVIDIA.
- Dynamic Boost on the first laptop with NVIDIA, not tested:
  - whether it works at all: the service reads the power of the processor from
    `/dev/cpu/*/msr`, which the power slice keeps closed (`journalctl
    --unit=nvidia-powerd` says so), though chapter 22 lists no registers among its
    requirements. The registers stay closed and the service on (the user decided,
    ADR 0006);
  - whether the card still turns off: `power_state` of its folder in
    `/sys/bus/pci/devices/` must say `D3cold` with nothing using it. Some users had to
    turn the service off (forum of NVIDIA, driver 550);
  - whether games stutter (issue 1061 of `NVIDIA/open-gpu-kernel-modules`, open on
    2026-12-18);
  - whether the laptop qualifies: chapter 22 asks Intel Comet Lake or AMD Renoir or
    newer and support in the firmware, and the slice turns it on with any card from
    Turing on and a battery;
  - whether it fights TLP: it writes `scaling_max_freq` of the CPU, on mains and on
    battery (chapter 22), while `power-saver` turns the turbo off.
- None of these is checked within the plan of power management, which has no step on
  real hardware (the user decided, ADR 0008): they wait for the first real machine.
