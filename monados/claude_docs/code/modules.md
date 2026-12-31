<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# modules

- Budget: 1000 words (the user decided, 2026-12-19)

The slices: one capability each, behind a switch that is off by default. A host never
turns them on; `roles/` does (`claude_docs/code/roles.md`).

## The slices

Each has its doc, `claude_docs/code/modules/<slice>.md`.

| Slice | What it is |
| --- | --- |
| `audio/` | the sound |
| `awake/` | no sleep, whoever asks |
| `bluetooth/` | Bluetooth and its pairings |
| `boot/` | GRUB and Plymouth |
| `desktop/` | the window manager |
| `disks/` | the disko layout, and the settings it needs outside disko |
| `firmware/` | firmware for PCs or servers |
| `folder/` | the folder's history |
| `graphics/` | the drivers of the graphics cards |
| `headless/` | nobody at the screen |
| `home/` | the settings and programs of the person |
| `journal/` | a journal on the disk, with its limits |
| `keyboard/` | the keyboard layout |
| `memory/` | the compression of the memory |
| `network/` | wired and Wi-Fi, DNS, time, firewall, TCP |
| `nix/` | the cleanup of the store, flakes, the repo, the updates |
| `persistence/` | what survives a reboot, the read-only `/etc` |
| `power/` | the power profiles of the processor, the firmware, the cards and their links |
| `secrets/` | the secrets of the repo, decrypted with the key of the machine |
| `ssh/` | the way in from another machine |
| `users/` | the person who uses the machine, and the privileges |

## A capability is a slice

- Code goes to `core/` only when every machine needs it; every other capability is a
  slice, turned on in `roles/` (the user decided): a server is silent, with no
  Bluetooth.
- The Nix slice is a slice too, even if every store grows (the user decided).
- What facter turns on by itself reaches a role without the slice: `headless/` turns it
  off on a server.

## The layout of a slice

One layout for all, decided by the user.

- `default.nix` is the index: its imports and nothing else, as in `core/`, `modules/`
  and `roles/` (the user decided).
- `options.nix` is the schema: the options and their types, nothing else (the user
  decided), not `default.nix` as in nixpkgs, which would not say where the schema is.
- Everything the slice sets lives in one file per topic, named after the topic and not
  the program (`wifi.nix`, not `iwd.nix`), also when it holds one setting (the user
  decided): removing a topic deletes one file and one import.
- One exception, in the home slice: a topic with a file that is not a module is a folder
  (the user decided, ADR 0012; `claude_docs/code/modules/home.md`).
- The slices sit side by side, with no folder that groups them (the
  user decided).
- An assertion lives in the file of the topic that needs it: what a read-only `/etc`
  needs is in `persistence/etc.nix`.
- A file of functions or values is not a module: the files that use it import it, and
  `default.nix` does not list it (`report.nix` of `disks/`, `graphics/` and `power/`,
  `keys.nix` of `disks/`).
- `tests.nix`, or `tests/` by topic, holds the unit tests of the slice, not a module:
  `tests/default.nix` lists it (`claude_docs/code/tests.md`).
- `vm-test/` tests what only a whole machine shows: `machines.nix` is a NixOS test,
  listed in `flake-modules/vm-tests.nix`, and `steps.py` its steps; more in one folder:
  `claude_docs/code/tests/vm.md`.
- `benchmark/` measures what the settings gain: `machines.nix` is a NixOS test, listed
  in `flake-modules/benchmarks.nix`, and `measures.py` what is measured
  (`claude_docs/code/benchmarks.md`).
- What a slice says to who enters a server: `claude_docs/code/modules/login.md`.

## The switch

- `monad.<slice>.enable` is a `mkEnableOption`, so off by default. Every topic file wraps
  its settings in `lib.mkIf` of the switch, or of the switch and a narrower condition, or
  the topic would be on for every machine.
- `tests/slices.nix` evaluates `modules/` alone, every slice off, and fails if anything
  outside `monad` is set.
- A setting with no obviously right value has no default, so the role must state it.

## How the slices use each other

- Only through the options of another slice, never its files (principle 1). Removing
  one changes the slices that use it:

  | Slice | Used by |
  | --- | --- |
  | `persistence` | `audio`, `bluetooth`, `boot`, `disks`, `folder`, `home`, `journal`, `network`, `nix`, `secrets`, `ssh`, `users` |
  | `users` | `audio`, `folder`, `home`, `nix`, `ssh` |
  | `network` | `ssh` |
  | `desktop`, `keyboard` | `home` |
  | `nix` | `disks`, `folder` |
  | `boot` | `nix` |

- A slice asserts only what it breaks without, or does nothing without; the message names the option to turn on (the user decided, ADR 0068).
- The rest, but a path, it uses while the other slice is on; the description of its option
  says what is lost, as `audio` and `nix` for `users`.
- Every machine uses persistence (the user decided): a slice that empties `/`, or breaks
  when a reboot loses its files, asserts `monad.persistence.enable`. One that only hands it
  folders, as `network`, does not.
- The slice that uses a path owns it, as a read-only option, and the disk layout only
  mounts there: `monad.persistence.root` (`/persist`) and `monad.nix.repository`
  (`/persist/monad`).
- A slice asserts the fact of NixOS it needs, not the slice that gives it:
  `persistence` that resolvconf is off, a time zone set and accounts immutable; `boot`
  that the ESP is mounted; `nix` that GRUB is the boot loader.

## `modules/default.nix`

- It lists the slices by hand (principle 6). A new one adds its folder and one
  line here, its unit tests in `tests/default.nix`, its doc and its line in the table
  above; removing it deletes the same.
- `flake-modules/nixos-modules.nix` exports it as `nixosModules.slices`, which VM
  tests and benchmarks take without the contract, `core/` or `roles/`
  (`flake-modules.md`), but `server-wide` (`modules/boot/wide.md`).

## Open points

- None.
