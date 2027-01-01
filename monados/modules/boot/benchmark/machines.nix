# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  ruler,
  slices,
  ...
}:
let
  encrypted =
    { config, ... }:
    let
      inherit (config.boot.initrd) systemd;

      askPassword = "${systemd.package}/bin/systemd-ask-password";
    in
    {
      boot = {
        initrd.systemd = {
          services.passphrase = {
            requiredBy = [ "sysroot.mount" ];
            before = [ "sysroot.mount" ];
            unitConfig.DefaultDependencies = false;
            serviceConfig = {
              Type = "oneshot";
              ExecStart = "${askPassword} --no-output --timeout=0 Passphrase";
            };
          };
          storePaths = [ askPassword ];
        };
        kernelParams = [ "plymouth.ignore-serial-consoles" ];
      };

      environment.etc."benchmark.json".text = builtins.toJSON {
        settings.plymouth = config.boot.plymouth.extraConfig;
        versions = {
          NixOS = lib.version;
          Linux = config.boot.kernelPackages.kernel.version;
          Plymouth = config.boot.plymouth.package.version;
        }
        // ruler ./machines.nix;
      };

      virtualisation = {
        cores = 2;
        graphics = false;
        restrictNetwork = true;
        useEFIBoot = true;
        vlans = [ ];
      };
    };
in
{
  name = "boot";

  globalTimeout = 20 * 60;

  qemu.forceAccel = true;

  nodes = {
    nixos = {
      imports = [ encrypted ];

      boot.plymouth.enable = true;
    };

    monados = {
      imports = [
        encrypted
        slices
      ];

      monad = {
        boot.enable = true;
        persistence.enable = true;
      };

      networking.resolvconf.enable = false;
      services.userborn.enable = true;
      time.timeZone = "UTC";
      users = {
        mutableUsers = false;
        users.root.hashedPassword = lib.mkForce null;
      };

      virtualisation.fileSystems = {
        "/boot" = {
          device = "tmpfs";
          fsType = "tmpfs";
        };
        "/persist" = {
          device = "tmpfs";
          fsType = "tmpfs";
          neededForBoot = true;
        };
      };
    };
  };

  testScript = ''
    ${builtins.readFile ./measures.py}
    main(driver, [nixos, monados])
  '';
}
