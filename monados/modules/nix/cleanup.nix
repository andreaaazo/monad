# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.nix;

  inherit (config.boot.loader) grub;

  retention = "14d";
  versions = toString grub.configurationLimit;
in
{
  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = grub.enable;
        message = "monad.nix keeps as many versions as the menu of GRUB shows: use GRUB.";
      }
    ];

    nix.buildLogRetention = retention;

    programs.nh.clean = {
      enable = true;
      extraArgs = "--keep ${versions} --keep-since ${retention}";
    };
  };
}
