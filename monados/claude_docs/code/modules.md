<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# modules

The bricks, each behind an `enable` switch, off by default: a host never turns them on,
a role does. The doc of each slice is `claude_docs/code/modules/<slice>.md`.

## The slices

| Slice | What it is |
| --- | --- |
| `audio/` | the sound and its volumes |
| `bluetooth/` | Bluetooth and its pairings |
| `boot/` | GRUB and Plymouth |
| `desktop/` | the window manager |
| `disks/` | the disko layout of the workstation and the four NixOS settings it needs outside disko |
| `firmware/` | the firmware of PCs only |
| `graphics/` | the drivers of the graphics cards |
| `home/` | the settings and the programs of the person, through home-manager |
| `keyboard/` | the layout of the keyboard |
| `memory/` | the compression of the memory when the RAM fills up |
| `network/` | wired and Wi-Fi, DNS, time, firewall |
| `nix/` | the cleanup of Nix, the flakes, the place of the repo and where the updates come from |
| `persistence/` | what survives a reboot |
| `power/` | the power profiles of the processor |
| `users/` | the person who uses the machine |

## The layout of a slice

- `default.nix` is the index of the slice: its imports, nothing else, as in
  `core/`, `modules/` and `roles/` (the user decided).
- `options.nix` is the schema of the slice: its options and their types,
  nothing else.
- Everything the slice sets lives in one file per topic, named after the
  topic and not the program (`wifi.nix`, not `iwd.nix`), so the name of the
  file says where a setting is, and removing a topic deletes one file and one
  import (the user decided).
- A slice that uses the options of another, on 2026-12-16 (read with `grep` of
  `monad.<slice>` in `modules/`): `persistence` is used by `audio`, `bluetooth`,
  `disks`, `home`, `network`, `nix` and `users`; `users` by `audio`, `home` and
  `nix`; `nix` by `disks`. Removing one of these slices changes the others too
  (principle 1).
- An assertion lives in the file of the topic that needs it: in the
  persistence slice, what a read-only `/etc` needs is in `etc.nix`, next to
  the line that makes it read-only.
- A file of functions or values, not a module, is imported by the files
  that use it and is not listed in `imports`: `report.nix` and `keys.nix` of
  the disks slice, `redact.nix` of the contract.
- Every topic file wraps its settings in `lib.mkIf cfg.enable`. Without it
  the topic is on for every machine, whatever the role. `tests/slices.nix`
  evaluates `modules/` alone, every slice off, and fails if anything outside
  `monad` is set.
- `tests.nix` holds the unit tests of the slice. It is not a module:
  `tests/default.nix` lists it, so a new one is added there.
- `vm-test/`, where a slice has one, tests what only a whole machine shows. Its
  `machines.nix` is a NixOS test, which `flake-modules/vm-tests.nix` lists. See
  `claude_docs/code/tests.md`.
- `benchmark/`, where a slice has one, measures what its settings gain. Its
  `machines.nix` is a NixOS test and not a module of a machine:
  `flake-modules/benchmarks.nix` lists it. See `claude_docs/code/benchmarks.md`.
