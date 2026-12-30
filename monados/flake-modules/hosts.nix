# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  inputs,
  lib,
  ...
}:
let
  namesIn =
    folder:
    lib.attrNames (
      lib.filterAttrs (_: type: type == "directory") (builtins.readDir folder)
    );

  people = lib.genAttrs (namesIn ../people) (
    name:
    let
      file = ../people + "/${name}/person.nix";
    in
    {
      _file = toString file;
      monad.people.${name} = import file;
    }
  );

  mkHost =
    name:
    let
      dir = ../hosts + "/${name}";
    in
    inputs.nixpkgs.lib.nixosSystem {
      modules = [
        config.flake.nixosModules.default
        {
          _file = toString (dir + "/host.nix");
          monad.host = import (dir + "/host.nix");
        }
        {
          _file = toString ./hosts.nix;
          monad.host = {
            inherit name;
            facter = dir + "/facter.json";
            recipient = dir + "/key.pub";
          };
          system.configurationRevision = inputs.self.rev or inputs.self.dirtyRev or null;
        }
      ]
      ++ lib.attrValues people;
    };
in
{
  _module.args = { inherit people; };

  flake.nixosConfigurations = lib.genAttrs (namesIn ../hosts) mkHost;

  perSystem.checks = lib.mapAttrs (
    _: host: host.config.system.build.toplevel
  ) config.flake.nixosConfigurations;
}
