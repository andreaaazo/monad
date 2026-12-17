<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# flake-modules: the composition root

- `nixos-modules.nix` says what monados is made of, once for the hosts, the
  docs, the tests and the benchmarks (the user decided):
  - `flake.nixosModules.slices`: `inputs.disko.nixosModules.disko`,
    `inputs.home-manager.nixosModules.home-manager`,
    `inputs.impermanence.nixosModules.impermanence` and `../modules`. It is
    what a slice needs to be built without a host, as the benchmarks do;
  - `flake.nixosModules.default`: `slices`, `../contracts/host`, `../core`
    and `../roles`. It is what every machine is made of.

  disko, home-manager and impermanence are frameworks, so the composition root
  wires them;
  passing `inputs` to the modules through `specialArgs` would let any slice
  reach any input.
- `hosts.nix` builds the machines. Its `mkHost` builds `nixosConfigurations.<name>` for every folder of `hosts/`
  from `nixosModules.default` plus two data modules:
  `{ _file = …/hosts/<name>/host.nix; monad.host = import …/hosts/<name>/host.nix; }` and
  `{ _file = ./hosts.nix; monad.host = { inherit name; facter = dir + "/facter.json"; }; }`.
  `_file` names the file where a definition is written, so an error points
  at it. `name` and `facter` belong to `hosts.nix`: no host file contains
  them, they follow from the folder. `facter` is only the path: NixOS reads
  the report itself.
- The second one also sets `system.configurationRevision` to the commit of the
  flake, so `nixos-version --json` says which one a machine runs, with `-dirty`
  for changes not committed. Every commit of the monorepo then makes another
  version of a machine, even when nothing else changed. Through `path:`, as
  `run` reads the flake, there is no commit and it stays `null`, so
  `task run` does not install again at every commit.
- `hosts.nix` also lists every host in `checks.<system>.<name>`, as its
  toplevel. Without it `nix flake check --no-build` reads only the
  assertions of a host, and neither its warnings nor an error deeper in
  its configuration (`top-level.nix` of nixpkgs; seen with both).
- `installer.nix` builds `packages.<system>.iso`, the ISO, `installer`, its
  program, and `test-iso`, the test that installs from it.
- `docs.nix` builds `packages.<system>.docs` (see `claude_docs/code/docs.md`).
- `benchmarks.nix` builds `packages.<system>.benchmark-<name>`, one for each
  benchmark of a slice (see `claude_docs/code/benchmarks.md`).
- `vm-tests.nix` builds `packages.<system>.test-slice`, a folder with one test for
  each slice that has one, and `test-host`, a folder with one for each host of
  `hosts/` (see `claude_docs/code/tests.md`).
- `tests.nix` sets `flake.lib.tests`, the unit tests (see `claude_docs/code/tests.md`),
  and hands them the packages of the flake, which `benchmarks/tests.nix` compares with
  the files of each benchmark.
  They are under `lib` because `nix flake check` knows that output, and warns
  about `tests` ("unknown flake output 'tests'").
- The composition root must stay free of logic: no conversions, no
  conditions. The user rejected a shorthand conversion in `mkHost` for this
  reason.
