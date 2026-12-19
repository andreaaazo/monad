<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# modules

The slices: one capability each, behind a switch that is off by default. A host never
turns them on; a role does (`claude_docs/code/roles.md`).

## The slices

| Slice | What it is | Doc |
| --- | --- | --- |
| `audio/` | the sound and its volumes | `claude_docs/code/modules/audio.md` |
| `bluetooth/` | Bluetooth and its pairings | `claude_docs/code/modules/bluetooth.md` |
| `boot/` | GRUB and Plymouth | `claude_docs/code/modules/boot.md` |
| `desktop/` | the window manager | `claude_docs/code/modules/desktop.md` |
| `disks/` | the disko layout, and the four NixOS settings it needs outside disko | `claude_docs/code/modules/disks.md` |
| `firmware/` | the firmware of PCs only | `claude_docs/code/modules/firmware.md` |
| `graphics/` | the drivers of the graphics cards | `claude_docs/code/modules/graphics.md` |
| `home/` | the settings and programs of the person, through home-manager | `claude_docs/code/modules/home.md` |
| `keyboard/` | the layout of the keyboard | `claude_docs/code/modules/keyboard.md` |
| `memory/` | the compression of the memory when the RAM fills up | `claude_docs/code/modules/memory.md` |
| `network/` | wired and Wi-Fi, DNS, time, firewall, TCP | `claude_docs/code/modules/network.md` |
| `nix/` | the cleanup of the store, flakes, the place of the repo, where updates come from | `claude_docs/code/modules/nix.md` |
| `persistence/` | what survives a reboot, and the read-only `/etc` | `claude_docs/code/modules/persistence.md` |
| `power/` | the power profiles of the processor, the firmware and the Intel and AMD graphics cards | `claude_docs/code/modules/power.md` |
| `users/` | the person who uses the machine, and the privileges | `claude_docs/code/modules/users.md` |

## A capability is a slice

- Code goes to `core/` only when every machine needs it; every other capability is a
  slice here, off by default, turned on by a role (the user decided). Audio, network,
  boot and Bluetooth are slices because a server is silent, may want another network or
  boot loader, and wants no Bluetooth. The Nix slice is a slice too, even if the store of
  every machine grows: a server will have a structure of its own (the user decided).
- What NixOS or facter turn on by themselves reaches a role without the slice: `core/`
  must then turn it off (Bluetooth is the known case, in
  `claude_docs/code/modules/bluetooth.md`).

## The layout of a slice

- One layout for all, decided by the user:
  - `default.nix` is the index: its imports and nothing else, as in `core/`, `modules/`
    and `roles/` (the user decided);
  - `options.nix` is the schema: the options and their types, nothing else (the user
    decided). Not in `default.nix`, the usual place in nixpkgs, because there it would
    not say that the schema is there;
  - everything the slice sets lives in one file per topic, named after the topic and not
    the program (`wifi.nix`, not `iwd.nix`), also when it holds one setting (the user
    decided). The name says where a setting is, and removing a topic deletes one file
    and one import. One exception, in the home slice: a topic with a file that is not a
    module is a folder (the user decided, ADR 0012; `claude_docs/code/modules/home.md`).
- The slices sit side by side, with no folder that groups them: fifteen need none (the
  user decided).
- An assertion lives in the file of the topic that needs it, so it goes with that topic:
  what a read-only `/etc` needs is in `persistence/etc.nix`, next to the line that makes
  it read-only.
- A file of functions or values is not a module: the files that use it import it, and
  `default.nix` does not list it. Today `report.nix` of `disks/` and of `graphics/`, and
  `keys.nix` of `disks/`. One file, so the value is written once.
- `tests.nix` holds the unit tests of the slice. It is not a module: `tests/default.nix`
  lists it, so a new one is added there too. The levels of the tests are in
  `claude_docs/code/tests.md`.
- `vm-test/`, today in `disks/` and `persistence/`, tests what only a whole machine shows:
  `machines.nix` is a NixOS test, listed in `flake-modules/vm-tests.nix`, and `steps.py`
  its steps.
- `benchmark/`, today in `audio/`, `boot/`, `disks/`, `memory/` and `network/`, measures
  what the settings gain: `machines.nix` is a NixOS test, not a module of a machine,
  listed in `flake-modules/benchmarks.nix`, and `measures.py` what is measured. What the
  benchmarks share is in `claude_docs/code/benchmarks.md`.
- The descriptions of the options become `docs/options.md` (`claude_docs/code/docs.md`).

## The switch

- `monad.<slice>.enable` is a `mkEnableOption`, so off by default. Every topic file wraps
  its settings in `lib.mkIf` of the switch, or of the switch and a narrower condition (a
  mode, a bulk disk, a CPU without AES). Without it the topic would be on for every
  machine, whatever the role.
- `tests/slices.nix` evaluates `modules/` alone, every slice off, and fails if anything
  outside `monad` is set.
- A setting with no obviously right value has no default, so the role must state it: the
  modes of audio, Bluetooth and Wi-Fi, the window manager, the disks, the battery, the
  layout of the keyboard, the user.

## How the slices use each other

- Only through the options of another slice, never its files (principle 1). On
  2026-12-18, by `grep` of `monad.<slice>` in the code of each slice, tests and
  benchmarks left out:

  | Slice | Used by |
  | --- | --- |
  | `persistence` | `audio`, `bluetooth`, `disks`, `home`, `network`, `nix`, `users` |
  | `users` | `audio`, `home`, `nix` |
  | `nix` | `disks` |

  Removing one of these three changes the slices that use it.
- A slice that uses another asserts that it is on, in the file that needs it, with a
  message that names the option to turn on: `audio`, `home` and `nix` need `users`;
  `users` and `disks` need `persistence`.
- The slice that uses a path owns it, as a read-only option, and the disk layout only
  mounts there: `monad.persistence.root` (`/persist`) and `monad.nix.repository`
  (`/persist/monad`). NixOS does the same with `boot.loader.efi.efiSysMountPoint`.
- A slice that needs a fact of NixOS asserts the fact, not the slice that gives it today:
  `persistence` asserts that resolvconf is off, a time zone is set and accounts are
  immutable; `boot` that the ESP is mounted; `nix` that GRUB is the boot loader;
  `memory` reads `swapDevices`, so it works with any layout.

## `modules/default.nix`

- It lists the fifteen slices by hand (principle 6). A new slice adds its folder and one
  line here, its unit tests in `tests/default.nix`, its doc and its line in the table
  above; removing it deletes the same, and changes the slices that use it.
- `flake-modules/nixos-modules.nix` imports it with disko, home-manager and impermanence
  as `nixosModules.slices`, which the VM tests of a slice and the benchmarks take without
  the contract, `core/` or `roles/` (`claude_docs/code/flake-modules.md`).

## Open points

- None.
