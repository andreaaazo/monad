# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.home;

  inherit (config.monad) users;
in
{
  config = lib.mkIf (cfg.enable && users.enable) {
    home-manager.users.${users.name} = {
      fonts.fontconfig.enable = false;
      manual.manpages.enable = false;
      programs.man.enable = false;
      xdg.mime.enable = !config.xdg.mime.enable;
    };
  };
}
