<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Headless

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema: the switch |
| `devices.nix` | what the hardware report turns on for a person, turned off |
| `terminal.nix` | the description of kitty, the terminal of our workstation: without it `nano` and `clear` do not start on a server: `unknown terminal` (trial) |
| `tests.nix` | its unit test, with the switch on and off, on `tests/laptop.nix`, without `firmware`, which turns the webcam off too |

## How it works

- `modules/headless/`: turned on for every server by `roles/base.nix`. A slice, not `core/`:
  a workstation wants its fingerprint reader and its cards.
- The hardware report alone turns programs on (`nixos/modules/hardware/facter/` of nixpkgs), so
  the same role gave another system on a PC with a monitor. Four of its guesses are for a person
  at the machine:
  - a monitor: Mesa and LLVM, 870 MiB, and the card's driver in the initrd, where an NVIDIA one
    asks for a module that is not there;
  - a Bluetooth adapter: BlueZ and its service;
  - a fingerprint reader: `fprintd`, asked by `sudo`, `login` and `sshd`;
  - a webcam on Intel's IPU6, today `8086:9A19:17AA:508B` alone: a driver outside Linux, Intel's image
    libraries, a relay and rules. `ipu6-camera-bins` and `ivsc-firmware` are unfree, and with them the
    system does not evaluate. `firmware` turns it off for a workstation.
- The kernel still loads the driver of each device: the screen of a server shows its console.
- What is left of the report on a server is kernel modules, firmware, microcode, the cipher of the
  disks, and on a real AMD machine `amd_pstate=active`, which the `passive` of every server undoes. `testMakesTheSameServerOnEveryHardware` of
  `roles/tests.nix` compares four machines, a guest of KVM among them: units, programs, `/etc`,
  and the units, modules and parameters of the start. Its list names all that may differ.

## The weight of a server

`r2d2`, whose report has a monitor: 2497 MiB before, 1279 after, and 981 without
the firmware, on a newer nixpkgs where it was 1207 (`nix path-info --closure-size`, 2026-12-31).

| Left out | MiB | What no longer works on a server |
| --- | --- | --- |
| Mesa, LLVM and what they bring | 870 | OpenGL, Vulkan and video on the card, for any program; the console stays |
| `nixos-rebuild`, `nixos-option`, `nixos-build-vms` (`modules/nix/tools.nix`) | 12, and Python | the three commands: `nh os switch`, `nh os rollback` |
| The sources of nixpkgs (`modules/nix/sources.nix`, ADR 0171) | 209 | `nix run nixpkgs#…` with no network |
| Python: those tools, and the end of a scrub (`modules/disks/cancel.nix`) | 138 | nothing: `python3` was never a command there |
| Firmware (`claude_docs/code/modules/firmware.md`); 204 stay | 226 | most cards for Wi-Fi, Bluetooth, sound or TV that ask for one |

- `man` came with `nixos-option`, never as a command: no page was installed.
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
- A server that computes on its card, or encodes video, needs `hardware.graphics` back: the slice
  of that service turns it on.
- No real server with a monitor was tried.
