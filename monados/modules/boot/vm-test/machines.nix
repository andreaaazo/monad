# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  hostPkgs,
  lib,
  slices,
  ...
}:
let
  disk = serial: size: {
    inherit size;
    driveConfig.deviceExtraOpts.serial = serial;
  };

  machine = {
    virtualisation = {
      diskImage = null;
      graphics = false;
      restrictNetwork = true;
      useEFIBoot = true;
      vlans = [ ];
    };
  };
in
{
  name = "boot";

  globalTimeout = 40 * 60;

  qemu.forceAccel = true;

  extraPythonPackages = python: [
    (python.callPackage ../../../tests/python.nix { } [
      ../../../tests/typed.py
      ./steps.py
    ])
  ];

  nodes = {
    installer = { pkgs, ... }: {
      imports = [ machine ];

      environment.systemPackages = [
        pkgs.dosfstools
        pkgs.gnupg
        pkgs.python3Packages.virt-firmware
        pkgs.sbctl
      ];

      virtualisation.emptyDiskImages = [
        (disk "other" 64)
        (disk "esp" 1024)
      ];
    };

    monados = {
      imports = [
        machine
        slices
      ];

      monad = {
        boot.enable = true;
        persistence.enable = true;
      };

      networking.resolvconf.enable = false;
      services.userborn.enable = true;
      specialisation.second.configuration.boot.initrd.kernelModules = [ "loop" ];
      system.switch.enable = true;
      time.timeZone = "UTC";
      users = {
        mutableUsers = false;
        users.root.hashedPassword = lib.mkForce null;
      };

      virtualisation = {
        efi.keepVariables = false;
        emptyDiskImages = [
          (disk "other" 64)
          (disk "esp" 1024)
          (disk "persist" 256)
        ];
        fileSystems = {
          "/" = {
            device = "tmpfs";
            fsType = "tmpfs";
            options = [ "mode=0755" ];
          };
          "/persist" = {
            autoFormat = true;
            device = "/dev/disk/by-id/virtio-persist";
            fsType = "ext4";
            neededForBoot = true;
          };
        };
        installBootLoader = false;
        mountHostNixStore = true;
        useBootLoader = true;
        useDefaultFilesystems = false;
      };
    };
  };

  testScript =
    { nodes, ... }:
    let
      inherit (nodes) monados;
      second = monados.specialisation.second.configuration;
    in
    ''
      ${builtins.readFile ./machines.py}
      main(
          installer,
          monados,
          Boot(
              target="${monados.monad.boot.keys}",
              template="${monados.virtualisation.efi.variables}",
              seal="${lib.head (lib.splitString " " monados.boot.loader.grub.extraInstallCommands)}",
              modules="${lib.concatStringsSep " " (import ../image-modules.nix)}",
              efibootmgr="${hostPkgs.efibootmgr}/bin/efibootmgr",
              editenv="${hostPkgs.grub2_efi}/bin/grub-editenv",
              older="${monados.system.nixos.distroName} - All configurations",
              first_menu="${monados.system.build.installBootLoader}",
              second_menu="${second.system.build.installBootLoader}",
              first="${monados.system.build.toplevel}",
              second="${second.system.build.toplevel}",
          ),
      )
    '';
}
