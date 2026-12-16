<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Overview

How the parts of monados connect, from the data of a host to a machine that updates
itself. The first doc to read after `monados/CLAUDE.md`: it says only how the parts
meet, and each step names the doc that holds its facts.

## From the data of a host to its system

1. A host is data, in `hosts/<name>/`: `host.nix` holds every choice (the role and its
   settings, `stateVersion`, `timeZone`), `facter.json` the hardware, written by
   nixos-facter and filtered by `contracts/host/redact.nix`. Details:
   `claude_docs/code/hosts.md`.
2. `flake-modules/hosts.nix` builds `nixosConfigurations.<name>` for every folder of
   `hosts/`, from `nixosModules.default` of `flake-modules/nixos-modules.nix` (the
   slices with disko, home-manager and impermanence, the contract, `core/` and
   `roles/`) and the host data as `monad.host`. Details:
   `claude_docs/code/flake-modules.md`.
3. The contract, `contracts/host/`, types `monad.host` as a closed submodule and reads
   it whole with `deepSeq`, so a wrong value fails at evaluation. Details:
   `claude_docs/code/contracts.md`.
4. The role, exactly one, turns the slices on and passes its settings to their
   options, with the types of those options. A host never turns a slice on, and a
   slice never reads a role. Details: `claude_docs/code/roles.md`.
5. `core/` is on for every machine: the `minimal` and `perlless` profiles, the facter
   report, the name, `stateVersion` and the time zone, and the virtual machine of
   `task run`. Details: `claude_docs/code/core.md`.
6. A slice, `modules/<slice>/`, is one capability behind `monad.<slice>.enable`, off by
   default: its options, its settings in one file per topic, its tests. A slice
   computes what follows from the report (the disks read AES and the RAM, the graphics
   the cards), and uses another slice only through its options. Details:
   `claude_docs/code/modules.md`, then `claude_docs/code/modules/<slice>.md`.

What each layer may depend on is the table of principle 2, in
`claude_docs/principles.md`.

## From a change to the machines

1. On the PC: `task check` and `task test:unit`. Details: `claude_docs/code/scripts.md`,
   `claude_docs/code/tests.md`.
2. On a pull request, CI runs the four tasks of `task verify` of the root, one job
   each (`check`, `lint:commits`, `lock:check`, `test:unit`), and in the job of
   `lint:commits` the title of the pull request, which `verify` leaves out:
   `PR_TITLE='<title>' task lint:title`. `Gate` is green when all of them are. A red
   gate on `main` or on the pull request of a bot, and a scheduled workflow that fails,
   open an issue with the label `red`. Details: `claude_docs/topics/ci.md`.
3. After every merge, monadOS runs the tests in virtual machines (`test:slice`,
   `test:host`, `test:iso`) and the five benchmarks, and keeps its ISO. "monadOS Gate"
   is green when all of them are. Details: `claude_docs/topics/release.md`,
   `claude_docs/code/tests.md`, `claude_docs/code/benchmarks.md`.
4. On Sunday evening, again on Monday morning, or by hand, monadOS Release publishes
   the last commit green in CI and in monadOS, with the ISO that was tested and that
   monadOS attested, and moves the branch `stable` to it. Details:
   `claude_docs/topics/release.md`.
5. A machine updates with `nh os switch`, from the branch `stable` on GitHub. Its copy
   of the repo is in `/persist/monad`. Details: `claude_docs/code/modules/nix.md`.
6. Renovate updates `main`, every `flake.lock` within the hour. CI commits a new entry
   of the history of a benchmark, with its page, in `docs/benchmarks/` and
   `benchmarks/results/`. Details:
   `claude_docs/topics/release.md`, `claude_docs/code/benchmarks.md`.
7. Every morning and after each change, Settings compares the settings on GitHub that a
   key that only reads can see with `.github/settings.json`, which the owner rewrites
   with `task settings` after a change and compares whole with `task settings:check`.
   Details: `claude_docs/topics/ci/github.md`.

## A new machine

1. One ISO, without a network, holds the whole repo and the system of a reference
   workstation; a real host differs from it in a few small files, built on the spot.
   Details: `claude_docs/code/installer.md`.
2. `installer install <host>` copies the repo, writes `facter.json` from nixos-facter,
   asks only what `host.nix` lacks, with the questions derived from the types of
   `monad.host`, evaluates and builds before it erases a disk, then formats with disko
   and installs. Details: `claude_docs/code/installer.md`.
3. The machine is in `stable` from the first release that has its two files. Details:
   `claude_docs/code/modules/nix.md`.

## What is generated

- `docs/options.md`, from the descriptions of the options, by `task docs`; the pages
  and histories of the benchmarks, by CI; each `facter.json`, by nixos-facter; the
  locks. None is edited by hand, and `REUSE.toml` holds their license. Details:
  `claude_docs/code/docs.md`, `claude_docs/code/benchmarks.md`,
  `claude_docs/topics/ci/checks.md`.
