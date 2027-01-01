# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.awake;
in
{
  config = lib.mkIf cfg.enable {
    powerManagement.enable = false;

    services.logind.settings.Login.HandleLidSwitch = "ignore";

    systemd.sleep.settings.Sleep = {
      AllowHibernation = false;
      AllowSuspend = false;
    };
  };
}
