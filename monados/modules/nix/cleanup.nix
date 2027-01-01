# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.nix;

  inherit (config.monad.boot) versions;

  retention = "14d";

  leftovers = [ "nix-leftovers.service" ];

  inherit (config.programs) nh;
in
{
  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = versions != null;
        message = "monad.nix keeps as many versions as the menu of GRUB shows: use GRUB.";
      }
    ];

    nix.buildLogRetention = retention;

    programs.nh.clean = {
      enable = true;
      extraArgs = "--keep ${toString versions} --keep-since ${retention}";
    };

    systemd.services.nh-clean = lib.mkIf (!cfg.leftovers) {
      after = leftovers;
      requisite = leftovers;
      script = lib.mkForce "exec ${lib.getExe nh.package} clean profile ${nh.clean.extraArgs} /nix/var/nix/profiles/system";
    };
  };
}
