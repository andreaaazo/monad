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
| `hosts.nix` | `lib.machines`, what a folder of machines gives; the machines of this one, with their `checks.<system>.<name>`; `templates.default` |
| `installer.nix` | `packages.<system>.{installer,cloud,cloud-server}`, `iso`, `test-cloud-server`, `test-installer{,-answers,-letters,-memory,-repository}`; `legacyPackages.<system>.test-iso`; `inMemory`, `isoOf` |
| `docs.nix` | `packages.<system>.docs` |
| `benchmarks.nix` | `legacyPackages.<system>.benchmark-<name>`, one for each benchmark |
| `vm-tests.nix` | `legacyPackages.<system>.test-slice` and `test-host` (ADR 0158) |
| `lib.nix` | the option `flake.lib`: flake-parts merges no output not declared |
| `secrets.nix` | `secretsOf`: the app `secrets`, and `lib.secrets.plan`, who reads each |
| `copy.nix` | `packages.<system>.restore`; `copyOf`: the app `copy`, and `copyOn`, with a machine's tools (`claude_docs/code/scripts/copy.md`) |
| `tests.nix` | `lib.tests`, `lib.evaluated`, `test-disk-readable`, `test-disks-{arrays,cards,greeting}`, `test-firmware-drivers`, `test-folder-{stick,terminal}`, `test-health-greeting`, `test-login-greetings`, `test-monad-{disks,folder,guard}`, `test-installer-{shapes,steps}`, `test-limited`, `test-python`, `test-scrub-cancel`, `test-seal`, `test-secrets-key`, `test-sizes`, `test-ssh-key`, `test-users-password`, `monad-disks`, `monad-folder`, `monad-guard`, the unit tests |

## One list of modules

- `nixos-modules.nix` says once what monados is made of (the user decided):
  - `nixosModules.slices`: the NixOS modules of disko, home-manager, impermanence and
    sops-nix, `../modules`, `lighter` and `monad.folder.copy`: a slice with no host, as in the benchmarks;
  - `nixosModules.default`: `slices`, `../contracts/host`, `../contracts/person`, `../core`,
    `../roles`, and nixpkgs' commit and hash.
- These four are frameworks, so the composition root wires
  them, and `inputs` never reaches a module: passed through `specialArgs`, it would let
  any slice reach any input (the user decided).
- No logic: no shorthand of the role in `mkHost` (the user decided).

## The hosts

- `lib.machines <folder>` gives the `nixosConfigurations` of the folder of an owner, whose
  `flake.nix` is `template/flake.nix` (ADR 0194), and of this repo: one function. One-way:
  others write that line, with `./.` or `self`.
- It gives `lib.inMemory.<person>` too (`claude_docs/code/installer/memory.md`), `lib.{copy,secrets}`, the apps `copy` and
  `secrets`, the packages `iso`, `iso-<host>` and `cloud`: its
  `flake.lock` pins them. Rejected: `--inputs-from`, no lock (trial).
- `scripts/test_folder.py` starts a folder by `nix flake init` and reads it. The
  template has no `flake.lock`: a folder starts from the newest release, and Renovate skips it (its `nix/extract.ts`, 44.257.9).
- Every directory of `hosts/` and `people/` is a host or a person, with no line here: discovery by
  folder is the point (principle 6). One of the two missing counts as empty, as in a new
  folder. The other: `secrets.nix`, every `*.sops.json`.
- `mkHost` builds each from `nixosModules.default`, every person
  (`claude_docs/code/people.md`) and two data modules. The first is
  `hosts/<name>/host.nix` as `monad.host`, with that path as `_file`, so an error names it. The second sets
  its `name`, `facter` (a path) and
  `recipient` (the path of `key.pub`, which may not exist yet):
  they follow from the folder, and the contract refuses a host file that sets them
  (`claude_docs/code/contracts.md`). It names what the machine carries too, `monad.nix.part`
  (`claude_docs/code/modules/nix/part.md`).
- The second also sets `system.configurationRevision` to the commit of monad, never of the folder:
  `nixos-version --json` says it, `-dirty` for changes not committed. So every commit makes another
  version of every machine, and an edit to one host only of that one. Through a `path:` with no `rev`, it
  is `null`, so `task run` does not reinstall each time.
- `checks.<system>.<name>` lists every host here as its toplevel. `nix flake check` alone asks
  each `nixosConfigurations` only for the `type` of its toplevel, which checks the
  assertions and not the warnings (`checkAssertWarn config.assertions [ ]`, `top-level.nix`); a check
  evaluates the derivation, warnings and deeper errors too.

## The other outputs

- `installer.nix` evaluates the two reference machines, `nixosModules.default` with
  `reference.nix` or `server.nix` of `installer/iso/`. `isoOf` hands the ISO their systems, the program, the
  folder (`data.nix`), the choices (`choices.nix`), the code (`repository.nix`), the store paths of each input but `self`,
  the commit, if clean (`claude_docs/code/installer.md`). This repo's `iso` is that of `installer/vm-test/folder.nix`.
- `docs.nix` evaluates `nixosModules.default` with `_module.check = false`, for `docs/` (`claude_docs/code/docs.md`).
- `benchmarks.nix` builds each benchmark's driver, with
  `nixosModules.slices` as `slices`, the whole role as `module`, `benchmarks/` as its
  Python package (`claude_docs/code/benchmarks.md`).
- `vm-tests.nix`: `test-slice` is a folder with the drivers of the tests of the slices, a
  line each, `pieces` for the rest of a cut one (ADR 0140), `module` for the whole role;
  `test-host` one for every host here (`claude_docs/code/tests/vm.md`).
- `vm-tests.nix` and `benchmarks.nix` turn off the documentation of the packages, not
  `man-db`: one that does not build would stop the test (`tests/nodes.nix`).
- `tests.nix` sets `lib.tests` from `tests/`, with `nixosModules.default` and the
  packages of the flake, which `benchmarks/tests.nix` and `tests/nodes-test.nix` read. They are under `lib` because `nix flake check`
  knows that output, and warns about an output `tests` (trial).

## Open points

- None.
