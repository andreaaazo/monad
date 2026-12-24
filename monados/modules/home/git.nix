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
in
{
  config = lib.mkIf (cfg.enable && users.enable) {
    home-manager.users.${users.name}.programs.git = {
      enable = true;
      package = pkgs.gitMinimal;
      settings.user = {
        name = cfg.git.author;
        inherit (cfg.git) email;
      };
    };
  };
}
