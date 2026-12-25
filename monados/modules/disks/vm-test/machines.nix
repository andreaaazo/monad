# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
  passphrase = "/tmp/passphrase";

  machine = {
    virtualisation = {
      emptyDiskImages = [
        {
          size = 8192;
          driveConfig.deviceExtraOpts.serial = "main";
        }
      ];
      graphics = false;
      restrictNetwork = true;
      vlans = [ ];
    };
  };
in
{
  name = "disks";

  globalTimeout = 5 * 60;

  qemu.forceAccel = true;

  nodes = {
    installer = {
      imports = [ machine ];

      boot.supportedFilesystems = [ "btrfs" ];
    };

    monados =
      { config, ... }:
      let
        system = config.disko.devices.disk.main.content.partitions.system.content;

        mount = name: {
          ${system.content.subvolumes.${name}.mountpoint} = {
            device = "/dev/mapper/${system.name}";
            fsType = system.content.type;
            neededForBoot = true;
            options = system.content.subvolumes.${name}.mountOptions ++ [
              "subvol=${name}"
            ];
          };
        };
      in
      {
        imports = [
          machine
          slices
        ];

        disko.devices.disk.main.content.partitions.system.content = {
          enrollRecovery = lib.mkForce false;
          extraFormatArgs = [
            "--cipher"
            "xchacha12,aes-adiantum-plain64"
          ];
          passwordFile = passphrase;
        };

        hardware.facter.report = {
          version = 1;
          system = "x86_64-linux";
          hardware = {
            cpu = [ { features = [ "aes" ]; } ];
            memory = [ ];
          };
        };

        monad = {
          disks = {
            enable = true;
            battery = false;
            bulk = null;
            hibernation = false;
            main = {
              device = "/dev/disk/by-id/virtio-main";
              holds = [ ];
              type = "ssd";
            };
          };
          persistence.enable = true;
        };

        networking.resolvconf.enable = false;
        services.userborn.enable = true;
        time.timeZone = "UTC";
        users = {
          mutableUsers = false;
          users.root.hashedPassword = lib.mkForce null;
        };

        virtualisation = {
          diskImage = null;
          fileSystems = mount "@root" // mount "@persist";
          useDefaultFilesystems = false;
        };
      };
  };

  testScript = { nodes, ... }: ''
    ${builtins.readFile ./steps.py}
    main(
        installer,
        monados,
        "${nodes.monados.system.build.diskoScript}",
        "${passphrase}",
    )
  '';
}
