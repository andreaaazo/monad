# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.desktop;
in
{
  config = lib.mkIf cfg.enable {
    fonts.enableDefaultPackages = false;

    programs.xwayland.enable = false;

    services = {
      speechd.enable = false;
      xserver.desktopManager.runXdgAutostartIfNone = false;
    };
  };
}
