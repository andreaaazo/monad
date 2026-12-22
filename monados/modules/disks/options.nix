# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  options,
  ...
}:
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

  diskType = types.enum [
    "nvme"
    "ssd"
    "hdd"
  ];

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
            type = diskType;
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
  serverDisk = declared (
    types.submodule {
      options = {
        device = lib.mkOption {
          type = wholeDisk;
          description = "Path of the whole disk in `/dev/disk/by-id`.";
          example = "/dev/disk/by-id/nvme-Samsung_SSD_990_PRO_2TB_S7KHNJ0X000000X";
        };
        type = lib.mkOption {
          type = diskType;
          description = "Kind of disk: `nvme`; `ssd` for a SATA or USB SSD or eMMC; `hdd` for a rotational disk.";
        };
      };
    }
  );

  refuse =
    server:
    let
      count = lib.length server.disks;
      kinds = lib.unique (map (disk: disk.type) server.disks);
    in
    lib.foldr (check: value: lib.throwIf check.when check.message value) server [
      {
        when = options.monad.disks.main.isDefined;
        message = "monad.disks.server and monad.disks.main are two layouts: set one of them.";
      }
      {
        when = server.alone && count != 1;
        message = "monad.disks.server.alone is true for one disk, and the server lists ${toString count}.";
      }
      {
        when = !server.alone && count == 1;
        message = "monad.disks.server lists one disk: set alone to true, which states that its death loses everything.";
      }
      {
        when = server.alone && server.fastStack != "md";
        message = "monad.disks.server.fastStack is md on a server alone, so that a second disk can join its data.";
      }
      {
        when = !lib.allUnique (map (disk: disk.device) server.disks);
        message = "monad.disks.server lists a disk twice.";
      }
      {
        when = lib.length kinds != 1;
        message = "monad.disks.server mixes kinds of disk (${lib.concatStringsSep ", " kinds}): only disks of one kind are laid out.";
      }
    ];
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
    server = lib.mkOption {
      type = declared (
        types.submodule {
          options = {
            disks = lib.mkOption {
              type = declared (types.nonEmptyListOf serverDisk);
              description = "The disks, in their order at format: disk `<n>` holds the partitions `esp-<n>`, `system-<n>` and `data-<n>`. A new disk is added at the end.";
            };
            systemSize = lib.mkOption {
              type = types.ints.positive;
              description = "Size of the member of the system on each disk, in MiB. The rest of the disk, after its ESP, holds the fast data.";
            };
            fastStack = lib.mkOption {
              type = types.enum [
                "md"
                "btrfs"
              ];
              description = "How the fast data were formatted, which a disk that joins keeps: `md`, RAID1 over dm-integrity under LUKS and btrfs; `btrfs`, RAID1 of btrfs over LUKS on each disk.";
            };
            alone = lib.mkOption {
              type = types.bool;
              description = "Whether the server has one disk, whose death loses everything: true for one disk, refused for two or more.";
            };
            stick = lib.mkOption {
              type = types.strMatching "[0-9a-f]{8}-([0-9a-f]{4}-){3}[0-9a-f]{12}";
              description = "PARTUUID of the GPT partition of the USB stick whose first 4096 bytes unlock the system. Without the stick, the boot asks for the recovery passphrase.";
            };
          };
        }
      );
      apply = refuse;
      description = "Disks of a server: the system on md RAID1 over dm-integrity, and the fast data, on every disk. Not with `main`.";
    };
    data = lib.mkOption {
      type = types.attrsOf types.path;
      readOnly = true;
      description = "Mount point of each data set of a server, for the `RequiresMountsFor` of the services that use it: a set whose disk is missing stays unmounted.";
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
