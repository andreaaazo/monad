# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  example,
  lib,
  machine,
  workstation,
  ...
}:
let
  bulk = {
    device = "/dev/disk/by-id/ata-example";
    holds = [ "data" ];
    type = "hdd";
  };

  disks = changes: workstation { disks = changes; };

  without =
    path: setting:
    lib.updateManyAttrsByPath [
      {
        path = [
          "role"
          "workstation"
          "disks"
        ]
        ++ path;
        update = settings: removeAttrs settings [ setting ];
      }
    ] example;

  devices = changes: (machine changes).config.disko.devices.disk;

  system = changes: (devices changes).main.content.partitions.system.content;

  hook =
    main: (system { host = disks { inherit main; }; }).content.postCreateHook;

  swap =
    memoryBytes:
    (system {
      inherit memoryBytes;
      host = workstation { hibernation = true; };
    }).content.subvolumes."@swap".swap.swapfile.size;

  reserved =
    hibernation:
    (machine {
      memoryBytes = 1024 * 1024 + 1;
      host = workstation { inherit hibernation; };
    }).config.monad.disks.reservedSize;

  mounts =
    host:
    lib.mapAttrs (_: fileSystem: lib.remove "x-initrd.mount" fileSystem.options) (
      lib.filterAttrs (_: fileSystem: fileSystem.fsType == "btrfs")
        (machine { inherit host; }).config.fileSystems
    );

  inherit ((machine { }).config.boot.initrd.systemd.services) reset-root;
