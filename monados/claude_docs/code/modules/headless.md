<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Headless

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema: the switch |
| `virtualisation.nix` | what runs virtual machines and containers, turned off |
| `devices.nix` | what the hardware report turns on for a person, turned off; no fonts |
| `terminal.nix` | the description of kitty, the terminal of our workstation: without it `nano` and `clear` do not start on a server: `unknown terminal` (trial) |
| `tests.nix` | its unit tests, the switch on and off, on `tests/laptop.nix` |

## How it works

- `modules/headless/`: turned on for every server by `roles/base.nix`. A slice, not `core/`:
  a workstation wants its fingerprint reader and its cards.
- The hardware report alone turns programs on (`nixos/modules/hardware/facter/` of nixpkgs), so
  the same role gave another system on a PC with a monitor. Four of its guesses are for a
  person:
  - a monitor: Mesa and LLVM, and the card's driver in the initrd, where an NVIDIA one
    asks for a module that is not there;
  - a Bluetooth adapter: BlueZ and its service;
  - a fingerprint reader: `fprintd`, asked by `sudo`, `login` and `sshd`;
  - a webcam on Intel's IPU6: an unfree package, with which the system does not evaluate.
- The kernel still loads the driver of each device: the screen of a server shows its console.
- What is left of the report on a server is kernel modules, firmware, microcode, the cipher of the
  disks, and on a real AMD machine `amd_pstate=active`, which the `passive` of every server undoes. `testMakesTheSameServerOnEveryHardware` of
  `roles/tests.nix` compares four machines, a guest of KVM among them: units, programs, `/etc`,
  and the units, modules and parameters of the start. Its list names all that may differ.
- No server runs a virtual machine, and udev opens `/dev/kvm`, `/dev/vhost-net` and `/dev/vhost-vsock` to every account
  (`50-udev-default.rules`). facter asks for KVM with no switch (`virtualisation.nix`), udev loads it, and who
  opens the other two loads them: `boot.blacklistedKernelModules` stops all three (trial), not root by hand. A running
  server keeps them until its next start. In the cloud KVM loads where the provider nests.
- On Intel go `kvm`, `kvm_intel` and `irqbypass`, 1.8 MiB (`lsmod`, VM); on AMD, as `r2d2`, `kvm_amd` (not tried).
- `newuidmap` and `newgidmap` have no capability: only containers without root use it, and a Nix daemon that is
  not root, where ours is (`nix-daemon.nix`). Who keeps one: `modules/users/tests.nix`, by role; the VM test
  of `ssh`.
- A slice that runs either on a server takes its line out of `virtualisation.nix`.

## The weight of a server

`r2d2`, whose report has a monitor: 2497 MiB before, 1279 after, and 981 without
the firmware, on a newer nixpkgs where it was 1207 (`nix path-info --closure-size`, 2026-12-31).

| Left out | MiB | What no longer works on a server |
| --- | --- | --- |
| Mesa, LLVM and what they bring | 870 | OpenGL, Vulkan and video on the card, for any program |
| `nixos-rebuild`, `nixos-option`, `nixos-build-vms` (`modules/nix/tools.nix`) | 12, and Python | the three commands: `nh os switch`, `nh os rollback` |
| The sources of nixpkgs (`modules/nix/sources.nix`, ADR 0171) | 209 | `nix run nixpkgs#…` with no network |
| Python: those tools, and the end of a scrub (`modules/disks/cancel.nix`) | 138 | nothing: `python3` was never a command there |
| Fontconfig and DejaVu (`devices.nix`) | 2.7 | a font for a program that draws text |
| Firmware (`claude_docs/code/modules/firmware.md`); 204 stay | 226 | most cards for Wi-Fi, Bluetooth, sound or TV that ask for one |

- `test:host` fails when one of them is back on a server, and names it (any path named `source`):
  only a build knows the whole system, so no unit test can. Its size: `claude_docs/code/tests/size.md`.

## Rejected

| Option | Why not |
| --- | --- |
| The four lines in `core/`, undone by the slices of a workstation | nothing there turns the fingerprint reader on again: the workstation would lose it |
| `system.forbiddenDependenciesRegexes`, which refuses Python in the build | a service written in Python would stop the updates of its server; Perl alone is refused so, in `core/` (ADR 0095) |
| `hardware.facter.enable = false` | with it go the modules of the disks and of the network card |

## Open points

- A guest of Hyper-V, VirtualBox or Parallels gets the tools of its host from the report, those of
  Parallels unfree: no test covers them.
- A server that computes on its card or encodes video needs `hardware.graphics` back, and one that draws text
  `fonts.fontconfig`: by `mkForce`, in the slice of that service.
- No real server with a monitor tried.
