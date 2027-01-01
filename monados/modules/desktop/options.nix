# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.desktop = {
    enable = lib.mkEnableOption "the desktop, without the settings of the person who uses it. It starts with the login of the first console, which `monad.home` sets";
    compositor = lib.mkOption {
      type = lib.types.enum [ "hyprland" ];
      description = "Program that draws the desktop and places the windows. Only one is installed.";
    };
  };
}
