<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# flake-modules

The composition root: the modules of flake-parts that wire every layer into the outputs
of the flake, and hold no logic.

## Files

| File | What it builds |
| --- | --- |
| `default.nix` | the list of the files below, by hand |
| `nixos-modules.nix` | `nixosModules.slices` and `nixosModules.default`: what monados is made of |
| `hosts.nix` | `nixosConfigurations.<name>` for every folder of `hosts/`, and `checks.<system>.<name>` |
| `installer.nix` | `packages.<system>.{installer,cloud}`, `iso`, `test-iso`, `test-installer{,-answers,-memory,-repository}`; `inMemory`, `lib.inMemory` |
| `docs.nix` | `packages.<system>.docs` |
| `benchmarks.nix` | `legacyPackages.<system>.benchmark-<name>`, one for each benchmark |
| `vm-tests.nix` | `legacyPackages.<system>.test-slice` and `test-host` (ADR 0158) |
| `lib.nix` | the option `flake.lib`: flake-parts merges no output it does not declare |
| `secrets.nix` | `lib.secrets.plan`, who owns, enters and leaves each secret |
| `tests.nix` | `lib.tests`, `lib.evaluated`, `test-disk-readable`, `test-disks-{arrays,cards,greeting}`, `test-health-greeting`, `test-monad-{disks,guard}`, `test-installer-{shapes,steps}`, `test-limited`, `test-python`, `test-scrub-cancel`, `test-seal`, `test-secrets-key`, `test-sizes`, `test-ssh-key`, `test-users-password`, `monad-disks`, `monad-guard`, the unit tests |

## One list of modules

- `nixos-modules.nix` says once what monados is made of, for the hosts, the ISO, the
  docs, the tests and the benchmarks (the user decided):
  - `nixosModules.slices`: the NixOS modules of disko, home-manager, impermanence and
    sops-nix, and `../modules`. It is what a slice needs to be built without a host, as the
    benchmarks and `test:slice` do;
  - `nixosModules.default`: `slices`, `../contracts/host`, `../contracts/person`, `../core`,
    `../roles`, and nixpkgs' commit and hash. Every machine is made of it.
- disko, home-manager, impermanence and sops-nix are frameworks, so the composition root wires
  them, and `inputs` never reaches a module: passed through `specialArgs`, it would let
  any slice reach any input (the user decided).
- The composition root has no logic: no conversion, no condition. The user rejected a
  shorthand conversion of the role in `mkHost` for this reason (the user decided).

## The hosts

- `hosts.nix` finds the hosts and the people by folder: every directory of `hosts/` and
  `people/` is one, with no line here. It is a discovery by folder, and its point (principle
  6); the other is `secrets.nix`, every `*.sops.json` of monados, so a file no host reads
  is checked too, and those of each person's folder, beside its `owner.pub`.
- `mkHost` builds each from `nixosModules.default`, every person
  (`claude_docs/code/people.md`) and two data modules. The first is
  the value of `hosts/<name>/host.nix` as `monad.host`, with `_file` set to that path,
  so an error points at the host file. The second, with `_file = hosts.nix`, sets
  `monad.host.name` (the folder), `monad.host.facter` (the path of `facter.json`) and
  `monad.host.recipient` (the path of `key.pub`, which may not exist yet):
  they follow from the folder, so no host file holds them, and the contract refuses one
  that tries (`claude_docs/code/contracts.md`). `facter` is only the path: NixOS reads the
  report itself.
- The second also sets `system.configurationRevision` to `self.rev`, or `self.dirtyRev`,
  or `null`, so `nixos-version --json` says which commit a machine runs, `-dirty` for
  changes not committed. Every commit of the monorepo makes another version of every
  machine, even when nothing else changed. Through `path:` there is no commit, and it is
  `null` (`<commit>-dirty` through `git+file:`), so `task run` does not reinstall each time.
- `checks.<system>.<name>` lists every host as its toplevel. `nix flake check` alone asks
  each `nixosConfigurations` only for the `type` of its toplevel, which checks the
  assertions and not the warnings (`checkAssertWarn config.assertions [ ]`, `top-level.nix` of the pinned nixpkgs); a check output
  evaluates the derivation, whose `buildCommand` checks the warnings too, and
  an error deeper in the configuration.

## The other outputs

- `installer.nix` evaluates the two reference machines, `nixosModules.default` with
  `reference.nix` or `server.nix` of `installer/iso/`, and hands the ISO their systems, the program, the
  repository (`installer/iso/repository.nix`), the store paths of every input but `self`, and
  the commit without `-dirty`. `installer` is the Go program, `test-iso` the driver of
  its test (`claude_docs/code/installer.md`).
- `docs.nix` evaluates `nixosModules.default` with `_module.check = false` and hands its
  `options` to `docs/` (`claude_docs/code/docs.md`).
- `benchmarks.nix` builds the driver of each benchmark, a line each, with
  `nixosModules.slices` as `slices`, the whole role as `module`, and `benchmarks/` as a
  Python package of the driver (`claude_docs/code/benchmarks.md`).
- `vm-tests.nix`: `test-slice` is a folder with the drivers of the tests of the slices, a
  line each, `pieces` for the rest of a cut one (ADR 0140), `module` for the whole role;
  `test-host` a folder with one for
  every host, so a new host needs no change (`claude_docs/code/tests/vm.md`).
- `vm-tests.nix` and `benchmarks.nix` turn off the documentation of the packages, not
  `man-db`: one that does not build would stop the test (`tests/nodes.nix`).
- `tests.nix` sets `lib.tests` from `tests/`, with `nixosModules.default` and the
  packages of the flake, which `benchmarks/tests.nix` compares with the files of each
  benchmark and `tests/nodes-test.nix` reads. They are under `lib` because `nix flake check`
  knows that output, and warns about an output `tests` (trial).

## Open points

- None.
