# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  laptop,
  lib,
  machine,
  onEachRole,
  serverHost,
  ...
}:
{
  testReadsNoFontsOnAServer = {
    expr = onEachRole (config: config.environment.etc ? fonts);
    expected = {
      cloud = false;
      server = false;
      workstation = true;
    };
  };

  testTurnsNothingOnForAPerson = {
    expr =
      map
        (
          enable:
          let
            inherit
              ((machine {
                host = serverHost { };
                hardware = laptop;
                settings.monad.headless.enable = lib.mkForce enable;
              }).config
              )
              boot
              hardware
              services
              ;
          in
          {
            bluetooth = hardware.bluetooth.enable;
            driver = lib.elem "nvidia" boot.initrd.kernelModules;
            fingerprint = services.fprintd.enable;
            mesa = hardware.graphics.enable;
            webcam = hardware.ipu6.enable;
          }
        )
        [
          true
          false
        ];
    expected = [
      {
        bluetooth = false;
        driver = false;
        fingerprint = false;
        mesa = false;
        webcam = false;
      }
      {
        bluetooth = true;
        driver = true;
        fingerprint = true;
        mesa = true;
        webcam = true;
      }
    ];
  };
}
