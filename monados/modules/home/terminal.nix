# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  lighter,
  pkgs,
  ...
}:
let
  cfg = config.monad.home;

  inherit (config.monad) users;
in
{
  config = lib.mkIf (cfg.enable && users.enable) {
    home-manager.users.${users.name}.programs.kitty = {
      enable = true;
      package = lighter {
        package = pkgs.kitty;
        unused = [ pkgs.shader-slang ];
      };
    };
  };
}
