# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  encryptedIn =
    folder:
    lib.fileset.toList (
      lib.fileset.fileFilter (file: file.hasExt "sops.json") folder
    );
in
{
  flake.lib.secrets.plan = import ../modules/secrets/plan.nix {
    files = encryptedIn ../.;
    hosts = config.flake.nixosConfigurations;
    inherit lib;
    people = lib.mapAttrs (
      name: _:
      let
        dir = ../people + "/${name}";
      in
      {
        files = encryptedIn dir;
        owner = dir + "/owner.pub";
      }
    ) (lib.filterAttrs (_: type: type == "directory") (builtins.readDir ../people));
    root = ../.;
  };
}
