# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  pkgs,
  ...
}:
let
  cfg = config.monad.disks;

  inherit (cfg)
    main
    bulk
    hibernation
    battery
    ;

  persist = config.monad.persistence.root;

  inherit (config.monad.nix) repository;

  inherit (import ./report.nix { inherit config lib; }) aes memoryBytes;

  noMemory = "The facter report lists no physical memory, so the swap file has no size.";

  mebibyte = 1024 * 1024;

  bootSize = 4 * 1024;

  swapSize =
    assert lib.assertMsg (memoryBytes > 0) noMemory;
    2 * ((memoryBytes + mebibyte - 1) / mebibyte);

  keys = import ./keys.nix { inherit persist; };

  installKey = "/tmp/bulk.key";

  hardened = [
    "nosuid"
    "nodev"
  ];

  btrfs =
    disk: compress:
    [ "noatime" ]
    ++ lib.optional compress "compress=zstd:1"
    ++ lib.optional (disk.type == "hdd") "autodefrag";

  luks =
    {
      name,
      disk,
      content,
    }:
    {
      type = "luks";
      inherit name content;
      extraFormatArgs =
        lib.optionals (!aes) [
          "--cipher"
          "xchacha12,aes-adiantum-plain64"
        ]
        ++ [
          "--sector-size"
          "4096"
          "--luks2-metadata-size"
          "64k"
        ];
      settings = lib.optionalAttrs (disk.type != "hdd") {
        allowDiscards = true;
        bypassWorkqueues = aes && disk.type == "ssd";
      };
      extraOpenArgs = lib.optionals (aes && disk.type == "nvme" && battery) [
        "--perf-no_write_workqueue"
      ];
      enrollRecovery = true;
    };

  kinds = {
    ai = {
      name = "@models";
      dir = "models";
      compress = disk: disk.type == "ssd";
      cow = true;
    };
    data = {
      name = "@data";
      dir = "data";
      compress = _: false;
      cow = true;
    };
    gaming = {
      name = "@gaming";
      dir = "gaming";
      compress = _: false;
      cow = true;
    };
    vms = {
      name = "@vms";
      dir = "vms";
      compress = _: false;
      cow = false;
    };
  };

  held = disk: map (kind: kinds.${kind}) (lib.sort lib.lessThan disk.holds);

  bulkCompress = lib.any (kind: kind.compress bulk) (held bulk);

  properties =
    disk: fsCompress:
    let
      uncompressed = map (kind: kind.name) (
        lib.filter (kind: fsCompress && !kind.compress disk && kind.cow) (held disk)
      );
      nocow = map (kind: kind.name) (lib.filter (kind: !kind.cow) (held disk));
    in
    lib.optionalString (uncompressed ++ nocow != [ ]) ''
      (
        MNTPOINT=$(mktemp -d)
        mount "$device" "$MNTPOINT" -o subvol=/
        trap 'umount "$MNTPOINT"; rm -rf "$MNTPOINT"' EXIT
        ${
          lib.concatMapStrings (name: ''
            btrfs property set "$MNTPOINT/${name}" compression none
          '') uncompressed
        }${
          lib.concatMapStrings (name: ''
            ${lib.getExe' pkgs.e2fsprogs "chattr"} +C "$MNTPOINT/${name}"
          '') nocow
        }
      )
    '';

  dataSubvolumes =
    disk: root: compress: extra:
    lib.listToAttrs (
      map (
        kind:
        lib.nameValuePair kind.name {
          mountpoint = "${root}/${kind.dir}";
          mountOptions = btrfs disk compress ++ hardened ++ extra;
        }
      ) (held disk)
    );
in
{
  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = config.monad.persistence.enable;
        message = "monad.disks empties / at every boot, so only monad.persistence keeps the state of the system: enable monad.persistence.";
      }
      {
        assertion = !hibernation || memoryBytes > 0;
        message = noMemory;
      }
    ];

    monad.disks.reservedSize = bootSize + (if hibernation then swapSize else 0);

    disko.devices = {
      disk = {
        main = {
          type = "disk";
          inherit (main) device;
          content = {
            type = "gpt";
            partitions = {
              ESP = {
                size = "${toString bootSize}M";
                type = "EF00";
                content = {
                  type = "filesystem";
                  format = "vfat";
                  extraArgs = [
                    "-F"
                    "32"
                  ];
                  mountpoint = "/boot";
                  mountOptions = [
                    "fmask=0177"
                    "dmask=0077"
                    "noexec"
                    "nosuid"
                    "nodev"
                    "nosymfollow"
                  ];
                };
              };
              system = {
                size = "100%";
                type = "8309";
                content = luks {
                  name = "system";
                  disk = main;
                  content = {
                    type = "btrfs";
                    extraArgs = [
                      "-f"
                      "--csum"
                      "xxhash"
                      "-L"
                      "monad"
                    ];
                    postCreateHook = properties main true;
                    subvolumes = {
                      "@root" = {
                        mountpoint = "/";
                        mountOptions = btrfs main true ++ hardened;
                      };
                      "@nix" = {
                        mountpoint = "/nix";
                        mountOptions = btrfs main true ++ hardened;
                      };
                      "@persist" = {
                        mountpoint = persist;
                        mountOptions = btrfs main true ++ hardened ++ [ "noexec" ];
                      };
                      "@home" = {
                        mountpoint = "${persist}/home";
                        mountOptions = btrfs main true ++ hardened;
                      };
                      "@monad" = {
                        mountpoint = repository;
                        mountOptions = btrfs main true ++ hardened;
                      };
                      "@cache" = {
                        mountpoint = "${persist}/cache";
                        mountOptions = btrfs main true;
                      };
                      "@snapshots" = {
                        mountpoint = "/.snapshots";
                        mountOptions = btrfs main true ++ hardened ++ [ "noexec" ];
                      };
                    }
                    // dataSubvolumes main persist true [ ]
                    // lib.optionalAttrs hibernation {
                      "@swap" = {
                        mountpoint = "/.swap";
                        mountOptions = btrfs main true ++ hardened ++ [ "noexec" ];
                        swap.swapfile.size = "${toString swapSize}M";
                      };
                    };
                  };
                };
              };
            };
          };
        };
      }
      // lib.optionalAttrs (bulk != null) {
        bulk = {
          type = "disk";
          inherit (bulk) device;
          content = {
            type = "gpt";
            partitions.bulk = {
              size = "100%";
              type = "8309";
              content =
                luks {
                  name = "bulk";
                  disk = bulk;
                  content = {
                    type = "btrfs";
                    extraArgs = [
                      "-f"
                      "--csum"
                      "xxhash"
                      "-L"
                      "bulk"
                    ];
                    postMountHook = ''
                      [ ! -e ${installKey} ] || install -D -m 0400 ${installKey} ${config.disko.rootMountPoint}${keys.bulk}
                    '';
                    postCreateHook = properties bulk bulkCompress;
                    subvolumes = dataSubvolumes bulk "${persist}/bulk" bulkCompress [ "nofail" ];
                  };
                }
                // {
                  initrdUnlock = false;
                  preCreateHook = ''
                    [ -e ${installKey} ] || (umask 077 && dd if=/dev/urandom of=${installKey} bs=64 count=1 status=none)
                  '';
                  additionalKeyFiles = [ installKey ];
                };
            };
          };
        };
      };
    };
  };
}
