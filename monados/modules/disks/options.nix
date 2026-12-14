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

  wholeDisk =
    types.addCheck (types.strMatching "/dev/disk/by-id/[^/]+") (
      device: builtins.match ".*-part[0-9]+" device == null
    )
    // {
      description = "path of a whole disk in /dev/disk/by-id, not of a partition";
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
            type = wholeDisk;
            description = "Path of the whole disk in `/dev/disk/by-id`.";
            example = "/dev/disk/by-id/nvme-Samsung_SSD_990_PRO_2TB_S7KHNJ0X000000X";
          };
          type = lib.mkOption {
            type = types.enum [
              "nvme"
              "ssd"
              "hdd"
            ];
            description = "Kind of disk: `nvme`; `ssd` for a SATA or USB SSD or eMMC; `hdd` for a rotational disk.";
          };
          holds = lib.mkOption {
            type = declared (eachOnce holds);
            description = ''
              What the disk holds besides the system, each in a subvolume at `/persist/<dir>`, or `/persist/bulk/<dir>` on the bulk disk:

              - `ai`: local models, in `models`.
              - `data`: media, archives and backups, in `data`.
              - `gaming`: games, in `gaming`.
              - `vms`: VM images and databases, in `vms`, without copy-on-write.
            '';
          };
        };
      }
    );
in
{
  options.monad.disks = {
    enable = lib.mkEnableOption "the disk layout, built by disko";
    main = lib.mkOption {
      type = disk (types.listOf kind);
      description = "System disk.";
    };
    bulk = lib.mkOption {
      type = declared (types.nullOr (disk (types.nonEmptyListOf kind)));
      apply =
        bulk:
        lib.throwIf (
          bulk != null && bulk.device == config.monad.disks.main.device
        ) "monad.disks.bulk.device is the same disk as monad.disks.main.device." bulk;
      description = "Second disk, under `/persist/bulk`, or `null`. The boot never waits for it.";
    };
    hibernation = lib.mkOption {
      type = types.bool;
      description = "Whether to add a swap file twice as large as the RAM, to hibernate to. The system also swaps to it when the RAM is full.";
    };
    battery = lib.mkOption {
      type = types.bool;
      description = "Whether the machine has a battery: a `BAT*` in `/sys/class/power_supply`.";
    };
    reservedSize = lib.mkOption {
      type = types.ints.positive;
      readOnly = true;
      description = "What the layout takes on the main disk before any file, in MiB: `/boot` and the swap file. The installer refuses a disk that has no room for it and for the system.";
    };
  };
}
