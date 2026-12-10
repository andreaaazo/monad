# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ inputs, lib, ... }:
let
  hostNames = lib.attrNames (
    lib.filterAttrs (_: type: type == "directory") (builtins.readDir ../hosts)
  );

  mkHost =
    name:
    let
      dir = ../hosts + "/${name}";
    in
    inputs.nixpkgs.lib.nixosSystem {
      modules = [
        ../contracts/host
        ../modules
        ../roles
        {
          _file = toString (dir + "/default.nix");
          monad.host = import dir;
        }
        {
          _file = toString ./hosts.nix;
          monad.host.name = name;
        }
      ];
    };
in
{
  flake.nixosConfigurations = lib.genAttrs hostNames mkHost;
}
