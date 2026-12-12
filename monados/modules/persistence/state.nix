# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.persistence;
in
{
  config = lib.mkIf cfg.enable {
    fileSystems.${cfg.root}.neededForBoot = true;

    monad.persistence = {
      directories = [
        "/var/lib/nixos"
        "/var/lib/systemd"
        "/var/log"
      ];
    };

    environment.persistence.${cfg.root} = {
      hideMounts = true;
      inherit (cfg) directories files users;
    };

    virtualisation.vmVariant.virtualisation.fileSystems.${cfg.root} = {
      fsType = "tmpfs";
      neededForBoot = true;
    };
  };
}
