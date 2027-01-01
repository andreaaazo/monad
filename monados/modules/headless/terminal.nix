# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  pkgs,
  ...
}:
{
  config = lib.mkIf config.monad.headless.enable {
    environment.systemPackages = [ pkgs.kitty.terminfo ];
  };
}
