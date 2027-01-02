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
| `devices.nix` | what the report turns on for a person, and fonts, turned off |
| `terminal.nix` | the description of kitty, the terminal of our workstation: without it `nano` and `clear` do not start on a server: `unknown terminal` (trial) |
| `names.nix`, `names-test.nix` | the names of makers in udev's database, left out; `test-headless-names`, in `test:unit` |
| `commands.nix` | NixOS's commands, less four that nobody calls, with one `coreutils` |
| `x11.nix` | `su` hands on no cookie of X11 |
| `cursor.nix` | the cursor, still: `headless/cursor.md` |
| `drivers.nix`, `drivers-test.nix` | the kernel's drivers that no server uses, left out: `headless/drivers.md` |
| `tests.nix` | its unit tests |

What a server leaves out, part by part: `claude_docs/code/modules/headless/left-out.md`.

## How it works

- `modules/headless/`: turned on for every server by `roles/base.nix`. A slice, not `core/`:
  a workstation wants its fingerprint reader and its cards.
- The hardware report alone turns programs on (`nixos/modules/hardware/facter/` of nixpkgs), so
  the same role gave another system on a PC with a monitor. Seven of its guesses are for a person
  at the machine, or for who runs the hypervisor:
  - a monitor: Mesa and LLVM, 870 MiB, and the card's driver in the initrd, where an NVIDIA one
    asks for a module that is not there;
  - a Bluetooth adapter: BlueZ and its service;
  - a fingerprint reader: `fprintd`, asked by `sudo`, `login` and `sshd`;
  - a webcam on Intel's IPU6: an unfree package, with which the system does not evaluate.
  - Hyper-V, VirtualBox, Parallels: the tools of the host, 138.6 MiB with Python on the first (computed), a service on the others.
    They tell the host the name and the addresses of its guest, and share folders. What a guest of Hyper-V needs to start stays, the
    drivers of its disk, card and keyboard, and `hv_utils`, by which the host shuts it down, in the initrd too.
- The screen of a server shows its console: the drivers of graphics cards stay.
- What is left of the report on a server is kernel modules, firmware, microcode, the cipher of the
  disks, and on a real AMD machine `amd_pstate=active`, which the `passive` of every server undoes. `testMakesTheSameServerOnEveryHardware` of
  `roles/tests.nix` compares eight machines, guests of KVM, Hyper-V, VirtualBox, Parallels and VMware among them: units, programs, `/etc`,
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
| GRUB and GnuPG but for what the seal calls, sbctl, the guard outside its archive | 65 | `sbctl`, `gpg` and `grub-*`, typed by hand |
| Firmware (`claude_docs/code/modules/firmware.md`); 156 stay | 275 | most cards for Wi-Fi, Bluetooth, sound or TV that ask for one |

- `man` came with `nixos-option`.
- `test:host` fails when one of them is back on a server, and names it (any path named `source`):
  only a build knows the whole system, so no unit test can. Its size: `claude_docs/code/tests/size.md`.

## Rejected

| Option | Why not |
| --- | --- |
| The four lines in `core/`, undone by the slices of a workstation | nothing there turns the fingerprint reader on again: the workstation would lose it |
| `system.forbiddenDependenciesRegexes`, which refuses Python in the build | a service written in Python would stop the updates of its server; Perl alone is refused so, in `core/` (ADR 0095) |
| `hardware.facter.enable = false` | with it go the modules of the disks and of the network card |

## Open points

- No guest of Hyper-V, VirtualBox, Parallels or VMware was started. On Hyper-V a processor added while it runs stays off; added
  memory does not (`CONFIG_MHP_DEFAULT_ONLINE_TYPE_ONLINE_AUTO`).
- A server that computes on its card, or encodes video, needs `hardware.graphics` back: the slice
  of that service turns it on.
- No real server with a monitor was tried.
