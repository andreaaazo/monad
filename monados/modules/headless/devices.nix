# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  inherit (config.hardware.facter) detected;
in
{
  config = lib.mkIf config.monad.headless.enable {
    boot.initrd.availableKernelModules =
      lib.mkIf detected.virtualisation.hyperv.enable
        [
          "hv_netvsc"
          "hv_storvsc"
          "hv_utils"
          "hv_vmbus"
          "hyperv_keyboard"
        ];

    fonts.fontconfig.enable = false;

    hardware.facter.detected = {
      bluetooth.enable = false;
      camera.ipu6.enable = false;
      fingerprint.enable = false;
      graphics.enable = false;
      virtualisation = {
        oracle.enable = false;
        parallels.enable = false;
      };
    };

    virtualisation.hypervGuest.enable = false;
  };
}
