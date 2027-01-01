# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  bulk,
  devices,
  disks,
  lib,
  script,
  ...
}:
let
  onEachType =
    see:
    lib.genAttrs [ "hdd" "nvme" "ssd" ] (
      type:
      see {
        holds = [
          "ai"
          "data"
          "gaming"
          "vms"
        ];
        inherit type;
      }
    );

  written = content: names: {
    inherit (content) extraArgs;
    created = script content.postCreateHook;
    mounted = script content.postMountHook;
    subvolumes = lib.mapAttrs (_: subvolume: {
      inherit (subvolume) mountOptions mountpoint;
    }) (lib.getAttrs names content.subvolumes);
  };

  onMain =
    main:
    written
      (devices {
        host = disks {
          main = main // {
            device = "/dev/disk/by-id/disk-example";
          };
        };
      }).main.content.partitions.system.content.content
      [
        "@data"
        "@gaming"
        "@models"
        "@vms"
      ];

  onBulk =
    changes:
    let
      inherit
        ((devices { host = disks { bulk = bulk // changes; }; })
          .bulk.content.partitions.bulk.content
        )
        content
        ;
    in
    written content (lib.attrNames content.subvolumes);

  mountedWith =
    mountOptions:
    lib.mapAttrs (_: mountpoint: { inherit mountOptions mountpoint; });

  inTheWholeBtrfs =
    steps:
    [
      "("
      "MNTPOINT=$(mktemp -d)"
      "mount \"$device\" \"$MNTPOINT\" -o subvol=/"
      "trap 'umount \"$MNTPOINT\"; rm -rf \"$MNTPOINT\"' EXIT"
    ]
    ++ steps
    ++ [ ")" ];

  mainWith = options: steps: {
    created = inTheWholeBtrfs steps;
    extraArgs = [
      "-f"
      "--csum"
      "xxhash"
      "-L"
      "monad"
    ];
    mounted = [ ];
    subvolumes =
      mountedWith
        (
          options
          ++ [
            "nosuid"
            "nodev"
            "X-mount.owner=1000"
            "X-mount.group=100"
          ]
        )
        {
          "@data" = "/persist/data";
          "@gaming" = "/persist/gaming";
          "@models" = "/persist/models";
          "@vms" = "/persist/vms";
        };
  };

  bulkWith = options: steps: {
    created = inTheWholeBtrfs steps;
    extraArgs = [
      "-f"
      "--csum"
      "xxhash"
      "-L"
      "bulk"
    ];
    mounted = [
      "[ ! -e /tmp/bulk.key ] || install -D -m 0400 /tmp/bulk.key /mnt/persist/keys/bulk.key"
    ];
    subvolumes =
      mountedWith
        (
          options
          ++ [
            "nosuid"
            "nodev"
            "X-mount.owner=1000"
            "X-mount.group=100"
            "nofail"
            "x-systemd.after=systemd-cryptsetup@bulk.service"
          ]
        )
        {
          "@data" = "/persist/bulk/data";
          "@gaming" = "/persist/bulk/gaming";
          "@models" = "/persist/bulk/models";
          "@vms" = "/persist/bulk/vms";
        };
  };
in
{
  testWritesEachKindOnTheMainDiskByItsType = {
    expr = onEachType onMain;
    expected = {
      hdd =
        mainWith
          [ "noatime" "compress=zstd:1" "autodefrag" ]
          [
            "btrfs property set \"$MNTPOINT/@models\" compression none"
            "btrfs property set \"$MNTPOINT/@data\" compression none"
            "btrfs property set \"$MNTPOINT/@gaming\" compression none"
            "chattr +C \"$MNTPOINT/@vms\""
          ];
      nvme =
        mainWith
          [ "noatime" "compress=zstd:1" ]
          [
            "btrfs property set \"$MNTPOINT/@models\" compression none"
            "btrfs property set \"$MNTPOINT/@data\" compression none"
            "btrfs property set \"$MNTPOINT/@gaming\" compression none"
            "chattr +C \"$MNTPOINT/@vms\""
          ];
      ssd =
        mainWith
          [ "noatime" "compress=zstd:1" ]
          [
            "btrfs property set \"$MNTPOINT/@data\" compression none"
            "btrfs property set \"$MNTPOINT/@gaming\" compression none"
            "chattr +C \"$MNTPOINT/@vms\""
          ];
    };
  };

  testWritesEachKindOnTheBulkDiskByItsType = {
    expr = onEachType onBulk;
    expected = {
      hdd = bulkWith [ "noatime" "autodefrag" ] [ "chattr +C \"$MNTPOINT/@vms\"" ];
      nvme = bulkWith [ "noatime" ] [ "chattr +C \"$MNTPOINT/@vms\"" ];
      ssd =
        bulkWith
          [ "noatime" "compress=zstd:1" ]
          [
            "btrfs property set \"$MNTPOINT/@data\" compression none"
            "btrfs property set \"$MNTPOINT/@gaming\" compression none"
            "chattr +C \"$MNTPOINT/@vms\""
          ];
    };
  };

  testCompressesNothingOnABulkDiskWithoutModels = {
    expr = onBulk {
      holds = [
        "data"
        "gaming"
        "vms"
      ];
      type = "ssd";
    };
    expected =
      let
        made = bulkWith [ "noatime" ] [ "chattr +C \"$MNTPOINT/@vms\"" ];
      in
      made // { subvolumes = removeAttrs made.subvolumes [ "@models" ]; };
  };
}
