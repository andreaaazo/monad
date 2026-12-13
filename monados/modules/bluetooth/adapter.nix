# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.bluetooth;
in
{
  config = lib.mkIf cfg.enable {
    monad.persistence.directories = [ "/var/lib/bluetooth" ];

    hardware.bluetooth = {
      enable = true;
      settings.General.FastConnectable = cfg.mode == "fast";
    };
  };
}
