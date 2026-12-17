<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Graphics

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the options |
| `report.nix` | what the slice reads from the facter report: the makers of the cards and the age of the NVIDIA ones |
| `acceleration.nix` | 3D and video decoding, and the assertion that the report lists a card |
| `initrd.nix` | no driver of a graphics card in the initrd |
| `nvidia.nix` | the driver of NVIDIA |

## How it works

- `modules/graphics/`: turned on by the workstation. The host chooses no driver:
  it follows from the cards of the report.

  | Card | 3D | Video decoding |
  | --- | --- | --- |
  | AMD | Mesa | Mesa |
  | Intel | Mesa | `intel-media-driver` (49 MiB), from Broadwell (2015) on; the CPU before |
  | NVIDIA from the GTX 16 and RTX 20 (Turing) on | its own driver, with the open kernel modules | its own driver |
  | older NVIDIA, or one old and one recent together | `nouveau` and Mesa, without CUDA | Mesa, or the CPU |
  | a virtual card | Mesa | the CPU |

- The driver of NVIDIA and not the free one on a recent card: it has CUDA, for
  the local models. It adds about 1.1 GiB. `allowUnfreePackages` names its
  package only, so no other program without a free license enters.
- Turing is the limit because the open modules support nothing older: `1E02` is
  the lowest device in their list (driver 620.85.02). The number grows with each
  generation, so a card that does not exist yet is already covered.
- One old card is enough to use `nouveau` for all: the driver of NVIDIA turns
  `nouveau` off, and the old card would have none.
- `monad.graphics.battery`, from the workstation setting `battery`, turns on
  Dynamic Boost (`nvidia-powerd`) with the driver of NVIDIA (the user decided): in
  a laptop the processor and the card share one limit of power, and it goes to the
  one that needs it. It is for laptops only (README of 620.85.02, chapter 22), so
  a desktop does not get it. In a VM without the card the service stops by itself
  and no unit fails.
- `initrd.nix` turns off `hardware.facter.detected.graphics`, which puts the
  driver in the initrd only when the report lists a monitor: the same machine
  gave two systems, depending on a cable. The prompt for the passphrase uses the
  display of the firmware (see `claude_docs/code/modules/boot.md`), and the driver comes after it. The initrd
  stays at 28 MB instead of 61 with `amdgpu`.
- `acpid` is off: the module of NVIDIA turns it on, and nothing here needs it.
- Microcode and the firmware of the cards come from NixOS, through facter, when
  the report says that the machine is not virtual.
- Verified on the pinned nixpkgs: ten machines evaluate without a warning (AMD,
  Intel and NVIDIA, old and recent, two laptops with two cards, a virtual one),
  and the laptop with Intel and NVIDIA and the one with an old NVIDIA were built.
  The whole of vader in a VM, with its driver out of the initrd: the prompt, the
  login, Hyprland, no failed unit. The driver of NVIDIA in a VM without its card:
  no failed unit.

## When another setting is worth it

| Setting | When |
| --- | --- |
| `intel-vaapi-driver` | an Intel card older than 2015 and videos that make the CPU work too much |
| `hardware.nvidia.branch = "legacy_580"`, with `open = false` | CUDA or games on an NVIDIA card older than Turing |
| `hardware.nvidia.prime.offload` | a laptop with two cards, when a program stays on the slower one: it adds a command to choose. Without it the system chooses (the user decided): the desktop uses the card of the built-in screen, and CUDA the one of NVIDIA |
| `hardware.nvidia.powerManagement.finegrained`, with `prime.offload` | a laptop with two cards and a GTX 16 or RTX 20, whose card otherwise never turns off. From the RTX 30 on the driver does it by itself (README of 620.85.02, chapter 21) |
| a newer kernel | a card that came out after the kernel in use |

## Open points

- No real card is tested, nor the suspension and the hibernation with NVIDIA.
- Dynamic Boost on the first laptop with NVIDIA, not tested:
  - whether it works at all: the service reads the power of the processor from
    `/dev/cpu/*/msr`, which the power slice keeps closed. `journalctl
    --unit=nvidia-powerd` says so. To open it is a choice of the user;
  - whether the card still turns off: `power_state` of its folder in
    `/sys/bus/pci/devices/` must say `D3cold` with nothing using it. Some users
    had to turn the service off (forum of NVIDIA, driver 550);
  - whether games stutter (issue 1061 of `open-gpu-kernel-modules`, open).
