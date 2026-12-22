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

  stick = "5d4b1808-be76-774d-88af-03c4c3a41761";

  nvme = serial: {
    device = "/dev/disk/by-id/nvme-${serial}";
    type = "nvme";
  };

  serverSettings = changes: {
    monad = {
      disks = {
        enable = true;
        server = {
          disks = [
            (nvme "a")
            (nvme "b")
          ];
          systemSize = 1536;
          fastStack = "btrfs";
          alone = false;
          inherit stick;
        }
        // changes;
      };
      persistence.enable = true;
    };
  };

  server =
    changes:
    machine {
      host = example // {
        role.server = { };
      };
      settings = serverSettings changes;
    };

  alone = server {
    disks = [ (nvme "a") ];
    fastStack = "md";
    alone = true;
  };

  script =
    text:
    lib.filter (line: line != "") (
      map lib.trim (
        lib.splitString "\n" (
          lib.concatStrings (
            lib.filter lib.isString (
              builtins.split "/nix/store/[^/ ]+/(bin|lib/systemd)/" text
            )
          )
        )
      )
    );

  firstColumn =
    text:
    map (line: lib.head (lib.splitString " " line)) (
      lib.splitString "\n" (lib.removeSuffix "\n" text)
    );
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

  testRefusesBothLayouts = {
    expr = evaluate { settings = serverSettings { }; };
    expectedError.msg = "monad.disks.server and monad.disks.main are two layouts";
  };

  testKeepsAloneForOneDisk = {
    expr = (server { alone = true; }).config.disko.devices;
    expectedError.msg = "monad.disks.server.alone is true for one disk, and the server lists 2";
  };

  testStatesThatOneDiskIsAlone = {
    expr = (server { disks = [ (nvme "a") ]; }).config.disko.devices;
    expectedError.msg = "monad.disks.server lists one disk: set alone to true";
  };

  testKeepsTheDataOfAServerAloneOnMd = {
    expr =
      (server {
        disks = [ (nvme "a") ];
        alone = true;
      }).config.disko.devices;
    expectedError.msg = "monad.disks.server.fastStack is md on a server alone";
  };

  testRefusesADiskTwiceOnAServer = {
    expr =
      (server {
        disks = [
          (nvme "a")
          (nvme "a")
        ];
      }).config.disko.devices;
    expectedError.msg = "monad.disks.server lists a disk twice";
  };

  testRefusesKindsMixedOnAServer = {
    expr =
      (server {
        disks = [
          (nvme "a")
          {
            device = "/dev/disk/by-id/ata-b";
            type = "hdd";
          }
        ];
      }).config.disko.devices;
    expectedError.msg = "monad.disks.server mixes kinds of disk \\(nvme, hdd\\)";
  };

  testNamesTheLayoutOfAServer = {
    expr =
      map
        (
          serverMachine:
          let
            inherit (serverMachine) config;
            devices = config.disko.devices;
          in
          {
            partitions = lib.mapAttrs (
              _: disk: lib.mapAttrs (_: partition: partition.label) disk.content.partitions
            ) devices.disk;
            arrays = lib.attrNames devices.mdadm;
            integrity =
              firstColumn
                config.boot.initrd.systemd.contents."/etc/integritytab".text;
            luks = lib.attrNames config.boot.initrd.luks.devices;
            unlocks =
              lib.filter (lib.hasPrefix "unlock-") (lib.attrNames config.systemd.services)
              ++ lib.optionals (config.environment.etc ? crypttab) (
                firstColumn config.environment.etc.crypttab.text
              );
            subvolumes = lib.attrNames devices.mdadm.system.content.content.subvolumes;
            inherit (config.monad.disks) data;
          }
        )
        [
          (server { })
          alone
        ];
    expected =
      let
        system = [
          "@cache"
          "@home"
          "@monad"
          "@nix"
          "@persist"
          "@root"
          "@snapshots"
        ];
        partitions = n: {
          esp = "esp-${n}";
          system = "system-${n}";
          data = "data-${n}";
        };
      in
      [
        {
          partitions = {
            disk-0 = partitions "0";
            disk-1 = partitions "1";
          };
          arrays = [ "system" ];
          integrity = [
            "integrity-system-0"
            "integrity-system-1"
          ];
          luks = [ "system" ];
          unlocks = [
            "unlock-fast-0"
            "unlock-fast-1"
          ];
          subvolumes = system;
          data.fast = "/persist/fast";
        }
        {
          partitions.disk-0 = partitions "0";
          arrays = [
            "fast"
            "system"
          ];
          integrity = [
            "integrity-system-0"
            "integrity-fast-0"
          ];
          luks = [ "system" ];
          unlocks = [ "fast" ];
          subvolumes = system;
          data.fast = "/persist/fast";
        }
      ];
  };

  testNamesTheArraysAndRunsLoggerOnTheirEvents = {
    expr = map (
      line:
      builtins.match "(CREATE names=yes|PROGRAM /nix/store/[^/ ]+/bin/logger|)" line
      != null
    ) (lib.splitString "\n" (server { }).config.boot.swraid.mdadmConf);
    expected = [
      true
      true
      true
    ];
  };

  testStartsOnlyTheSystemWithADiskMissing = {
    expr =
      map
        (
          serverMachine:
          let
            inherit (serverMachine) config;
            masked =
              units:
              lib.attrNames (
                lib.filterAttrs (
                  name: unit: lib.hasPrefix "mdadm-last-resort@" name && !unit.enable
                ) units
              );
          in
          {
            initrd = masked config.boot.initrd.systemd.units;
            system = masked config.systemd.units;
          }
        )
        [
          (server { })
          alone
        ];
    expected = [
      {
        initrd = [ ];
        system = [ ];
      }
      {
        initrd = [ "mdadm-last-resort@md_fast.timer" ];
        system = [ "mdadm-last-resort@md_fast.timer" ];
      }
    ];
  };

  testOpensEveryIntegrityInTheInitrd = {
    expr =
      let
        initrd =
          disk:
          (server {
            disks = map (serial: disk // { device = "${disk.device}${serial}"; }) [
              "a"
              "b"
            ];
          }).config.boot.initrd;
        withDiscards = initrd (nvme "");
      in
      {
        nvme = withDiscards.systemd.contents."/etc/integritytab".text;
        ssd =
          (initrd {
            device = "/dev/disk/by-id/ata-";
            type = "ssd";
          }).systemd.contents."/etc/integritytab".text;
        hdd =
          (initrd {
            device = "/dev/disk/by-id/ata-";
            type = "hdd";
          }).systemd.contents."/etc/integritytab".text;
        md = alone.config.boot.initrd.systemd.contents."/etc/integritytab".text;
        module = lib.elem "dm_integrity" withDiscards.availableKernelModules;
        units = map (path: baseNameOf path.source) (
          lib.filter (
            path: lib.hasInfix "integritysetup" (toString path.source)
          ) withDiscards.systemd.storePaths
        );
      };
    expected = {
      nvme = ''
        integrity-system-0 /dev/disk/by-id/nvme-a-part2 - nofail,allow-discards
        integrity-system-1 /dev/disk/by-id/nvme-b-part2 - nofail,allow-discards
      '';
      ssd = ''
        integrity-system-0 /dev/disk/by-id/ata-a-part2 - nofail,allow-discards
        integrity-system-1 /dev/disk/by-id/ata-b-part2 - nofail,allow-discards
      '';
      hdd = ''
        integrity-system-0 /dev/disk/by-id/ata-a-part2 - nofail
        integrity-system-1 /dev/disk/by-id/ata-b-part2 - nofail
      '';
      md = ''
        integrity-system-0 /dev/disk/by-id/nvme-a-part2 - nofail,allow-discards
        integrity-fast-0 /dev/disk/by-id/nvme-a-part3 - nofail,allow-discards
      '';
      module = true;
      units = [
        "systemd-integritysetup"
        "systemd-integritysetup-generator"
      ];
    };
  };

  testUnlocksTheSystemWithTheStick = {
    expr = {
      inherit ((server { }).config.boot.initrd.luks.devices.system)
        device
        keyFile
        keyFileSize
        keyFileTimeout
        ;
    };
    expected = {
      device = "/dev/md/system";
      keyFile = "/dev/disk/by-partuuid/${stick}";
      keyFileSize = 4096;
      keyFileTimeout = 10;
    };
  };

  testMountsTheDataOfAServerWithoutWaiting = {
    expr =
      map
        (
          serverMachine:
          let
            inherit (serverMachine) config;
          in
          {
            mounts = lib.mapAttrs (_: fileSystem: lib.elem "nofail" fileSystem.options) (
              lib.filterAttrs (
                mountPoint: _:
                lib.hasPrefix "/boot/" mountPoint || mountPoint == "/persist/fast"
              ) config.fileSystems
            );
            crypttab = config.environment.etc.crypttab.text or null;
          }
        )
        [
          (server { })
          alone
        ];
    expected = [
      {
        mounts = {
          "/boot/esp-0" = true;
          "/boot/esp-1" = true;
          "/persist/fast" = true;
        };
        crypttab = null;
      }
      {
        mounts = {
          "/boot/esp-0" = true;
          "/persist/fast" = true;
        };
        crypttab = ''
          fast /dev/md/fast /persist/keys/fast.key nofail,password-cache=yes
        '';
      }
    ];
  };

  testKeepsTheDataMountedWhenADiskDies = {
    expr = lib.filter (line: !lib.hasPrefix "Environment=" line) (
      script (server { }).config.systemd.units."unlock-fast-1.service".text
    );
    expected = script ''
      [Unit]
      After=dev-disk-by\x2did-nvme\x2db\x2dpart3.device cryptsetup-pre.target systemd-udevd-kernel.socket systemd-udevd.service
      Before=blockdev@dev-mapper-fast\x2d1.target umount.target
      Conflicts=umount.target
      DefaultDependencies=false
      Description=Unlock fast-1, and keep it when its disk dies
      IgnoreOnIsolate=true
      Requires=dev-disk-by\x2did-nvme\x2db\x2dpart3.device
      RequiresMountsFor=/persist/keys/fast.key
      Wants=blockdev@dev-mapper-fast\x2d1.target
      [Service]
      X-RestartIfChanged=false
      ExecStart=systemd-cryptsetup attach fast-1 /dev/disk/by-id/nvme-b-part3 /persist/keys/fast.key luks,password-cache=yes
      ExecStop=systemd-cryptsetup detach fast-1
      KeyringMode=shared
      OOMScoreAdjust=500
      RemainAfterExit=true
      TimeoutSec=infinity
      Type=oneshot
      [Install]
      WantedBy=cryptsetup.target dev-mapper-fast\x2d1.device
    '';
  };

  testFormatsNothingTwiceOnAServer = {
    expr =
      let
        inherit ((server { }).config.disko) devices;
        inherit (devices.disk.disk-1.content.partitions) system data;
      in
      lib.mapAttrs (_: script) {
        member = system.content.preCreateHook;
        array = devices.mdadm.system.preCreateHook;
        remount = devices.mdadm.system.preMountHook;
        recovery = devices.mdadm.system.content.preCreateHook;
        shown = devices.mdadm.system.content.postCreateHook;
        data = data.content.preCreateHook;
        installed = data.content.content.postMountHook;
      };
    expected =
      let
        recovery = ''
          [ -e /tmp/recovery ] || (set +x && umask 077 && head -c 4096 /dev/urandom | tr -dc cbdefghijklnrtuv | head -c 64 | fold -w 8 | paste -s -d - | tr -d '\n' > /tmp/recovery.new && mv /tmp/recovery.new /tmp/recovery)
          grep -Eqx '([cbdefghijklnrtuv]{8}-){7}[cbdefghijklnrtuv]{8}' /tmp/recovery
        '';
      in
      lib.mapAttrs (_: script) {
        member = ''
          signature=$(head -c 7 /dev/disk/by-id/nvme-b-part2)
          if [ "$signature" = integrt ]; then
            [ -e /dev/mapper/integrity-system-1 ] || integritysetup open --allow-discards /dev/disk/by-id/nvme-b-part2 integrity-system-1
            mdadm --examine /dev/mapper/integrity-system-1 > /dev/null || {
              echo "/dev/disk/by-id/nvme-b-part2: a format cut halfway, or a block that does not read. Destroy the layout to format it again." >&2
              exit 1
            }
          else
            integritysetup format --batch-mode --sector-size 4096 /dev/disk/by-id/nvme-b-part2
            integritysetup open --allow-discards /dev/disk/by-id/nvme-b-part2 integrity-system-1
          fi
        '';
        array = ''
          if [ ! -e /dev/md/system ] && { mdadm --examine /dev/mapper/integrity-system-0 || mdadm --examine /dev/mapper/integrity-system-1; } > /dev/null 2>&1; then
            mdadm --assemble /dev/md/system /dev/mapper/integrity-system-0 /dev/mapper/integrity-system-1
          fi
        '';
        remount = ''
          [ -e /dev/mapper/integrity-system-0 ] || integritysetup open --allow-discards /dev/disk/by-id/nvme-a-part2 integrity-system-0
          [ -e /dev/mapper/integrity-system-1 ] || integritysetup open --allow-discards /dev/disk/by-id/nvme-b-part2 integrity-system-1
        '';
        inherit recovery;
        shown = ''
          (set +x && echo "Recovery passphrase of every disk of this server, kept apart from the stick: $(cat /tmp/recovery)")
          [ -n "''${IN_DISKO_TEST+x}" ] || read -r -p "Press Enter once the recovery passphrase is kept safe."
        '';
        data = ''
          [ -e /tmp/fast.key ] || (umask 077 && dd if=/dev/urandom of=/tmp/fast.key bs=64 count=1 status=none)
          ${recovery}
        '';
        installed = ''
          [ ! -e /tmp/fast.key ] || install -D -m 0400 /tmp/fast.key /mnt/persist/keys/fast.key
        '';
      };
  };

  testKeepsCopyOnWriteOnAServer = {
    expr =
      let
        inherit ((server { }).config) fileSystems disko;
      in
      {
        options = lib.any (
          fileSystem:
          lib.elem "nodatacow" fileSystem.options
          || lib.elem "nodatasum" fileSystem.options
        ) (lib.attrValues fileSystems);
        chattr = lib.any (disk: lib.hasInfix "chattr" disk._create) (
          lib.attrValues disko.devices.disk
        );
      };
    expected = {
      options = false;
      chattr = false;
    };
  };

  testWritesTheLayoutForItsProgram = {
    expr =
      builtins.fromJSON
        alone.config.environment.etc."monad-disks/layout.json".text;
    expected = {
      disks = [
        {
          device = "/dev/disk/by-id/nvme-a";
          type = "nvme";
          partitions = {
            esp = "/dev/disk/by-id/nvme-a-part1";
            system = "/dev/disk/by-id/nvme-a-part2";
            data = "/dev/disk/by-id/nvme-a-part3";
          };
        }
      ];
      fastStack = "md";
      mounts.fast = "/persist/fast";
      sets = {
        fast = {
          array = "md_fast";
          members = [ "integrity-fast-0" ];
        };
        system = {
          array = "md_system";
          members = [ "integrity-system-0" ];
        };
      };
      inherit stick;
      systemSize = 1536;
    };
  };

  testFormatsWhatAServerNeeds = {
    expr =
      let
        inherit ((server { }).config) disko fileSystems;
        inherit (disko) devices;
        aloneDevices = alone.config.disko.devices;
        arrays = lib.attrValues devices.mdadm ++ lib.attrValues aloneDevices.mdadm;
        data = name: devices.disk.${name}.content.partitions.data.content;
      in
      {
        levels = map (array: array.level) arrays;
        flags = lib.unique (map (array: array.extraArgs) arrays);
        members = map (member: { inherit (member) name device; }) [
          devices.disk.disk-1.content.partitions.system.content
          aloneDevices.disk.disk-0.content.partitions.system.content
          aloneDevices.disk.disk-0.content.partitions.data.content
        ];
        partitions = lib.mapAttrs (_: partition: {
          number = partition._index;
          inherit (partition) device;
        }) devices.disk.disk-1.content.partitions;
        formatted = (data "disk-1").device;
        esp = fileSystems."/boot/esp-1".device;
        carrier = lib.mapAttrs (
          name: _:
          let
            inherit (data name) content;
          in
          if content == null then null else content.extraArgs
        ) devices.disk;
        keys =
          map (luks: { inherit (luks) enrollRecovery additionalKeyFiles settings; })
            [
              devices.mdadm.system.content
              (data "disk-0")
              (data "disk-1")
              aloneDevices.mdadm.fast.content
            ];
        fast = fileSystems."/persist/fast".options;
        modules = lib.subtractLists alone.config.boot.initrd.availableKernelModules [
          "dm_integrity"
          "usb_storage"
          "uas"
        ];
      };
    expected =
      let
        opened = settings: {
          enrollRecovery = false;
          additionalKeyFiles = [ "/tmp/recovery" ];
          settings = {
            allowDiscards = true;
            bypassWorkqueues = false;
          }
          // settings;
        };
      in
      {
        levels = [
          1
          1
          1
        ];
        flags = [
          [
            "--assume-clean"
            "--bitmap=internal"
          ]
        ];
        members = [
          {
            name = "system";
            device = "/dev/mapper/integrity-system-1";
          }
          {
            name = "system";
            device = "/dev/mapper/integrity-system-0";
          }
          {
            name = "fast";
            device = "/dev/mapper/integrity-fast-0";
          }
        ];
        partitions = {
          esp = {
            number = 1;
            device = "/dev/disk/by-id/nvme-b-part1";
          };
          system = {
            number = 2;
            device = "/dev/disk/by-id/nvme-b-part2";
          };
          data = {
            number = 3;
            device = "/dev/disk/by-id/nvme-b-part3";
          };
        };
        formatted = "/dev/disk/by-id/nvme-b-part3";
        esp = "/dev/disk/by-id/nvme-b-part1";
        carrier = {
          disk-0 = null;
          disk-1 = [
            "-f"
            "--csum"
            "xxhash"
            "-L"
            "fast"
            "-d"
            "raid1"
            "-m"
            "raid1"
            "/dev/mapper/fast-0"
          ];
        };
        keys = map opened [
          {
            keyFile = "/dev/disk/by-partuuid/${stick}";
            keyFileSize = 4096;
            keyFileTimeout = 10;
          }
          { keyFile = "/tmp/fast.key"; }
          { keyFile = "/tmp/fast.key"; }
          { keyFile = "/tmp/fast.key"; }
        ];
        fast = [
          "noatime"
          "nosuid"
          "nodev"
          "nofail"
          "subvol=@fast"
        ];
        modules = [ ];
      };
  };
}
