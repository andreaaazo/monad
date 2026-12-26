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

  images = sizes: {
    virtualisation = {
      emptyDiskImages = lib.mapAttrsToList disk sizes ++ [ (disk "stick" 64) ];
      graphics = false;
      restrictNetwork = true;
      vlans = [ ];
    };
  };

  withTrueKeys =
    sizes: settings:
    { config, pkgs, ... }:
    let
      inherit (config.disko) devices;

      contents =
        map (array: array.content) (lib.attrValues devices.mdadm)
        ++ map (held: held.content.partitions.data.content) (
          lib.attrValues devices.disk
        );

      mount =
        name: extra:
        let
          filesystem =
            (lib.findFirst (content: content ? content.subvolumes.${name}) null contents)
            .content;
          subvolume = filesystem.subvolumes.${name};
        in
        {
          ${subvolume.mountpoint} = {
            inherit (filesystem) device;
            fsType = "btrfs";
            options = subvolume.mountOptions ++ [ "subvol=${name}" ];
          }
          // extra;
        };
    in
    {
      imports = [
        (images sizes)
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
      system.switch.enable = true;
      time.timeZone = "UTC";
      users = {
        mutableUsers = false;
        users.root.hashedPassword = lib.mkForce null;
      };

      virtualisation = {
        diskImage = null;
        fileSystems =
          mount "@root" { neededForBoot = true; }
          // mount "@persist" { neededForBoot = true; }
          // lib.concatMapAttrs (set: _: mount "@${set}" { }) config.monad.disks.data
          // lib.mapAttrs' (
            _: disk:
            let
              inherit (disk.content.partitions) esp;
            in
            lib.nameValuePair esp.content.mountpoint {
              inherit (esp) device;
              fsType = "vfat";
              options = esp.content.mountOptions ++ [ "x-systemd.device-timeout=30s" ];
            }
          ) devices.disk;
        useDefaultFilesystems = false;
      };
    };

  quickKeys = import ./quick-keys.nix;

  withQuickKeys =
    { config, ... }:
    let
      inherit (config.monad.disks.server) disks fastStack;

      encrypted =
        disk: disk.set == "large" || disk.set == "fast" && fastStack == "btrfs";
    in
    {
      disko.devices = {
        disk = lib.mkMerge (
          lib.imap0 (
            index: disk:
            lib.mkIf (encrypted disk) {
              "disk-${toString index}".content.partitions.data.content = quickKeys;
            }
          ) disks
        );
        mdadm =
          lib.genAttrs ([ "system" ] ++ lib.optional (fastStack == "md") "fast")
            (_: {
              content = quickKeys;
            });
      };
    };
in
{
  inherit stick withTrueKeys;

  installer = sizes: { pkgs, ... }: {
    imports = [ (images sizes) ];

    boot = {
      supportedFilesystems = [ "btrfs" ];
      swraid = {
        enable = true;
        mdadmConf = "PROGRAM ${lib.getExe' pkgs.util-linux "logger"}";
      };
    };

    environment.systemPackages = [ pkgs.gptfdisk ];
  };

  server = sizes: settings: {
    imports = [
      withQuickKeys
      (withTrueKeys sizes settings)
    ];
  };
}
