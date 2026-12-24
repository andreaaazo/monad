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

  hosts = config.flake.nixosConfigurations;
in
{
  flake.lib.secrets.plan = import ../modules/secrets/plan.nix {
    files = encryptedIn ../.;
    folders = lib.mapAttrs (
      name: _:
      let
        dir = ../hosts + "/${name}";
      in
      {
        files = encryptedIn dir;
        owner = dir + "/owner.pub";
      }
    ) hosts;
    inherit hosts lib;
    root = ../.;
  };
}
