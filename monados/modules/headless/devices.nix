# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }: {
  config = lib.mkIf config.monad.headless.enable {
    fonts.fontconfig.enable = false;

    hardware.facter.detected = {
      bluetooth.enable = false;
      camera.ipu6.enable = false;
      fingerprint.enable = false;
      graphics.enable = false;
    };
  };
}
