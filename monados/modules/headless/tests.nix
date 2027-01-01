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
  testKnowsTheTerminalOfTheWorkstationAndBringsNoneOfIt = {
    expr = onEachRole (
      config:
      map (package: package.outputName) (
        lib.filter (
          package: lib.getName package == "kitty"
        ) config.environment.systemPackages
      )
    );
    expected = {
      cloud = [ "terminfo" ];
      server = [ "terminfo" ];
      workstation = [ ];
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
                settings.monad = {
                  firmware.enable = lib.mkForce false;
                  headless.enable = lib.mkForce enable;
                };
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
