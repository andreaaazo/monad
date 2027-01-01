# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  alone,
  bulk,
  cloudHost,
  devices,
  disks,
  evaluate,
  lib,
  machine,
  mounts,
  onEachRole,
  partnered,
  server,
  serverWith,
  without,
  workstation,
  ...
}:
let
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

  bootPartitions =
    built:
    lib.mapAttrs (_: fileSystem: fileSystem.options) (
      lib.filterAttrs (
        _: fileSystem: fileSystem.fsType == "vfat"
      ) built.config.fileSystems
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

  testRefusesTheNumberOfTheMaker = {
    expr =
      map
        (
          name:
          (builtins.tryEval
            (devices { host = disks { main.device = "/dev/disk/by-id/${name}"; }; })
            .main.device
          ).success
        )
        [
          "nvme-eui.0025385b21404321"
          "nvme-uuid.0d5c1ef1-8f0f-4e2b-9d3c-5a3c0f4b2a11"
          "wwn-0x5000c500a1b2c3d4"
          "nvme-euidisk_S1"
          "ata-wwn-disk_S1"
          "scsi-35000c500a1b2c3d4"
        ];
    expected = [
      false
      false
      false
      true
      true
      true
    ];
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

  testEmptiesTheRootOfEachRoleAndKeepsTheOneBefore = {
    expr = onEachRole (
      config: config.boot.initrd.systemd.services.reset-root.script or null
    );
    expected = lib.genAttrs [ "cloud" "server" "workstation" ] (_: ''
      top=/run/reset-root
      root=$top/@root
      previous=$top/@previous

      mount --mkdir --options subvolid=5 -- /dev/mapper/system "$top"
      trap 'umount -- "$top" && rmdir -- "$top"' EXIT

      if [[ -e $previous ]]; then
        btrfs subvolume delete --recursive "$previous"
      fi

      btrfs subvolume create "$previous"
      mv --exchange --no-target-directory -- "$root" "$previous"
    '');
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

  testKeepsInMemoryNoFolderThatAProgramFills = {
    expr = onEachRole (
      { fileSystems, systemd, ... }:
      lib.attrNames (
        lib.filterAttrs (_: fileSystem: fileSystem.fsType == "tmpfs") fileSystems
      )
      ++ map (mount: mount.where) (
        lib.filter (mount: mount.type == "tmpfs") systemd.mounts
      )
    );
    expected = lib.genAttrs [ "cloud" "server" "workstation" ] (_: [
      "/run/initramfs"
      "/run/wrappers"
    ]);
  };

  testMountsTheSubvolumesOfTheSystemWithTheirOptions = {
    expr =
      let
        ofItsSystem =
          host:
          lib.mapAttrs (
            _:
            lib.subtractLists [
              "ssd"
              "x-systemd.growfs"
            ]
          ) (removeAttrs (mounts host) [ "/persist/fast" ]);
      in
      {
        cloud = ofItsSystem (cloudHost { });
        hibernating = mounts (workstation {
          hibernation = true;
        });
        server = ofItsSystem (serverWith { });
        workstation = mounts (workstation {
          hibernation = false;
        });
      };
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
      {
        cloud = subvolumes;
        hibernating = subvolumes // {
          "/.swap" = [
            "noatime"
            "compress=zstd:1"
            "nosuid"
            "nodev"
            "noexec"
            "subvol=@swap"
          ];
        };
        server = subvolumes;
        workstation = subvolumes;
      };
  };

  testLetsRootAloneReadEveryBootPartition = {
    expr = {
      workstation = bootPartitions (machine { });
      server = bootPartitions (server { });
    };
    expected =
      let
        options = [
          "fmask=0177"
          "dmask=0077"
          "noexec"
          "nosuid"
          "nodev"
          "nosymfollow"
        ];
      in
      {
        workstation."/boot" = options;
        server = {
          "/boot/esp-0" = options ++ [ "nofail" ];
          "/boot/esp-1" = options ++ [ "nofail" ];
        };
      };
  };

  testEncryptsWithAdiantumOnlyWithoutAes = {
    expr =
      map
        (
          machine:
          lib.elem "xchacha12,aes-adiantum-plain64" (system machine).extraFormatArgs
        )
        [
          { cpus = [ { features = [ "aes" ]; } ]; }
          { cpus = [ { features = [ ]; } ]; }
          {
            cpus = [ { features = [ ]; } ];
            host = cloudHost { };
          }
        ];
    expected = [
      false
      true
      true
    ];
  };

  testLoadsAdiantumInTheInitrdOfEveryProcessor = {
    expr =
      lib.mapAttrs
        (
          _: built:
          lib.filter (lib.hasPrefix "crypto-") built.config.boot.initrd.availableKernelModules
        )
        {
          withAes = machine { cpus = [ { features = [ "aes" ]; } ]; };
          withoutAes = machine { cpus = [ { features = [ ]; } ]; };
          server = server { };
          cloud = machine { host = cloudHost { }; };
        };
    expected = {
      cloud = [
        "crypto-adiantum"
        "crypto-nhpoly1305"
        "crypto-xchacha12"
      ];
      withAes = [
        "crypto-adiantum"
        "crypto-nhpoly1305"
        "crypto-xchacha12"
      ];
      withoutAes = [
        "crypto-adiantum"
        "crypto-nhpoly1305"
        "crypto-xchacha12"
      ];
      server = [
        "crypto-adiantum"
        "crypto-nhpoly1305"
        "crypto-xchacha12"
      ];
    };
  };

  testFormatsEachVolumeWithNoArgumentForItsKey = {
    expr =
      lib.mapAttrs
        (
          _: built:
          let
            inherit (built.config.disko) devices;
          in
          map (luks: toString luks.extraFormatArgs) (
            lib.filter (content: content.type or null == "luks") (
              lib.mapAttrsToList (_: array: array.content) devices.mdadm
              ++ lib.concatMap (
                disk: lib.mapAttrsToList (_: held: held.content) disk.content.partitions
              ) (lib.attrValues devices.disk)
            )
          )
        )
        {
          workstation = machine { host = disks { inherit bulk; }; };
          withoutAes = machine { cpus = [ { features = [ ]; } ]; };
          server = server { };
          inherit alone partnered;
        };
    expected =
      lib.mapAttrs
        (
          _: volumes: lib.replicate volumes "--sector-size 4096 --luks2-metadata-size 64k"
        )
        {
          workstation = 2;
          server = 3;
          alone = 2;
          partnered = 4;
        }
      // {
        withoutAes = [
          "--cipher xchacha12,aes-adiantum-plain64 --sector-size 4096 --luks2-metadata-size 64k"
        ];
      };
  };

  testOpensEachDiskByThePassphraseOfTheInstallerAndByAKeyOfItsOwn = {
    expr =
      let
        drives = devices { host = disks { inherit bulk; }; };
      in
      lib.genAttrs [ "bulk" "main" ] (
        drive:
        lib.concatMap (
          part:
          lib.optional (part.content.type == "luks") {
            inherit (part.content)
              additionalKeyFiles
              askPassword
              enrollFido2
              enrollRecovery
              keyFile
              passwordFile
              ;
            settings = part.content.settings ? keyFile;
          }
        ) (lib.attrValues drives.${drive}.content.partitions)
      );
    expected =
      let
        opened = additionalKeyFiles: [
          {
            inherit additionalKeyFiles;
            askPassword = false;
            enrollFido2 = false;
            enrollRecovery = true;
            keyFile = null;
            passwordFile = "/tmp/recovery";
            settings = false;
          }
        ];
      in
      {
        bulk = opened [ "/tmp/bulk.key" ];
        main = opened [ ];
      };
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
            disks.main = {
              device = "/dev/disk/by-id/${type}-example";
              inherit type;
            };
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
            device = "/dev/disk/by-id/${type}-example";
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

  testLetsTheKernelHibernate = {
    expr =
      lib.elem "nohibernate"
        (machine { host = workstation { hibernation = true; }; })
        .config.boot.kernelParams;
    expected = false;
  };

  testChecksTheStartPartitionOfEachRole = {
    expr = onEachRole (
      config:
      lib.any (package: lib.getName package == "dosfstools") config.system.fsPackages
    );
    expected = {
      cloud = true;
      server = true;
      workstation = true;
    };
  };

  testRefusesHibernationWithoutMemory = {
    expr = evaluate {
      memoryBytes = 0;
      host = workstation { hibernation = true; };
    };
    expectedError.msg = "The facter report lists no physical memory";
  };

  testNamesTheDataOfEachRole = {
    expr = onEachRole (config: config.monad.disks.data);
    expected = {
      cloud.fast = "/persist/fast";
      server.fast = "/persist/fast";
      workstation = { };
    };
  };
}
