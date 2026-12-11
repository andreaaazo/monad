# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  inherit (lib) types;

  declared =
    type:
    type
    // {
      emptyValue = { };
      substSubModules = modules: declared (type.substSubModules modules);
    };

  eachOnce =
    type:
    types.addCheck type lib.allUnique
    // {
      description = "${type.description}, each at most once";
    };

  kind = types.enum [
    "ai"
    "data"
    "gaming"
    "vms"
  ];

  disk =
    holds:
    declared (
      types.submodule {
        options = {
          device = lib.mkOption {
            type = types.strMatching "/dev/disk/by-id/[^/]+";
            description = "Stable id of the whole disk: a path in /dev/disk/by-id, not a -partN link.";
            example = "/dev/disk/by-id/nvme-Samsung_SSD_990_PRO_2TB_S7KHNJ0X000000X";
          };
          type = lib.mkOption {
            type = types.enum [
              "nvme"
              "ssd"
              "hdd"
            ];
            description = ''
              What the disk is; it sets the options of LUKS and btrfs:

              - `nvme`: an NVMe SSD (by-id `nvme-…`).
              - `ssd`: a SATA or USB SSD, or eMMC (by-id `ata-…` or `usb-…`, 0 in `/sys/block/<disk>/queue/rotational`).
              - `hdd`: a spinning disk (1 in `/sys/block/<disk>/queue/rotational`).
            '';
          };
          holds = lib.mkOption {
            type = declared (eachOnce holds);
            description = ''
              The large files the disk holds besides work, whose code and documents live in `/persist/home` on the system disk.
              Each gets its own subvolume, mounted at `/persist/<dir>` on the system disk and at `/persist/bulk/<dir>` on the second one:

              - `ai`: local models, in `@models` (dir `models`), compressed only on a SATA SSD.
              - `data`: media, archives and backups, in `@data` (dir `data`), never compressed.
              - `gaming`: games, in `@gaming` (dir `gaming`), never compressed.
              - `vms`: disk images of virtual machines and databases, in `@vms` (dir `vms`), never compressed and without copy-on-write.
            '';
          };
        };
      }
    );
in
{
  imports = [
    ./crypttab.nix
    ./initrd.nix
    ./layout.nix
    ./persist.nix
  ];

  options.monad.disks = {
    enable = lib.mkEnableOption "the disk layout of the workstation, partitioned and mounted by disko";
    main = lib.mkOption {
      type = disk (types.listOf kind);
      description = "The system disk.";
    };
    bulk = lib.mkOption {
      type = declared (types.nullOr (disk (types.nonEmptyListOf kind)));
      apply =
        bulk:
        lib.throwIf (
          bulk != null && bulk.device == config.monad.disks.main.device
        ) "monad.disks.bulk.device is the same disk as monad.disks.main.device." bulk;
      description = "Second disk, mounted under /persist/bulk and unlocked after the boot, which never waits for it; null when there is none. It is formatted only to hold something, so its holds is never empty.";
    };
    hibernation = lib.mkOption {
      type = types.bool;
      description = "Whether to add a swap file as large as the RAM, read from the facter report, to the system disk, to hibernate to.";
    };
    battery = lib.mkOption {
      type = types.bool;
      description = "Whether the machine runs on a battery: a BAT* entry in /sys/class/power_supply. On a battery, writes to an NVMe disk skip the dm-crypt write queue, which costs less CPU per byte.";
    };
  };
}
