# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  pkgs,
  ...
}:
let
  cfg = config.monad.home;

  inherit (config.monad) users;

  families = [ "JetBrainsMono Nerd Font" ];
in
{
  config = lib.mkIf (cfg.enable && users.enable) {
    home-manager.users.${users.name} = {
      fonts.fontconfig = {
        configFile.no-dejavu = {
          enable = true;
          settings.selectfont.rejectfont.glob = "${pkgs.dejavu_fonts.minimal}/*";
        };
        defaultFonts = {
          monospace = families;
          sansSerif = families;
          serif = families;
        };
      };
      home.packages = [ pkgs.nerd-fonts.jetbrains-mono ];
    };
  };
}
