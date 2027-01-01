# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  inputs,
  keyed,
  lib,
  ...
}:
let
  flakeOf =
    source:
    let
      flake = (import "${source}/flake.nix").outputs (
        inputs
        // {
          self = flake // {
            inherit inputs;
            outPath = "${source}";
          };
        }
      );
    in
    flake;

  withHosts =
    copied:
    lib.fileset.toSource {
      root = ../.;
      fileset = lib.fileset.unions [
        (import copied { inherit lib; })
        ../hosts
        ../people
      ];
    };

  updated = flakeOf (import ../modules/boot/vm-test/source.nix { inherit lib; });

  updates = updated.legacyPackages.x86_64-linux.test-slice.entries;

  next = test: updates.${test}.nodes.monados.system.build.next;

  evaluates = built: lib.hasSuffix ".drv" built.drvPath;

  systemsOf =
    source:
    lib.concatMap (
      host:
      map evaluates [
        host.config.system.build.diskoScript
        host.config.system.build.toplevel
      ]
    ) (lib.attrValues (flakeOf source).nixosConfigurations);

  memoryOf =
    source:
    let
      installer = import "${source}/flake-modules/installer.nix" {
        inherit inputs lib;
        config = {
          flake = flakeOf source;
          systems = [ "x86_64-linux" ];
        };
        inMemory = null;
        isoOf = null;
        offline = null;
      };
    in
    (installer._module.args.inMemory "alice" { alice.monad.people.alice = keyed; })
    .config.system.build.memory;
in
{
  testTheCopyOfUpdateCloudHoldsWhatItEvaluates = {
    expr = evaluates (next "update-cloud");
    expected = true;
  };

  testTheCopyOfUpdateRemoteHoldsWhatItEvaluates = {
    expr =
      let
        inherit (updated.lib.machines ../.) nixosConfigurations;
        inherit (nixosConfigurations.r2d2.config) monad;
        inherit (next "update-remote" monad) config;
      in
      {
        carried = lib.filter (lib.hasPrefix "monad/") (
          lib.attrNames config.environment.etc
        );
        made = evaluates config.system.build.toplevel;
      };
    expected = {
      carried = [
        "monad/flake.lock"
        "monad/flake.nix"
        "monad/hosts/r2d2/facter.json"
        "monad/hosts/r2d2/host.nix"
        "monad/hosts/r2d2/key.pub"
        "monad/people/luke/person.nix"
      ];
      made = true;
    };
  };

  testTheCopyOfTheInstallerHoldsWhatItEvaluates = {
    expr = lib.unique (systemsOf (withHosts ../installer/vm-test/copied.nix));
    expected = [ true ];
  };

  testTheCopyOfCloudUefiHoldsWhatItEvaluates = {
    expr =
      let
        source = withHosts ../installer/vm-test/cloud-copied.nix;
        flake = flakeOf source;
      in
      lib.unique (
        systemsOf source
        ++ [
          (evaluates (memoryOf source))
          (evaluates (flake.lib.machines source).packages.x86_64-linux.cloud)
          (builtins.pathExists (flake.templates.default.path + "/flake.nix"))
        ]
      );
    expected = [ true ];
  };
}
