# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  options,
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

  inherit (config.monad) users;

  inherit (import ./report.nix { inherit config lib; }) aes memoryBytes;

  noMemory = "The facter report lists no physical memory, so the swap file has no size.";

  mebibyte = 1024 * 1024;

  swapSize =
    assert lib.assertMsg (memoryBytes > 0) noMemory;
    2 * ((memoryBytes + mebibyte - 1) / mebibyte);

  keys = import ./keys.nix { inherit persist; };

  system = import ./system.nix { inherit persist repository; };

  installKey = "/tmp/bulk.key";

  sets =
    if options.monad.disks.server.isDefined then
      [ "fast" ]
      ++ lib.optional (lib.any (disk: disk.set == "large") cfg.server.disks) "large"
    else
      lib.optional options.monad.disks.virtual.isDefined "fast";

  inherit
    (import ./shared.nix {
      inherit lib aes;
      reader = config.monad.disks.readable;
    })
    bootSize
    esp
    hardened
    btrfs
    luks
    readable
    recovery
    root
    subvolumes
    ;

  typed = encrypted: luks encrypted // { passwordFile = recovery; };

  partition = disk: number: "${disk.device}-part${toString number}";

  readsEveryDisk = readable (
    toString ([ main.device ] ++ lib.optional (bulk != null) bulk.device)
  );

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

  owner = lib.optionals users.enable (
    let
      person = config.users.users.${users.name};
    in
    [
      "X-mount.owner=${toString person.uid}"
      "X-mount.group=${toString config.users.groups.${person.group}.gid}"
    ]
  );

  dataSubvolumes =
    disk: root: compress: extra:
    lib.listToAttrs (
      map (
        kind:
        lib.nameValuePair kind.name {
          mountpoint = "${root}/${kind.dir}";
          mountOptions = btrfs disk compress ++ hardened ++ owner ++ extra;
        }
      ) (held disk)
    );
in
{
  config = lib.mkIf cfg.enable (
    lib.mkMerge [
      {
        assertions = [
          {
            assertion = config.monad.persistence.enable;
            message = "monad.disks empties / at every boot, so only monad.persistence keeps the state of the system: enable monad.persistence.";
          }
        ];

        monad.disks = {
          data = lib.genAttrs sets (set: "${persist}/${set}");
          startPartitions =
            if options.monad.disks.server.isDefined then
              lib.imap0 (index: _: "/boot/esp-${toString index}") cfg.server.disks
            else
              [ "/boot" ];
        };
      }
      (lib.mkIf options.monad.disks.main.isDefined {
        assertions = [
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
              preCreateHook = readsEveryDisk;
              content = {
                type = "gpt";
                partitions = {
                  ESP = {
                    device = partition main 1;
                    size = "${toString bootSize}M";
                    type = "EF00";
                    content = esp (lib.head cfg.startPartitions) [ ];
                  };
                  system = {
                    device = partition main 2;
                    size = "100%";
                    type = "8309";
                    content = typed {
                      name = "system";
                      disk = main;
                      inherit battery;
                      content = root // {
                        postCreateHook = properties main true;
                        subvolumes =
                          subvolumes main system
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
              preCreateHook = readsEveryDisk;
              content = {
                type = "gpt";
                partitions.bulk = {
                  device = partition bulk 1;
                  size = "100%";
                  type = "8309";
                  content =
                    typed {
                      name = "bulk";
                      disk = bulk;
                      inherit battery;
                      prepare = ''
                        [ -e ${installKey} ] || (umask 077 && dd if=/dev/urandom of=${installKey} bs=64 count=1 status=none)
                      '';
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
                        subvolumes = dataSubvolumes bulk "${persist}/bulk" bulkCompress [
                          "nofail"
                          "x-systemd.after=systemd-cryptsetup@bulk.service"
                        ];
                      };
                    }
                    // {
                      initrdUnlock = false;
                      additionalKeyFiles = [ installKey ];
                    };
                };
              };
            };
          };
        };
      })
    ]
  );
}
