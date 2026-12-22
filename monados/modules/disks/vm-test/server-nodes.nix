# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices }:
let
  stick = "5d4b1808-be76-774d-88af-03c4c3a41761";

  disk = serial: size: {
    inherit size;
    driveConfig.deviceExtraOpts = {
      inherit serial;
      id = serial;
    };
  };

  images = serials: {
    virtualisation = {
      emptyDiskImages = map (serial: disk serial 8192) serials ++ [
        (disk "stick" 64)
      ];
      graphics = false;
      restrictNetwork = true;
      vlans = [ ];
    };
  };
in
{
  inherit stick;

  installer = serials: { pkgs, ... }: {
    imports = [ (images serials) ];

    boot = {
      supportedFilesystems = [ "btrfs" ];
      swraid = {
        enable = true;
        mdadmConf = "PROGRAM ${lib.getExe' pkgs.util-linux "logger"}";
      };
    };

    environment.systemPackages = [ pkgs.gptfdisk ];
  };

  server =
    serials: settings:
    { config, pkgs, ... }:
    let
      md = settings.fastStack == "md";

      system = config.disko.devices.mdadm.system.content;

      carrier = "disk-${toString (lib.length settings.disks - 1)}";

      fast =
        if md then
          config.disko.devices.mdadm.fast.content
        else
          config.disko.devices.disk.${carrier}.content.partitions.data.content;

      mount = device: subvolumes: name: extra: {
        ${subvolumes.${name}.mountpoint} = {
          inherit device;
          fsType = "btrfs";
          options = subvolumes.${name}.mountOptions ++ [ "subvol=${name}" ];
        }
        // extra;
      };

    in
    {
      imports = [
        (images serials)
        slices
      ];

      environment.systemPackages = [ pkgs.gptfdisk ];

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
          server = settings // {
            inherit stick;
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
        fileSystems =
          mount "/dev/mapper/system" system.content.subvolumes "@root" {
            neededForBoot = true;
          }
          // mount "/dev/mapper/system" system.content.subvolumes "@persist" {
            neededForBoot = true;
          }
          // mount "/dev/mapper/${fast.name}" fast.content.subvolumes "@fast" { };
        useDefaultFilesystems = false;
      };
    };
}
