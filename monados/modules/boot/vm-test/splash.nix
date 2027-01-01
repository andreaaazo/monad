# SPDX-FileCopyrightText: 2027 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }: {
  name = "boot-splash";

  enableOCR = true;

  globalTimeout = 10 * 60;

  qemu.forceAccel = true;

  extraPythonPackages = python: [
    (python.callPackage ../../../tests/python.nix { } [
      ../../../tests/typed.py
      ./steps.py
    ])
  ];

  nodes.monados =
    { config, pkgs, ... }:
    let
      inherit (config.boot.initrd) systemd;

      cryptsetup = lib.getExe pkgs.cryptsetup;

      attach = "${systemd.package}/bin/systemd-cryptsetup";

      passphrase = pkgs.writeText "passphrase" "zyxz";
    in
    {
      imports = [
        slices
        ../../../tests/without-a-role.nix
      ];

      monad = {
        boot.enable = true;
        keyboard = {
          enable = true;
          layout = "ch";
        };
        persistence.enable = true;
      };

      boot = {
        initrd = {
          luks.forceLuksSupportInInitrd = true;
          systemd = {
            services.opened = {
              requiredBy = [ "sysroot.mount" ];
              before = [ "sysroot.mount" ];
              after = [
                "dev-vda.device"
                "plymouth-start.service"
              ];
              requires = [ "dev-vda.device" ];
              unitConfig.DefaultDependencies = false;
              serviceConfig = {
                Type = "oneshot";
                RemainAfterExit = true;
                ExecStartPre = "${cryptsetup} luksFormat --batch-mode --pbkdf pbkdf2 --pbkdf-force-iterations 1000 /dev/vda ${passphrase}";
                ExecStart = "${attach} attach opened /dev/vda";
              };
            };
            storePaths = [
              attach
              cryptsetup
              passphrase
            ];
          };
        };
        kernelParams = [ "plymouth.ignore-serial-consoles" ];
      };

      virtualisation = {
        diskImage = null;
        emptyDiskImages = [ 64 ];
        fileSystems = {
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
        graphics = false;
        restrictNetwork = true;
        useEFIBoot = true;
        vlans = [ ];
      };
    };

  testScript = ''
    ${builtins.readFile ./splash.py}
    main(monados)
  '';
}