in
{
  testRefusesAPartition = {
    expr = devices {
      host = disks { main.device = "/dev/disk/by-id/nvme-example-part1"; };
    };
    expectedError.msg = "main.device' is not of type `path of a whole disk";
  };

  testRefusesANameThatCanChange = {
    expr = evaluate { host = disks { main.device = "/dev/nvme0n1"; }; };
    expectedError.msg = "main.device' is not of type `path of a whole disk";
  };

  testRefusesOneDiskForBoth = {
    expr = devices {
      host = disks {
        bulk = bulk // {
          inherit (example.role.workstation.disks.main) device;
        };
      };
    };
    expectedError.msg = "is the same disk as monad.disks.main.device";
  };

  testRefusesAKindTwice = {
    expr = evaluate {
      host = disks {
        main.holds = [
          "ai"
          "ai"
        ];
      };
    };
    expectedError.msg = "main.holds' is not of type .*each at most once";
  };

  testRefusesABulkDiskThatHoldsNothing = {
    expr = evaluate {
      host = disks {
        bulk = bulk // {
          holds = [ ];
        };
      };
    };
    expectedError.msg = "bulk.holds' is not of type `non-empty";
  };

  testNamesAMissingBulkDisk = {
    expr = evaluate { host = without [ ] "bulk"; };
    expectedError.msg = "disks.bulk' was accessed but has no value defined";
  };

  testNamesAMissingList = {
    expr = evaluate { host = without [ "main" ] "holds"; };
    expectedError.msg = "main.holds' was accessed but has no value defined";
  };

  testNeedsPersistence = {
    expr = evaluate {
      settings.monad = {
        persistence.enable = lib.mkForce false;
        users.enable = lib.mkForce false;
      };
    };
    expectedError.msg = "monad.disks empties / at every boot";
  };

  testEmptiesTheRootAfterAResumeAndBeforeTheMount = {
    expr = {
      resume = lib.elem "local-fs-pre.target" reset-root.after;
      mount = lib.elem "sysroot.mount" reset-root.before;
    };
    expected = {
      resume = true;
      mount = true;
    };
  };

  testEmptiesTheRootSubvolume = {
    expr = lib.hasInfix "root=$top/@root\n" reset-root.script;
    expected = true;
  };

  testMountsTheHomeInTheInitrd = {
    expr = (machine { }).config.fileSystems."/persist/home".neededForBoot;
    expected = true;
  };

  testEmptiesTheRootOncePerBoot = {
    expr = reset-root.serviceConfig.RemainAfterExit;
    expected = true;
  };

  testStartsWithTheOldRootWhenItCannotBeEmptied = {
    expr = { inherit (reset-root) wantedBy requiredBy; };
    expected = {
      wantedBy = [ "initrd.target" ];
      requiredBy = [ ];
    };
  };

  testKeepsNothingInMemory = {
    expr =
      lib.filterAttrs (_: fileSystem: fileSystem.fsType == "tmpfs")
        (machine { }).config.fileSystems;
    expected = { };
  };

  testMountsTheSubvolumesOfTheSystemWithTheirOptions = {
    expr =
      map
        (
          hibernation:
          mounts (workstation {
            inherit hibernation;
          })
        )
        [
          false
          true
        ];
    expected =
      let
        subvolumes = {
          "/" = [
            "noatime"
            "compress=zstd:1"
            "nosuid"
            "nodev"
            "subvol=@root"
          ];
          "/nix" = [
            "noatime"
            "compress=zstd:1"
            "nosuid"
            "nodev"
            "subvol=@nix"
          ];
          "/persist" = [
            "noatime"
            "compress=zstd:1"
            "nosuid"
            "nodev"
            "noexec"
            "subvol=@persist"
          ];
          "/persist/home" = [
            "noatime"
            "compress=zstd:1"
            "nosuid"
            "nodev"
            "subvol=@home"
          ];
          "/persist/monad" = [
            "noatime"
            "compress=zstd:1"
            "nosuid"
            "nodev"
            "subvol=@monad"
          ];
          "/persist/cache" = [
            "noatime"
            "compress=zstd:1"
            "subvol=@cache"
          ];
          "/.snapshots" = [
            "noatime"
            "compress=zstd:1"
            "nosuid"
            "nodev"
            "noexec"
            "subvol=@snapshots"
          ];
        };
      in
      [
        subvolumes
        (
          subvolumes
          // {
            "/.swap" = [
              "noatime"
              "compress=zstd:1"
              "nosuid"
              "nodev"
              "noexec"
              "subvol=@swap"
            ];
          }
        )
      ];
  };

  testMountsTheDataSubvolumesWithTheirOptions = {
    expr = lib.getAttrs [ "/persist/models" "/persist/vms" "/persist/bulk/data" ] (
      mounts (disks {
        main.holds = [
          "ai"
          "vms"
        ];
        inherit bulk;
      })
    );
    expected = {
      "/persist/models" = [
        "noatime"
        "compress=zstd:1"
        "nosuid"
        "nodev"
        "subvol=@models"
      ];
      "/persist/vms" = [
        "noatime"
        "compress=zstd:1"
        "nosuid"
        "nodev"
        "subvol=@vms"
      ];
      "/persist/bulk/data" = [
        "noatime"
        "autodefrag"
        "nosuid"
        "nodev"
        "nofail"
        "subvol=@data"
      ];
    };
  };

  testLetsTheScriptsOfTheRepositoryRun = {
    expr =
      lib.elem "noexec"
        (machine { }).config.fileSystems."/persist/monad".options;
    expected = false;
  };

  testEncryptsWithAdiantumOnlyWithoutAes = {
    expr =
      map
        (
          features:
          lib.elem "xchacha12,aes-adiantum-plain64"
            (system { cpus = [ { inherit features; } ]; }).extraFormatArgs
        )
        [
          [ "aes" ]
          [ ]
        ];
    expected = [
      false
      true
    ];
  };

  testRefusesAReportWithoutACpu = {
    expr = (system { cpus = [ ]; }).extraFormatArgs;
    expectedError.msg = "The facter report lists no CPU";
  };

  testSetsTrimAndQueuesByKindOfDisk = {
    expr = lib.genAttrs [ "hdd" "nvme" "ssd" ] (
      type:
      let
        luks = system {
          host = workstation {
            battery = true;
            disks.main = { inherit type; };
          };
        };
      in
      {
        trim = luks.settings.allowDiscards or false;
        both = luks.settings.bypassWorkqueues or false;
        write = lib.elem "--perf-no_write_workqueue" luks.extraOpenArgs;
      }
    );
    expected = {
      hdd = {
        trim = false;
        both = false;
        write = false;
      };
      nvme = {
        trim = true;
        both = false;
        write = true;
      };
      ssd = {
        trim = true;
        both = true;
        write = false;
      };
    };
  };

  testCompressesModelsOnlyOnAnSsd = {
    expr =
      map
        (
          type:
          lib.hasInfix "/@models\" compression none" (hook {
            inherit type;
            holds = [ "ai" ];
          })
        )
        [
          "nvme"
          "ssd"
        ];
    expected = [
      true
      false
    ];
  };

  testKeepsVmsWithoutCopyOnWrite = {
    expr = lib.hasInfix "chattr +C \"$MNTPOINT/@vms\"" (hook {
      holds = [ "vms" ];
    });
    expected = true;
  };

  testMakesTheSwapTwiceTheRam = {
    expr = swap (1024 * 1024 + 1);
    expected = "4M";
  };

  testReservesTheRoomOfTheSwap = {
    expr = map reserved [
      false
      true
    ];
    expected = [
      4096
      4100
    ];
  };

  testRefusesASwapWithoutMemory = {
    expr = swap 0;
    expectedError.msg = "The facter report lists no physical memory";
  };

  testRefusesHibernationWithoutMemory = {
    expr = evaluate {
      memoryBytes = 0;
      host = workstation { hibernation = true; };
    };
    expectedError.msg = "The facter report lists no physical memory";
  };

  testNeverWaitsForTheBulkDisk = {
    expr =
      let
        inherit (machine { host = disks { inherit bulk; }; }) config;
      in
      {
        initrd = lib.attrNames config.boot.initrd.luks.devices;
        nofail = lib.hasSuffix " nofail\n" config.environment.etc.crypttab.text;
        mount = lib.elem "nofail" config.fileSystems."/persist/bulk/data".options;
      };
    expected = {
      initrd = [ "system" ];
      nofail = true;
      mount = true;
    };
  };
}
