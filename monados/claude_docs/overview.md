<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Overview

How the parts of monados connect, from its data to what runs.

## From the data to what runs

1. A host is data, in `hosts/<name>/`: `host.nix` holds its choices (`user`,
   the role and its settings, `stateVersion`, `timeZone`), `facter.json` its
   hardware, by nixos-facter and `contracts/host/redact.nix`. A person is data too, once for
   all their machines, in `people/<name>/`, which their hosts name. Here they are invented; the real
   ones are in a folder of the owner's PC (ADR 0194), and each machine carries its own in `/etc/monad`. Details:
   `claude_docs/code/hosts.md`, `claude_docs/code/people.md`.
2. `flake-modules/hosts.nix` builds `nixosConfigurations.<name>` for every host of either, by `lib.machines`,
   from `nixosModules.default` of `flake-modules/nixos-modules.nix` (the slices with disko, home-manager, impermanence and sops-nix, the contract, `core/` and `roles/`), with
   the data of the host as `monad.host` and of the people as `monad.people`. Details: `claude_docs/code/flake-modules.md`.
3. The contract, `contracts/host/`, types `monad.host` as a submodule and reads it whole
   with `deepSeq`, so a wrong value fails at evaluation. Details:
   `claude_docs/code/contracts.md`.
4. `roles/host.nix` turns on the slices of every machine; the role, exactly one, an
   `attrTag`, its own. Both pass what the host chose to the options of the slices. Details:
   `claude_docs/code/roles.md`.
5. `core/` is on for every machine: the profiles, the hardware report, the identity of the
   machine, and the virtual machine of `task run`. Details: `claude_docs/code/core.md`.
6. A slice, `modules/<slice>/`, is one capability behind `monad.<slice>.enable`, off by
   default, with its options, one file per topic and its tests; it uses another slice only
   through its options. Details: `claude_docs/code/modules.md`, then
   `claude_docs/code/modules/<slice>.md`.
7. `lib.machines` builds the offline ISO of a folder; `installer install <host>`
   writes `facter.json`, asks only what `host.nix` and `person.nix` lack, then formats with disko and
   installs; `installer enroll <host>` adds the boot's keys to the firmware later.
   Details: `claude_docs/code/installer.md`. A cloud server is installed and mended from the
   PC instead, by a system in its memory: `claude_docs/code/installer/memory.md`.

## The layers

| Layer | May depend on | Must not |
| --- | --- | --- |
| `contracts/` | `lib` | any other layer |
| `modules/` | the contract, its own options, NixOS, `pkgs` | roles, hosts, the internals of other slices |
| `roles/` | the contract, the options of the modules, to set them and reuse their types | NixOS options directly, hosts |
| `core/` | the contract, NixOS, `pkgs` | roles, the internals of slices |
| `hosts/`, `people/` | their schema, as data | anything else |
| `flake-modules/` | every layer, to wire them | logic |
| `installer/`, `docs/` | the schema, NixOS, and for the ISO a reference machine | the behaviour of a machine |

## What ships, and where

- A release is an immutable GitHub release, with no file, of a commit tested by monadOS,
  tagged by the app `monad-release`, which then moves the branch `stable` to that commit
  (`scripts/release/publish`). A person builds the ISO from a folder, whose lock follows
  `stable` (`installer/README.md`). A workstation updates with `nh os switch --update` from the
  folder, in its `/persist/monad` (`modules/nix/updates.nix`), and rolls back
  to one of the three versions in GRUB's menu
  (`modules/boot/loader.nix`, `modules/nix/cleanup.nix`); a server, from its owner's PC, keeps two, and goes back
  unless confirmed twice. Details:
  `claude_docs/topics/release.md`, `claude_docs/code/modules/nix.md`.
- The critical parts: `modules/disks/` (the layout and the keys, applied at install),
  `modules/persistence/` (what survives the root emptied at boot), `modules/boot/`,
  `modules/users/` (the accounts and their privileges), `modules/network/` (the firewall,
  who gets an answer, DNS), `modules/nix/` (where a machine updates from), `modules/secrets/` (the key of each
  machine), `modules/ssh/` (who enters from another machine), `modules/folder/` (its history), `contracts/host/`, `core/` (on every machine),
  the inputs of `flake.nix` (Renovate moves their lock),
  `installer/` (it erases a disk), `scripts/release/`, `../.github/`. They set the
  full level of `claude_docs/critique.md`.

## The pipeline

- On a pull request into `main`, and after each merge, CI (`../.github/workflows/ci.yml`)
  runs the tasks of the root `task verify`, one job each, the title of the pull request,
  and the tests in virtual machines of the slices and hosts that changed; `Gate` is green when all of
  them are.
- After a merge, and of those that come during a run only after the last, monadOS
  (`../.github/workflows/monados.yml`) runs `test:slice`, `test:host`, `test:iso` and the
  seven benchmarks; `../armorer/` alone, or the results of the benchmarks, start no run.
- On Sunday at 20:17 and Monday at 08:17, time of Europe/Zurich, or by hand, monadOS
  Release (`../.github/workflows/monados-release.yml`) publishes the last commit green in
  both. A merge that changes that workflow starts monadOS Release Token,
  which takes the token of the release and publishes nothing. After each merge and
  each hour, Labels (`../.github/workflows/labels.yml`) sets on the pull requests the labels
  of their type and product, by which the notes of the release group them.
- Details: `claude_docs/topics/ci.md`, `claude_docs/topics/release.md`; the levels of the
  tests, `claude_docs/code/tests.md`.
