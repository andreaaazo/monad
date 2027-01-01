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
  testHandsNoScreenToWhoChangesUserOnAServer = {
    expr = onEachRole (
      config:
      lib.attrNames (
        lib.filterAttrs (
          _: service: lib.hasInfix "pam_xauth" service.text
        ) config.security.pam.services
      )
    );
    expected = {
      cloud = [ ];
      server = [ ];
      workstation = [
        "su"
        "su-l"
      ];
    };
  };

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

  testLeavesOutOfAServerTheseCommandsOfNixosAlone = {
    expr =
      let
        commands = onEachRole (config: map lib.getName config.environment.corePackages);
      in
      {
        cloud = lib.subtractLists commands.cloud commands.workstation;
        server = lib.subtractLists commands.server commands.workstation;
      };
    expected = rec {
      cloud = [
        "bind"
        "coreutils-full"
        "cpio"
        "patch"
        "libressl"
      ];
      server = cloud;
    };
  };

  testGivesAServerTheCoreutilsOfItsPrograms = {
    expr = onEachRole (
      { environment, ... }:
      lib.filter (lib.hasPrefix "coreutils") (
        map lib.getName environment.systemPackages
      )
    );
    expected = {
      cloud = [ "coreutils" ];
      server = [ "coreutils" ];
      workstation = [ "coreutils-full" ];
    };
  };

  testKeepsTheCommandsThatAServerAloneAdds = {
    expr =
      let
        inherit
          ((machine {
            host = serverHost { };
            settings = { pkgs, ... }: { environment.corePackages = [ pkgs.hello ]; };
          }).config.environment
          )
          systemPackages
          ;
      in
      lib.intersectLists (map lib.getName systemPackages) [
        "bind"
        "hello"
      ];
    expected = [ "hello" ];
  };

  testLeavesDriversOutOfTheServersAlone = {
    expr = onEachRole (
      config:
      lib.hasSuffix "-modules-headless" (lib.head config.system.modulesTree.paths)
      .name
    );
    expected = {
      cloud = true;
      server = true;
      workstation = false;
    };
  };

  testKeepsTheDriversThatAServiceOfAServerAdds = {
    expr =
      let
        inherit
          (machine {
            host = serverHost { };
            settings = { config, ... }: {
              boot.extraModulePackages = [ config.boot.kernelPackages.r8125 ];
            };
          })
          config
          ;
      in
      map lib.getName (lib.tail config.system.modulesTree.paths);
    expected = [ "r8125" ];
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

  testKeepsTheCursorOfAServerStill = {
    expr = onEachRole (
      config: lib.filter (lib.hasPrefix "vt.") config.boot.kernelParams
    );
    expected = {
      cloud = [ "vt.cur_default=30482" ];
      server = [ "vt.cur_default=30482" ];
      workstation = [ ];
    };
  };
}
