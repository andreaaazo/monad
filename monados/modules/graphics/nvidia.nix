# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.graphics;

  report = import ./report.nix { inherit config lib; };

  turnsTheCardOff = cfg.battery && report.leavesTheNvidiaOnBesideAnother;
in
{
  config = lib.mkIf (cfg.enable && report.hasOnlyRecentNvidia) {
    hardware.nvidia = {
      dynamicBoost.enable = cfg.battery;
      moduleParams = lib.mkIf (cfg.battery && report.hasNvidiaFromGa102) {
        nvidia.NVreg_EnableS0ixPowerManagement = 1;
      };
      open = true;
      nvidiaSettings = false;
      powerManagement.finegrained = turnsTheCardOff;
      prime = lib.mkIf turnsTheCardOff (
        report.addresses // { offload.enable = true; }
      );
    };

    nixpkgs.config.allowUnfreePackages = [ "nvidia-x11" ];

    services = {
      acpid.enable = false;
      xserver.videoDrivers = [ "nvidia" ];
    };
  };
}
