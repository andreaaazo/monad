# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices }:
let
  stick = "5d4b1808-be76-774d-88af-03c4c3a41761";

  place = "0x10";

  disk = serial: size: {
    inherit size;
    driveConfig.deviceExtraOpts = {
      inherit serial;
      id = serial;
    }
    // lib.optionalAttrs (serial == "virtual") { addr = place; };
  };

  images = sizes: {
    virtualisation = {
      emptyDiskImages = lib.mapAttrsToList disk sizes ++ [ (disk "stick" 64) ];
      graphics = false;
      restrictNetwork = true;
      vlans = [ ];
    };
  };

  withLayout =
    sizes: layout:
    { config, pkgs, ... }:
    let
      inherit (config.disko) devices;

      contents =
        map (array: array.content) (lib.attrValues devices.mdadm)
        ++ lib.concatMap (
          held: map (part: part.content) (lib.attrValues held.content.partitions)
        ) (lib.attrValues devices.disk);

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
        ../../../tests/without-a-role.nix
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
        disks = layout // {
          enable = true;
        };
        persistence.enable = true;
      };

      system.switch.enable = true;

      virtualisation = {
        diskImage = null;
        fileSystems =
          mount "@root" { neededForBoot = true; }
          // mount "@persist" { neededForBoot = true; }
          // lib.concatMapAttrs (set: _: mount "@${set}" { }) config.monad.disks.data
          // lib.mapAttrs' (
            _: disk:
            let
              esp = lib.findFirst (part: part.content.format or null == "vfat") null (
                lib.attrValues disk.content.partitions
              );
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

  withTrueKeys = sizes: settings: { pkgs, ... }: {
    imports = [
      (withLayout sizes {
        server = settings // {
          inherit stick;
        };
      })
    ];

    monad.disks.startProgram = lib.mkDefault "${pkgs.writeShellScript "no-update" ''
      [[ $1 != left-to-type ]] || echo nothing
    ''}";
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

  steps = python: [
    (python.callPackage ../../../tests/python.nix { } [ ./steps.py ])
  ];

  whole = sizes: {
    imports = [
      withQuickKeys
      (withLayout sizes { })
    ];
  };

  cloud = size: {
    imports = [
      (withLayout { virtual = size; } {
        virtual = "/dev/disk/by-path/pci-0000:00:${lib.removePrefix "0x" place}.0";
      })
    ];
    disko.devices.disk.main.content.partitions.system.content = quickKeys;
  };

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
