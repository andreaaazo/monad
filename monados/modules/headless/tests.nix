# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  cloudHost,
  example,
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

  testRunsVirtualMachinesOnAWorkstationAlone = {
    expr =
      let
        ofVirtualMachines = lib.filter (
          name: lib.hasPrefix "kvm" name || lib.hasPrefix "vhost" name
        );
      in
      lib.mapAttrs
        (
          _: host:
          map
            (
              feature:
              let
                inherit
                  ((machine {
                    inherit host;
                    cpus = [ { features = [ feature ]; } ];
                  }).config
                  )
                  boot
                  ;
              in
              {
                asked = ofVirtualMachines boot.kernelModules;
                refused = ofVirtualMachines boot.blacklistedKernelModules;
              }
            )
            [
              "svm"
              "vmx"
            ]
        )
        {
          cloud = cloudHost { };
          server = serverHost { };
          workstation = example;
        };
    expected =
      let
        onEachProcessor = refused: [
          {
            asked = [ "kvm-amd" ];
            inherit refused;
          }
          {
            asked = [ "kvm-intel" ];
            inherit refused;
          }
        ];
        never = onEachProcessor [
          "kvm-amd"
          "kvm-intel"
          "vhost_net"
          "vhost_vsock"
        ];
      in
      {
        cloud = never;
        server = never;
        workstation = onEachProcessor [ ];
      };
  };
}
