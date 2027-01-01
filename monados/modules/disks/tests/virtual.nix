# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  cloudHost,
  devices,
  lib,
  machine,
  script,
  serverHost,
  ...
}:
{
  testNamesTheDiskOfAProviderByItsPlaceAlone = {
    expr =
      lib.filter
        (name: (machine { }).options.monad.disks.virtual.type.check "/dev/disk/${name}")
        [
          "by-id/scsi-0QEMU_QEMU_HARDDISK_12345678"
          "by-path/ip-192.0.2.7:3260-iscsi-iqn.example-lun-1"
          "by-path/pci-0000:00:05.0"
          "by-path/pci-0000:00:05.0-part1"
          "by-path/pci-0000:00:05.0-scsi-0:0:0:0"
          "by-path/pci-0000:00:05.0-scsi-0:0:0:0-part2"
          "by-path/pci-0000:00:1f.2-ata-1"
          "by-path/pci-0000:00:1f.2-ata-1.0"
          "by-path/pci-0000:01:00.0-nvme-1"
          "by-path/pci-0000:01:00.0-sas-0x5000c500a1b2c3d4-lun-0"
          "by-path/virtio-pci-0000:00:05.0"
        ];
    expected = [
      "by-path/pci-0000:00:05.0"
      "by-path/pci-0000:00:05.0-scsi-0:0:0:0"
      "by-path/pci-0000:00:1f.2-ata-1"
      "by-path/pci-0000:00:1f.2-ata-1.0"
      "by-path/pci-0000:01:00.0-nvme-1"
    ];
  };

  testStartsFromEachKindOfDiskOfAProviderWhateverTheReportSaw = {
    expr =
      map
        (
          report:
          let
            inherit ((machine ({ host = cloudHost { }; } // report)).config.boot.initrd)
              availableKernelModules
              ;
          in
          lib.subtractLists availableKernelModules [
            "ahci"
            "nvme"
            "sd_mod"
            "virtio_blk"
            "virtio_pci"
            "virtio_scsi"
          ]
        )
        [
          { }
          {
            hardware.disk = [ { driver_modules = [ "virtio_blk" ]; } ];
            virtualisation = "kvm";
          }
        ];
    expected = [
      [ ]
      [ ]
    ];
  };

  testRefusesAVirtualDiskBesideAnotherLayout = {
    expr = devices {
      settings.monad.disks.virtual = "/dev/disk/by-path/pci-0000:00:05.0";
    };
    expectedError.msg = "monad.disks.virtual is a layout alone";
  };

  testEncryptsAllOfAVirtualDiskButItsStart = {
    expr =
      let
        inherit ((machine { host = cloudHost { }; }).config)
          boot
          disko
          fileSystems
          monad
          ;
        inherit (disko.devices.disk.main) content device;
      in
      {
        inherit device;
        fast = fileSystems.${monad.disks.data.fast}.options;
        made = content.partitions.system.content.content.extraArgs;
        inherit (boot.initrd.luks.devices.system)
          allowDiscards
          bypassWorkqueues
          crypttabExtraOpts
          keyFile
          ;
        found = boot.initrd.luks.devices.system.device;
        holds = lib.mapAttrs (_: partition: {
          inherit (partition) label;
          code = partition.type;
          number = partition._index;
          place = "${partition.start} ${partition.end} ${toString partition.alignment}";
          type = partition.content.type or null;
        }) content.partitions;
        unencrypted = lib.mapAttrs (_: fileSystem: fileSystem.device) (
          lib.filterAttrs (
            _: fileSystem:
            lib.hasPrefix "/dev/" fileSystem.device
            && fileSystem.device != "/dev/mapper/system"
          ) fileSystems
        );
        spinning = lib.any (fileSystem: lib.elem "autodefrag" fileSystem.options) (
          lib.attrValues fileSystems
        );
        rotates = lib.attrNames (
          lib.filterAttrs (
            _: fileSystem:
            fileSystem.fsType == "btrfs" && !(lib.elem "ssd" fileSystem.options)
          ) fileSystems
        );
      };
    expected = {
      allowDiscards = false;
      bypassWorkqueues = false;
      crypttabExtraOpts = [ "tries=0" ];
      device = "/dev/disk/by-path/pci-0000:00:05.0-scsi-0:0:0:0";
      fast = [
        "noatime"
        "compress=zstd:1"
        "ssd"
        "nosuid"
        "nodev"
        "subvol=@fast"
      ];
      found = "/dev/disk/by-partlabel/monad-part2";
      made = [
        "-f"
        "--csum"
        "xxhash"
        "-L"
        "monad"
      ];
      holds = {
        bios = {
          code = "EF02";
          label = "monad-part3";
          number = 3;
          place = "34 2047 1";
          type = null;
        };
        start = {
          code = "EF00";
          label = "monad-part1";
          number = 1;
          place = "0 +1G 0";
          type = "filesystem";
        };
        system = {
          code = "8309";
          label = "monad-part2";
          number = 2;
          place = "0 -0 0";
          type = "luks";
        };
      };
      keyFile = null;
      rotates = [ ];
      spinning = false;
      unencrypted."/boot" = "/dev/disk/by-partlabel/monad-part1";
    };
  };

  testGivesAnEnlargedDiskToTheSystemOfTheCloudAlone = {
    expr =
      lib.mapAttrs
        (
          _: settings:
          let
            inherit ((machine settings).config) boot fileSystems systemd;
            inherit (boot.initrd.systemd) repart services;
          in
          lib.optionalAttrs repart.enable {
            inherit repart;
            inherit (services.systemd-repart) before requiredBy wantedBy;
            inherit (systemd.repart) partitions;
          }
          // {
            afterTheStart = systemd.repart.enable;
            readsTheBackupTable = lib.elem "gpt" boot.kernelParams;
            grows = lib.attrNames (
              lib.filterAttrs (
                _: fileSystem: lib.elem "x-systemd.growfs" fileSystem.options
              ) fileSystems
            );
          }
        )
        {
          cloud.host = cloudHost { };
          server.host = serverHost { };
          workstation = { };
        };
    expected = {
      cloud = {
        afterTheStart = false;
        before = [ "systemd-cryptsetup@system.service" ];
        grows = [ "/" ];
        readsTheBackupTable = true;
        partitions."10-system".Type = "ca7d7ccb-63ed-4c53-861c-1742536059cc";
        repart = {
          device = "/dev/disk/by-partlabel/monad-part2";
          discard = false;
          empty = "refuse";
          enable = true;
          extraArgs = [ "--grain-size=1M" ];
        };
        requiredBy = [ ];
        wantedBy = [ ];
      };
      server = {
        afterTheStart = false;
        grows = [ ];
        readsTheBackupTable = false;
      };
      workstation = {
        afterTheStart = false;
        grows = [ ];
        readsTheBackupTable = false;
      };
    };
  };

  testOpensTheDiskOfTheCloudByThePassphraseOfTheInstallerAlone = {
    expr = {
      inherit
        ((devices { host = cloudHost { }; }).main.content.partitions.system.content)
        additionalKeyFiles
        askPassword
        enrollFido2
        enrollRecovery
        extraFormatArgs
        extraOpenArgs
        passwordFile
        settings
        ;
    };
    expected = {
      additionalKeyFiles = [ ];
      askPassword = false;
      enrollFido2 = false;
      enrollRecovery = false;
      extraFormatArgs = [
        "--sector-size"
        "4096"
        "--luks2-metadata-size"
        "64k"
      ];
      extraOpenArgs = [ ];
      passwordFile = "/tmp/recovery";
      settings.crypttabExtraOpts = [ "tries=0" ];
    };
  };

  testReadsThePassphraseAndTheDiskBeforeItWritesTheTable = {
    expr =
      let
        inherit (devices { host = cloudHost { }; }) main;
        beforeTheTable = lib.head (lib.splitString "sgdisk" main._create);
      in
      lib.filter (
        line: lib.hasPrefix "grep" line || lib.hasPrefix "monad-disk-readable" line
      ) (script beforeTheTable);
    expected = [
      "monad-disk-readable /dev/disk/by-path/pci-0000:00:05.0-scsi-0:0:0:0"
      "grep -Eqxz '[cbdefghijklnrtuv]{64}' /tmp/recovery"
    ];
  };

  testRefusesAVirtualDiskBesideTheDisksOfAServer = {
    expr = devices {
      host = serverHost { };
      settings.monad.disks.virtual = "/dev/disk/by-path/pci-0000:00:05.0";
    };
    expectedError.msg = "monad.disks.virtual is a layout alone";
  };
}
