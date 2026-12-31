# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  inputs,
  lib,
  secretsOf,
  ...
}:
let
  namesIn =
    folder:
    lib.optionals (builtins.pathExists folder) (
      lib.attrNames (
        lib.filterAttrs (_: type: type == "directory") (builtins.readDir folder)
      )
    );

  peopleOf =
    folder:
    lib.genAttrs (namesIn (folder + "/people")) (
      name:
      let
        file = folder + "/people/${name}/person.nix";
      in
      {
        _file = toString file;
        monad.people.${name} = import file;
      }
    );

  mkHost =
    folder: name:
    let
      dir = folder + "/hosts/${name}";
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
      ++ lib.attrValues (peopleOf folder);
    };

  machines =
    folder:
    let
      nixosConfigurations = lib.genAttrs (namesIn (folder + "/hosts")) (
        mkHost folder
      );

      secrets = secretsOf {
        inherit folder;
        hosts = nixosConfigurations;
        people = namesIn (folder + "/people");
      };
    in
    {
      nixosConfigurations = secrets.warnOfStrangers nixosConfigurations;
      apps.x86_64-linux.secrets = secrets.command;
      lib.secrets = { inherit (secrets) plan; };
    };
in
{
  _module.args.people = peopleOf ../.;

  flake = {
    lib = { inherit machines; };
    inherit (machines ../.) nixosConfigurations;
    templates.default = {
      description = "The folder of your machines and of the people who use them";
      path = ../template;
    };
  };

  perSystem.checks = lib.mapAttrs (
    _: host: host.config.system.build.toplevel
  ) config.flake.nixosConfigurations;
}
