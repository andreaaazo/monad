<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# docs

- `docs/options.md` is the reference of every `monad.*` option, generated
  from their descriptions, committed, and checked by `task docs:check`
  inside the root `task check`. `task docs` writes it.
- `docs/default.nix` is a `callPackage` function
  `{ lib, nixosOptionsDoc, options }:` that returns the `optionsCommonMark`
  of `nixosOptionsDoc` for `options.monad` only. Each declaration is named
  by its path in monados and linked relative to `docs/options.md`.
  `docs/default.nix` must be the function itself: `imports` works only for
  NixOS modules, and `callPackage` on `{ imports = …; }` fails with
  "'functionArgs' requires a function". The generator lives in `docs/`, as in
  nixpkgs (`nixos/doc/manual`), home-manager (`docs/`) and nix-darwin
  (`doc/manual`).
- `flake-modules/docs.nix` evaluates a machine from
  `nixosModules.default` plus `_module.check = false`, and passes its
  `options` to `docs/`. That machine has no host, and the check of every
  definition would read `disko.devices`: disko defines `boot` from it, so
  the check reads the role, which has no value ("The option `role' was
  accessed but has no value defined"). nixpkgs evaluates its own manual the
  same way (`nixos/modules/misc/documentation.nix`). Without the check, no
  platform is needed: the output is identical with or without
  `nixpkgs.hostPlatform`.
- An option without a description fails the build ("option … has no
  description"). A default that depends on `config` needs `defaultText`.
