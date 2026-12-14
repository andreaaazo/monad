# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.graphics;

  report = import ./report.nix { inherit config lib; };
in
{
  config = lib.mkIf (cfg.enable && report.hasOnlyRecentNvidia) {
    hardware.nvidia = {
      dynamicBoost.enable = cfg.battery;
      open = true;
      nvidiaSettings = false;
    };

    nixpkgs.config.allowUnfreePackages = [ "nvidia-x11" ];

    services = {
      acpid.enable = false;
      xserver.videoDrivers = [ "nvidia" ];
    };
  };
}
