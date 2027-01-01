# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.desktop;
in
{
  config = lib.mkIf (cfg.enable && cfg.compositor == "hyprland") {
    assertions = [
      {
        assertion = config.monad.home.enable;
        message = "monad.desktop starts with the login of the person, which monad.home sets: enable monad.home.";
      }
    ];

    programs.hyprland.enable = true;
  };
}
