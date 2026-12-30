# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  cloudHost,
  evaluate,
  example,
  keyed,
  lib,
  machine,
  onEachRole,
  serverHost,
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

  withBulk =
    (machine {
      host = disks {
        bulk = bulk // {
          holds = [
            "data"
            "vms"
          ];
        };
      };
    }).config;

  dataMounts = [
    "persist-bulk-data.mount"
    "persist-bulk-vms.mount"
  ];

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

  bootPartitions =
    built:
    lib.mapAttrs (_: fileSystem: fileSystem.options) (
      lib.filterAttrs (
        _: fileSystem: fileSystem.fsType == "vfat"
      ) built.config.fileSystems
    );

  inherit ((machine { }).config.boot.initrd.systemd.services) reset-root;

  stick = "5d4b1808-be76-774d-88af-03c4c3a41761";

  nvme = serial: {
    device = "/dev/disk/by-id/nvme-${serial}";
    type = "nvme";
    set = "fast";
  };

  hdd = set: serial: {
    device = "/dev/disk/by-id/ata-${serial}";
    type = "hdd";
    inherit set;
  };

  serverDisks = changes: (serverHost { }).role.server.disks // changes;

  serverWith = changes: serverHost { disks = serverDisks changes; };

  server = changes: machine { host = serverWith changes; };

  alone = server {
    disks = [ (nvme "a") ];
    fastStack = "md";
    alone = true;
  };

  layoutOf =
    built:
    builtins.fromJSON built.config.environment.etc."monad-disks/layout.json".text;

  namesOf = lib.mapAttrsRecursive (
    _: held: if lib.isList held then map (one: one.name) held else held
  );

  partnered = server {
    disks = [
      (nvme "a")
      (hdd "large" "b")
      (hdd "large" "c")
      (hdd "none" "d")
    ];
    partner = "/dev/disk/by-id/ata-b";
    partnerSize = 2600;
    fastStack = "md";
  };

  tiered = server {
    disks = [
      (nvme "a")
      (nvme "b")
      (hdd "large" "c")
      (hdd "large" "d")
      (hdd "large" "e")
    ];
  };

  refused = changes: (server changes).config.disko.devices;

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

  testRefusesTheNumberOfTheMakerOnAServer = {
    expr = refused {
      disks = [
        (nvme "eui.a")
        (nvme "b")
      ];
    };
    expectedError.msg = "device' is not of type `path of a whole disk";
  };

  testOpensOnlyTheDisksItDeclares = {
    expr = {
      boot = withBulk.fileSystems."/boot".device;
      bulk = withBulk.environment.etc.crypttab.text;
      numbers = lib.mapAttrs (
        _: partition: partition._index
      ) withBulk.disko.devices.disk.main.content.partitions;
      system = withBulk.boot.initrd.luks.devices.system.device;
    };
    expected = {
      boot = "/dev/disk/by-id/nvme-example-part1";
      bulk = "bulk /dev/disk/by-id/ata-example-part1 /persist/keys/bulk.key nofail\n";
      numbers = {
        ESP = 1;
        system = 2;
      };
      system = "/dev/disk/by-id/nvme-example-part2";
    };
  };

  testNamesTheMainDiskThatIsMissing = {
    expr =
      let
        inherit (withBulk.boot) initrd;
        said = lib.last initrd.systemd.services.emergency.serviceConfig.ExecStartPre;
      in
      {
        inInitrd = lib.any (
          path: "${path.source}" == "${said}"
        ) initrd.systemd.storePaths;
        text = lib.tail (lib.splitString "\n" (lib.trim said.text));
        noUsb = lib.subtractLists initrd.availableKernelModules [
          "uas"
          "usb_storage"
        ];
      };
    expected = {
      inInitrd = true;
      text = [
        "if [[ ! -e /dev/disk/by-id/nvme-example-part2 ]]; then"
        "  printf '\\n%s\\n' \\"
        "    \"monadOS does not find its disk: /dev/disk/by-id/nvme-example\" \\"
        "    \"Turn the PC off, connect that disk the same way as before, and start again.\" \\"
        "    \"If you cannot, turn Secure Boot off in the settings of the firmware, with no\" \\"
        "    \"change to its keys, start from the USB stick of the installer, and type:\" \\"
        "    \"less /etc/installer.md\" \\"
        "    \"The steps are under \\\"The PC Does Not Find Its Disk\\\".\" >/dev/console"
        "fi"
      ];
      noUsb = [ ];
    };
  };

  testSaysThatTheDataDiskIsMissing = {
    expr = {
      failure = map (
        mount:
        lib.getAttrs [ "overrideStrategy" "text" ] withBulk.systemd.units.${mount}
      ) dataMounts;
      shown = lib.hasInfix "[[ ! -e /run/missing-data-disk ]] || cat /run/missing-data-disk\n" withBulk.programs.bash.interactiveShellInit;
      text = withBulk.systemd.services.missing-data-disk.script;
    };
    expected = {
      failure = lib.replicate 2 {
        overrideStrategy = "asDropin";
        text = "[Unit]\nOnFailure=missing-data-disk.service\n";
      };
      shown = true;
      text = ''
        printf '%s\n' \
          "The data disk is not mounted: /dev/disk/by-id/ata-example" \
          "Until it is, nothing can be saved in its folders: /persist/bulk/data /persist/bulk/vms" \
          "Connect it the same way as before, and restart. If that does not help, read" \
          "\"The PC Does Not Find Its Disk\" in /persist/monad/monados/installer/README.md." |
          tee /run/missing-data-disk >&2
        exit 1
      '';
    };
  };

  testLocksTheFoldersOfTheDataDiskBeforeTheirMounts = {
    expr =
      let
        lock = withBulk.systemd.services.lock-data-folders;
      in
      {
        inherit (lock) before script wantedBy;
        inherit (lock.unitConfig) DefaultDependencies RequiresMountsFor;
      };
    expected = {
      before = dataMounts;
      DefaultDependencies = false;
      RequiresMountsFor = "/persist";
      script = ''
        for folder in /persist/bulk/data /persist/bulk/vms; do
          if ! mountpoint --quiet "$folder"; then
            mkdir --parents "$folder"
            chattr +i "$folder"
          fi
        done
      '';
      wantedBy = dataMounts;
    };
  };

  testMissesNoDataDiskThatIsNotDeclared = {
    expr = lib.intersectLists [ "lock-data-folders" "missing-data-disk" ] (
      lib.attrNames (machine { host = disks { }; }).config.systemd.services
    );
    expected = [ ];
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

  testNeedsPersistenceOnAServer = {
    expr = evaluate {
      host = serverWith { };
      settings.monad = {
        persistence.enable = lib.mkForce false;
        ssh.enable = lib.mkForce false;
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
        "x-systemd.after=systemd-cryptsetup@bulk.service"
        "subvol=@data"
      ];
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
        };
    expected = {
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

  testMakesARecoveryPassphraseWhenItFormats = {
    expr = map (host: (system { inherit host; }).enrollRecovery) [
      example
      (cloudHost { })
    ];
    expected = [
      true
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
        crypttab = config.environment.etc.crypttab.text;
        mount = lib.filter (
          option: option == "nofail" || lib.hasPrefix "x-systemd." option
        ) config.fileSystems."/persist/bulk/data".options;
      };
    expected = {
      initrd = [ "system" ];
      crypttab = ''
        bulk /dev/disk/by-id/ata-example-part1 /persist/keys/bulk.key nofail
      '';
      mount = [
        "nofail"
        "x-systemd.after=systemd-cryptsetup@bulk.service"
      ];
    };
  };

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
        inherit (boot.initrd.luks.devices.system)
          allowDiscards
          bypassWorkqueues
          crypttabExtraOpts
          keyFile
          ;
        found = boot.initrd.luks.devices.system.device;
        holds = lib.mapAttrs (_: partition: {
          inherit (partition) label size;
          code = partition.type;
          number = partition._index;
          inherit (partition.content) type;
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
      };
    expected = {
      allowDiscards = false;
      bypassWorkqueues = false;
      crypttabExtraOpts = [ "tries=0" ];
      device = "/dev/disk/by-path/pci-0000:00:05.0-scsi-0:0:0:0";
      fast = [
        "noatime"
        "compress=zstd:1"
        "nosuid"
        "nodev"
        "subvol=@fast"
      ];
      found = "/dev/disk/by-partlabel/monad-part2";
      holds = {
        start = {
          code = "EF00";
          label = "monad-part1";
          number = 1;
          size = "1G";
          type = "filesystem";
        };
        system = {
          code = "8309";
          label = "monad-part2";
          number = 2;
          size = "100%";
          type = "luks";
        };
      };
      keyFile = null;
      spinning = false;
      unencrypted."/boot" = "/dev/disk/by-partlabel/monad-part1";
    };
  };

  testRefusesAVirtualDiskBesideTheDisksOfAServer = {
    expr = devices {
      host = serverHost { };
      settings.monad.disks.virtual = "/dev/disk/by-path/pci-0000:00:05.0";
    };
    expectedError.msg = "monad.disks.virtual is a layout alone";
  };

  testRefusesBothLayouts = {
    expr = evaluate { settings.monad.disks.server = serverDisks { }; };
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

  testRefusesKindsMixedInTheFastSet = {
    expr = refused {
      disks = [
        (nvme "a")
        (hdd "fast" "b")
      ];
    };
    expectedError.msg = "monad.disks.server mixes kinds of disk in its fast set \\(nvme, hdd\\)";
  };

  testRefusesAServerWithNoFastDisk = {
    expr = refused {
      disks = [
        (hdd "large" "a")
        (hdd "large" "b")
      ];
    };
    expectedError.msg = "monad.disks.server has no disk in its fast set";
  };

  testRefusesALargeSetOfOneDisk = {
    expr = refused {
      disks = [
        (nvme "a")
        (nvme "b")
        (hdd "large" "c")
      ];
    };
    expectedError.msg = "monad.disks.server has one disk in its large set";
  };

  testNamesThePartnerOfALoneFastDisk = {
    expr = refused {
      disks = [
        (nvme "a")
        (hdd "none" "b")
      ];
      fastStack = "md";
    };
    expectedError.msg = "monad.disks.server has one disk in its fast set: name the partner";
  };

  testRefusesAPartnerOfTwoFastDisks = {
    expr = refused {
      disks = [
        (nvme "a")
        (nvme "b")
        (hdd "none" "c")
      ];
      partner = "/dev/disk/by-id/ata-c";
      partnerSize = 2600;
      fastStack = "md";
    };
    expectedError.msg = "monad.disks.server.partner mirrors a lone disk of the fast set, which has 2";
  };

  testKeepsThePartnerAmongTheOtherDisks = {
    expr =
      map
        (
          { disks, partner }:
          (builtins.tryEval (
            builtins.deepSeq
              (server {
                inherit disks partner;
                partnerSize = 2600;
                fastStack = "md";
              }).config.monad.disks.server
              true
          )).success
        )
        [
          {
            disks = [
              (nvme "a")
              (hdd "none" "b")
            ];
            partner = "/dev/disk/by-id/ata-b";
          }
          {
            disks = [
              (hdd "fast" "a")
              (nvme "b" // { set = "none"; })
            ];
            partner = "/dev/disk/by-id/nvme-b";
          }
          {
            disks = [
              (nvme "a")
              (hdd "none" "b")
            ];
            partner = "/dev/disk/by-id/ata-c";
          }
          {
            disks = [
              (nvme "a")
              (hdd "none" "b")
            ];
            partner = "/dev/disk/by-id/nvme-a";
          }
          {
            disks = [
              (nvme "a")
              (nvme "b" // { set = "none"; })
            ];
            partner = "/dev/disk/by-id/nvme-b";
          }
        ];
    expected = [
      true
      true
      false
      false
      false
    ];
  };

  testStatesThePartnerWithItsSize = {
    expr = refused {
      disks = [
        (nvme "a")
        (hdd "none" "b")
      ];
      partner = "/dev/disk/by-id/ata-b";
      fastStack = "md";
    };
    expectedError.msg = "monad.disks.server states partner and partnerSize together";
  };

  testRefusesTheSizeOfNoPartner = {
    expr = refused { partnerSize = 2600; };
    expectedError.msg = "monad.disks.server states partner and partnerSize together";
  };

  testKeepsTheDataOfAPartnerOnMd = {
    expr = refused {
      disks = [
        (nvme "a")
        (hdd "none" "b")
      ];
      partner = "/dev/disk/by-id/ata-b";
      partnerSize = 2600;
    };
    expectedError.msg = "monad.disks.server.fastStack is md with a partner";
  };

  testStatesThePartnerOfAServer = {
    expr =
      (machine {
        host = serverHost { disks = removeAttrs (serverDisks { }) [ "partner" ]; };
      }).config.disko.devices;
    expectedError.msg = "monad.host.role.server.disks.partner' was accessed but has no value defined";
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
    expr = map (serverMachine: script serverMachine.config.boot.swraid.mdadmConf) [
      (server { })
      alone
    ];
    expected = lib.replicate 2 [
      "AUTO -all"
      "CREATE names=yes"
      "PROGRAM logger"
    ];
  };

  testStartsEachArrayFromTheDisksThatHaveAPlace = {
    expr =
      map
        (
          serverMachine:
          let
            inherit (serverMachine.config.boot) initrd kernelParams;
            inherit (initrd.systemd) extraBin services;
            unit = services.monad-arrays;
          in
          {
            inherit (unit) script wantedBy before;
            inherit (unit.unitConfig) DefaultDependencies;
            service = removeAttrs unit.serviceConfig [ "ExecStart" ];
            udev = services.systemd-udevd.serviceConfig;
            word = lib.filter (lib.hasPrefix "module.") kernelParams;
            blockdev = builtins.match ".*-(util-linux)-.*/bin/(.*)" extraBin.blockdev;
            answers = baseNameOf extraBin.monad-disk-answers;
            arrays = builtins.match ".*-(monad-disks)-.*/bin/(.*)" extraBin.monad-arrays;
          }
        )
        [
          (server { })
          partnered
          alone
        ];
    expected =
      let
        legs =
          names: map (name: "/dev/mapper/integrity-${name}") (lib.splitString " " names);
        disk = serial: names: {
          device = "/dev/disk/by-id/${serial}";
          legs = legs names;
        };
        start = disks: system: fast: {
          script = import ./arrays.nix {
            inherit
              disks
              fast
              lib
              system
              ;
            chosen = "/run/monad-disks-start";
            ids = "/dev/disk/by-partuuid";
            ran = "/run/monad-disks-ran";
            screen = "/dev/kmsg";
            silent = "/run/monad-disks-silent";
            words = "/proc/cmdline";
          };
          wantedBy = [ "initrd.target" ];
          before = [ "initrd.target" ];
          DefaultDependencies = false;
          service = {
            Type = "oneshot";
            RemainAfterExit = true;
            KillMode = "process";
            RuntimeDirectory = "monad-arrays";
            TimeoutStartSec = 120;
          };
          udev.TimeoutStopSec = 5;
          word = [ "module.async_probe=1" ];
          blockdev = [
            "util-linux"
            "blockdev"
          ];
          answers = "monad-disk-answers";
          arrays = [
            "monad-disks"
            "monad-arrays"
          ];
        };
        four = [
          (disk "nvme-a" "fast-0 system-0")
          (disk "ata-b" "fast-1 system-1")
          (disk "ata-c" "system-2")
          (disk "ata-d" "system-3")
        ];
        two = [
          (disk "nvme-a" "system-0")
          (disk "nvme-b" "system-1")
        ];
      in
      [
        (start two (legs "system-0 system-1") [ ])
        (start four (legs "system-0 system-1 system-2 system-3") (legs "fast-0 fast-1"))
        (start [ (lib.head four) ] (legs "system-0") (legs "fast-0"))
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
            set = "fast";
          }).systemd.contents."/etc/integritytab".text;
        hdd =
          (initrd {
            device = "/dev/disk/by-id/ata-";
            type = "hdd";
            set = "fast";
          }).systemd.contents."/etc/integritytab".text;
        md = alone.config.boot.initrd.systemd.contents."/etc/integritytab".text;
        partner =
          partnered.config.boot.initrd.systemd.contents."/etc/integritytab".text;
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
      partner = ''
        integrity-system-0 /dev/disk/by-id/nvme-a-part2 - nofail,allow-discards
        integrity-system-1 /dev/disk/by-id/ata-b-part2 - nofail
        integrity-system-2 /dev/disk/by-id/ata-c-part2 - nofail
        integrity-system-3 /dev/disk/by-id/ata-d-part2 - nofail
        integrity-fast-0 /dev/disk/by-id/nvme-a-part3 - nofail,allow-discards
        integrity-fast-1 /dev/disk/by-id/ata-b-part4 - nofail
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
            inherit (config.fileSystems."/persist/fast") options;
          }
        )
        [
          (server { })
          alone
          (server { fastStack = "md"; })
        ];
    expected =
      let
        onArrays = {
          crypttab = ''
            fast /dev/md/fast /persist/keys/fast.key nofail,password-cache=yes
          '';
          options = [
            "noatime"
            "nosuid"
            "nodev"
            "nofail"
            "x-systemd.device-timeout=180"
            "x-systemd.requires=systemd-cryptsetup@fast.service"
            "subvol=@fast"
          ];
        };
        mounts = {
          "/boot/esp-0" = true;
          "/boot/esp-1" = true;
          "/persist/fast" = true;
        };
      in
      [
        {
          inherit mounts;
          crypttab = null;
          options = [
            "noatime"
            "nosuid"
            "nodev"
            "nofail"
            "x-systemd.after=unlock-fast-0.service"
            "x-systemd.after=unlock-fast-1.service"
            "subvol=@fast"
          ];
        }
        (
          onArrays
          // {
            mounts = {
              "/boot/esp-0" = true;
              "/persist/fast" = true;
            };
          }
        )
        (onArrays // { inherit mounts; })
      ];
  };

  testNamesTheDataOfEachRole = {
    expr = onEachRole (config: config.monad.disks.data);
    expected = {
      cloud.fast = "/persist/fast";
      server.fast = "/persist/fast";
      workstation = { };
    };
  };

  testNamesTheStartPartitionOfEachDisk = {
    expr = map (built: built.config.monad.disks.startPartitions) [
      (server {
        disks = [
          (hdd "none" "c")
          (nvme "a")
          (nvme "b")
        ];
      })
      alone
      (machine { host = cloudHost { }; })
    ];
    expected = [
      [
        "/boot/esp-0"
        "/boot/esp-1"
        "/boot/esp-2"
      ]
      [ "/boot/esp-0" ]
      [ "/boot" ]
    ];
  };

  testRefusesOtherStartPartitionsOfAServer = {
    expr =
      (machine {
        host = serverWith { };
        settings.monad.disks.startPartitions = [ "/elsewhere" ];
      }).config.monad.disks.startPartitions;
    expectedError.msg = "monad.disks.startPartitions' is read-only";
  };

  testShowsTheDisksOfAServerToWhoEnters =
    let
      session =
        built: service: built.config.security.pam.services.${service}.rules.session;
      services = lib.genAttrs [
        "login"
        "sshd"
      ];
      greeting = (alone.pkgs.callPackage ./greeting.nix { monad-disks = null; }).text;
    in
    {
      expr = {
        server = services (
          service:
          let
            inherit (session alone service) monad-disks motd;
          in
          {
            inherit (monad-disks) control;
            after = monad-disks.order - motd.order;
            module = baseNameOf monad-disks.modulePath;
            program = baseNameOf (lib.last monad-disks.args);
            words = lib.init monad-disks.args;
          }
        );
        workstation = session (machine { }) "login" ? monad-disks;
        asks = lib.hasInfix "hear /run/current-system/sw/bin/monad-boot stays" greeting;
        inherits = lib.hasInfix ":$PATH" greeting;
      };
      expected = {
        server = services (_: {
          control = "optional";
          after = 20;
          module = "pam_exec.so";
          program = "monad-disks-greeting";
          words = [
            "quiet"
            "quiet_log"
            "stdout"
            "type=open_session"
          ];
        });
        workstation = false;
        asks = true;
        inherits = false;
      };
    };

  testKeepsADeadDiskOfTheDataReadyForSystemd = {
    expr =
      lib.all
        (
          machine:
          lib.hasInfix ''
            SUBSYSTEM=="block", ENV{DM_NAME}=="fast-*|large-*", ENV{ID_FS_USAGE}=="", IMPORT{db}="ID_FS_USAGE"
          '' machine.config.services.udev.extraRules
        )
        [
          (server { })
          partnered
        ];
    expected = true;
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

  testScrubsEachBtrfsOfAServerAndKeepsTheResult = {
    expr =
      map
        (
          built:
          let
            inherit (built) config;
            scrub = config.systemd.services."btrfs-scrub@";
          in
          {
            inherit (config.services.btrfs.autoScrub) enable fileSystems;
            inherit (scrub) restartIfChanged;
            waits = lib.elem "monad-disks-read.service" scrub.after;
            inherit (scrub.serviceConfig) StateDirectory;
            after = script scrub.serviceConfig.ExecStopPost;
            cancel = lib.hasSuffix "-monad-scrub-cancel/bin/monad-scrub-cancel %f" scrub.serviceConfig.ExecStop;
            kept = lib.intersectLists [
              "/var/lib/btrfs"
              "/var/lib/monad-disks"
            ] config.monad.persistence.directories;
            inherit ((layoutOf built).sets.fast.scrub) result;
          }
        )
        [
          (server { })
          partnered
        ];
    expected =
      map
        (large: {
          waits = true;
          enable = true;
          fileSystems = [
            "/"
            "/persist/fast"
          ]
          ++ large;
          restartIfChanged = false;
          StateDirectory = [
            "btrfs"
            "monad-disks"
          ];
          after = [ "monad-disks record-scrub %f \${EXIT_STATUS}" ];
          cancel = true;
          kept = [
            "/var/lib/btrfs"
            "/var/lib/monad-disks"
          ];
          result = "/var/lib/monad-disks/fast.json";
        })
        [
          [ ]
          [ "/persist/large" ]
        ];
  };

  testChecksEachMirrorOfAServerEachMonth = {
    expr =
      map
        (
          built:
          lib.filter (lib.hasPrefix "monad-disks-") built.config.systemd.targets.timers.wants
        )
        [
          alone
          (server { })
          (server { fastStack = "md"; })
          partnered
        ];
    expected = [
      [ ]
      [ "monad-disks-md-check@md_system.timer" ]
      [
        "monad-disks-md-check@md_system.timer"
        "monad-disks-md-check@md_fast.timer"
      ]
      [
        "monad-disks-md-check@md_system.timer"
        "monad-disks-md-check@md_fast.timer"
      ]
    ];
  };

  testChecksAMirrorWithNoMoreThanItNeeds = {
    expr =
      map
        (
          kind:
          lib.filter (line: !lib.hasPrefix "Environment=" line) (
            script (server { }).config.systemd.units."monad-disks-md-check@.${kind}".text
          )
        )
        [
          "service"
          "timer"
        ];
    expected = map script [
      ''
        [Unit]
        Description=Read both copies of each block of %i
        [Service]
        X-RestartIfChanged=false
        CapabilityBoundingSet=CAP_SYS_ADMIN
        ExecStart=monad-disks check-array %i
        KillMode=mixed
        LockPersonality=true
        MemoryDenyWriteExecute=true
        NoNewPrivileges=true
        PrivateDevices=true
        PrivateNetwork=true
        PrivateTmp=true
        ProtectClock=true
        ProtectControlGroups=true
        ProtectHome=true
        ProtectHostname=true
        ProtectKernelLogs=true
        ProtectKernelModules=true
        ProtectSystem=strict
        RestrictAddressFamilies=none
        RestrictNamespaces=true
        RestrictRealtime=true
        RestrictSUIDSGID=true
        StateDirectory=monad-disks
        SystemCallArchitectures=native
        SystemCallFilter=@system-service
        Type=oneshot
      ''
      ''
        [Unit]
        Description=Read both copies of each block of %i each month
        [Timer]
        AccuracySec=1d
        OnCalendar=monthly
        Persistent=true
      ''
    ];
  };

  testAddsDisksAgainOnlyToMirrors = {
    expr =
      map (built: built.config.systemd.services.monad-disks-return.before or null)
        [
          alone
          (server { })
          (server { fastStack = "md"; })
          partnered
        ];
    expected = [
      null
      [ "systemd-user-sessions.service" ]
      [
        "systemd-user-sessions.service"
        "systemd-cryptsetup@fast.service"
      ]
      [
        "systemd-user-sessions.service"
        "systemd-cryptsetup@fast.service"
      ]
    ];
  };

  testAddsTheDisksAgainAtEachStart = {
    expr = lib.filter (line: !lib.hasPrefix "Environment=" line) (
      script partnered.config.systemd.units."monad-disks-return.service".text
    );
    expected = script ''
      [Unit]
      Before=systemd-user-sessions.service systemd-cryptsetup@fast.service
      Description=Add again the disks that the start left out of their arrays
      [Service]
      X-RestartIfChanged=false
      CapabilityBoundingSet=CAP_SYS_ADMIN
      DeviceAllow=block-device-mapper rw
      DeviceAllow=block-md rw
      DevicePolicy=closed
      ExecStart=monad-disks return-disks
      KillMode=process
      LockPersonality=true
      MemoryDenyWriteExecute=true
      NoNewPrivileges=true
      PrivateNetwork=true
      PrivateTmp=true
      ProtectClock=true
      ProtectControlGroups=true
      ProtectHome=true
      ProtectHostname=true
      ProtectKernelLogs=true
      ProtectKernelModules=true
      ProtectSystem=strict
      ReadWritePaths=-/run/mdadm
      ReadWritePaths=-/run/monad-disks-ran
      RemainAfterExit=true
      RestrictAddressFamilies=AF_UNIX
      RestrictNamespaces=true
      RestrictRealtime=true
      RestrictSUIDSGID=true
      RuntimeDirectory=monad-disks-return
      RuntimeDirectoryPreserve=true
      StateDirectory=monad-disks
      SystemCallArchitectures=native
      SystemCallFilter=@system-service
      TimeoutStartSec=50
      TimeoutStopSec=10
      Type=oneshot
      [Install]
      WantedBy=multi-user.target
    '';
  };

  testReadsWhatTheDisksInUseHoldWithNoMoreThanToAddOne =
    let
      unit = name: script partnered.config.systemd.units."${name}.service".text;

      added = unit "monad-disks-return";

      read = unit "monad-disks-read";
    in
    {
      expr = {
        more = lib.subtractLists added read;
        less = lib.subtractLists read added;
        alone = alone.config.systemd.services ? monad-disks-read;
        onBtrfs = (layoutOf (server { })).sets.system.read.unit;
        runsOnBtrfs =
          (server { })
          .config.systemd.services.monad-disks-read.serviceConfig.RuntimeDirectory;
        opensOnBtrfs =
          lib.filter (line: lib.hasInfix "loop" line || lib.hasInfix "mount" line)
            (
              lib.splitString "\n"
                (server { }).config.systemd.units."monad-disks-read.service".text
            );
      };
      expected = {
        more = [
          "After=monad-disks-return.service modprobe@loop.service"
          "Description=Read what the disks in use hold before an old disk comes back"
          "Wants=modprobe@loop.service"
          "DeviceAllow=/dev/loop-control rw"
          "DeviceAllow=/dev/mapper/control rw"
          "DeviceAllow=block-loop rw"
          "ExecStart=monad-disks read-disks"
          "RuntimeDirectory=monad-disks-read"
          "SystemCallFilter=@mount"
        ];
        less = [
          "Before=systemd-user-sessions.service systemd-cryptsetup@fast.service"
          "Description=Add again the disks that the start left out of their arrays"
          "ExecStart=monad-disks return-disks"
          "RemainAfterExit=true"
          "RuntimeDirectory=monad-disks-return"
          "RuntimeDirectoryPreserve=true"
          "TimeoutStartSec=50"
          "[Install]"
          "WantedBy=multi-user.target"
        ];
        alone = false;
        onBtrfs = "monad-disks-read.service";
        runsOnBtrfs = "monad-disks-read";
        opensOnBtrfs = [ ];
      };
    };

  testRefusesASwapFileOnlyOnAMirror = {
    expr =
      map
        (
          { alone, device }:
          (builtins.tryEval (evaluate {
            host = serverWith {
              disks = [ (nvme "a") ] ++ lib.optional (!alone) (nvme "b");
              fastStack = "md";
              inherit alone;
            };
            person = keyed;
            settings.swapDevices = [ { inherit device; } ];
          })).success
        )
        [
          {
            alone = false;
            device = "/dev/disk/by-id/nvme-a-part9";
          }
          {
            alone = true;
            device = "/var/swap";
          }
        ];
    expected = [
      true
      true
    ];
  };

  testRefusesASwapFileOnAMirror = {
    expr = evaluate {
      host = serverHost { };
      settings.swapDevices = [ { device = "/var/swap"; } ];
    };
    expectedError.msg = "has two disks or more, and swaps to a file";
  };

  testReadsEachPlaceBeforeItFormatsIt =
    let
      below =
        place:
        lib.optionals (place != null) (
          [ place ]
          ++ below (place.content or null)
          ++ lib.concatMap (part: below part.content) (
            lib.attrValues (place.partitions or { })
          )
        );

      formatted =
        { config, ... }:
        lib.filter
          (
            place:
            lib.elem place.type [
              "btrfs"
              "disk"
              "filesystem"
              "luks"
            ]
          )
          (
            lib.concatMap below (
              lib.concatMap lib.attrValues [
                config.disko.devices.disk
                config.disko.devices.mdadm
              ]
            )
          );

      first = place: lib.head (script place.preCreateHook ++ [ "" ]);
    in
    {
      expr =
        lib.mapAttrs
          (_: built: {
            places = lib.length (formatted built);
            others = lib.unique (
              lib.remove ''monad-disk-readable "$device"'' (map first (formatted built))
            );
          })
          {
            cloud = machine { host = cloudHost { }; };
            workstation = machine { host = disks { inherit bulk; }; };
            inherit alone partnered tiered;
          };
      expected = {
        cloud = {
          places = 4;
          others = [
            "monad-disk-readable /dev/disk/by-path/pci-0000:00:05.0-scsi-0:0:0:0"
          ];
        };
        workstation = {
          places = 7;
          others = [
            "monad-disk-readable /dev/disk/by-id/nvme-example /dev/disk/by-id/ata-example"
          ];
        };
        alone = {
          places = 6;
          others = [ "monad-disk-readable /dev/disk/by-id/nvme-a" ];
        };
        partnered = {
          places = 15;
          others = [
            "monad-disk-readable /dev/disk/by-id/nvme-a /dev/disk/by-id/ata-b /dev/disk/by-id/ata-c /dev/disk/by-id/ata-d"
            "monad-disk-readable /dev/mapper/large-1 /dev/mapper/large-2"
          ];
        };
        tiered = {
          places = 19;
          others = [
            "monad-disk-readable /dev/disk/by-id/nvme-a /dev/disk/by-id/nvme-b /dev/disk/by-id/ata-c /dev/disk/by-id/ata-d /dev/disk/by-id/ata-e"
            "monad-disk-readable /dev/mapper/fast-0 /dev/mapper/fast-1"
            "monad-disk-readable /dev/mapper/large-2 /dev/mapper/large-3 /dev/mapper/large-4"
          ];
        };
      };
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
          [ -e /tmp/recovery ] || [ -n "''${MONAD_RECOVERY_KEPT+x}" ] || (set +x && umask 077 && head -c 4096 /dev/urandom | tr -dc cbdefghijklnrtuv | head -c 64 | fold -w 8 | paste -s -d - | tr -d '\n' > /tmp/recovery.new && mv /tmp/recovery.new /tmp/recovery)
          grep -Eqx '([cbdefghijklnrtuv]{8}-){7}[cbdefghijklnrtuv]{8}' /tmp/recovery
        '';
      in
      lib.mapAttrs (_: script) {
        member = ''
          monad-disk-readable /dev/disk/by-id/nvme-b-part2
          signature=$(head -c 7 /dev/disk/by-id/nvme-b-part2)
          if [ "$signature" = integrt ]; then
            [ -e /dev/mapper/integrity-system-1 ] || integritysetup open --allow-discards /dev/disk/by-id/nvme-b-part2 integrity-system-1
            mdadm --examine /dev/mapper/integrity-system-1 > /dev/null || {
              echo "/dev/disk/by-id/nvme-b-part2: a format cut halfway, or blocks that do not read, so it was not formatted. If it may hold data, check its cable and its port, then try again. To give up all that every disk holds, destroy the layout and format it again." >&2
              exit 1
            }
          else
            integritysetup format --batch-mode --sector-size 4096 /dev/disk/by-id/nvme-b-part2 --progress-json --progress-frequency 30 > >(jq --raw-output --unbuffered '"\(.device): \(100 * (.device_bytes | tonumber) / (.device_size | tonumber) | floor)% written, \((.eta_ms | tonumber) / 60000 | ceil) minutes left"')
            integritysetup open --allow-discards /dev/disk/by-id/nvme-b-part2 integrity-system-1
          fi
        '';
        array = ''
          if [ ! -e /dev/md/system ]; then
            monad-disk-readable /dev/mapper/integrity-system-0 /dev/mapper/integrity-system-1
            if { mdadm --examine /dev/mapper/integrity-system-0 || mdadm --examine /dev/mapper/integrity-system-1; } > /dev/null 2>&1; then
              mdadm --assemble /dev/md/system /dev/mapper/integrity-system-0 /dev/mapper/integrity-system-1
            fi
          fi
        '';
        remount = ''
          [ -e /dev/mapper/integrity-system-0 ] || integritysetup open --allow-discards /dev/disk/by-id/nvme-a-part2 integrity-system-0
          [ -e /dev/mapper/integrity-system-1 ] || integritysetup open --allow-discards /dev/disk/by-id/nvme-b-part2 integrity-system-1
        '';
        recovery = ''
          monad-disk-readable "$device"
          ${recovery}
        '';
        shown = ''
          if [ -z "''${MONAD_RECOVERY_KEPT+x}" ]; then
            (set +x && echo "Recovery passphrase of every disk of this server, kept apart from the stick: $(cat /tmp/recovery)")
            [ -n "''${IN_DISKO_TEST+x}" ] || read -r -p "Press Enter once the recovery passphrase is kept safe."
          fi
        '';
        data = ''
          monad-disk-readable "$device"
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

  testTellsEveryServerWhereToWriteDisksThatRanApart = {
    expr = map (built: (layoutOf built).apart) [
      partnered
      tiered
    ];
    expected = lib.replicate 2 "/var/lib/monad-disks/apart";
  };

  testTellsOnlyAServerWithTwoFastDisksOnMdWhereACopyWaits = {
    expr = map (built: (layoutOf built).look or null) [
      partnered
      (server { })
      alone
    ];
    expected = [
      "/var/lib/monad-disks/look.json"
      null
      null
    ];
  };

  testWritesTheLayoutForItsProgram = {
    expr = layoutOf alone // {
      sets = namesOf (layoutOf alone).sets;
    };
    expected = {
      disks = [
        {
          device = "/dev/disk/by-id/nvme-a";
          type = "nvme";
          set = "fast";
          partitions = {
            esp = "/dev/disk/by-id/nvme-a-part1";
            system = "/dev/disk/by-id/nvme-a-part2";
            data = "/dev/disk/by-id/nvme-a-part3";
          };
          table = "--align-end --new=1:0:+4096M --typecode=1:EF00 --change-name=1:esp-0 --new=2:0:+1536M --typecode=2:8300 --change-name=2:system-0 --new=3:0:-64M --typecode=3:8300 --change-name=3:data-0";
          format = [
            "udevadm settle --timeout=120"
            "mkfs.vfat -F 32 /dev/disk/by-id/nvme-a-part1"
            "integritysetup format --batch-mode --sector-size 4096 /dev/disk/by-id/nvme-a-part3"
            "integritysetup open --allow-discards /dev/disk/by-id/nvme-a-part3 integrity-fast-0"
            "integritysetup format --batch-mode --sector-size 4096 /dev/disk/by-id/nvme-a-part2"
            "integritysetup open --allow-discards /dev/disk/by-id/nvme-a-part2 integrity-system-0"
          ];
          recovery = null;
          start = "/boot/esp-0";
          writeMostly = false;
        }
      ];
      fastStack = "md";
      mounts.fast = "/persist/fast";
      apart = "/var/lib/monad-disks/apart";
      notes = "/run/monad-boot-start/notes";
      sets = {
        fast = {
          scrub = {
            unit = "btrfs-scrub@persist-fast.service";
            result = "/var/lib/monad-disks/fast.json";
          };
          array = "md_fast";
          members = [ "integrity-fast-0" ];
        };
        system = {
          scrub = {
            unit = "btrfs-scrub@-.service";
            result = "/var/lib/monad-disks/system.json";
          };
          array = "md_system";
          members = [ "integrity-system-0" ];
          spares = [ ];
        };
      };
      inherit stick;
      stickSize = 4096;
      systemSize = 1536;
      partner = null;
      partnerSize = null;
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
        arrayed = lib.mapAttrs (
          _: array: array.content.content.extraArgs
        ) aloneDevices.mdadm;
        keys =
          map (luks: { inherit (luks) enrollRecovery additionalKeyFiles settings; })
            [
              devices.mdadm.system.content
              (data "disk-0")
              (data "disk-1")
              aloneDevices.mdadm.fast.content
            ];
        fast = { inherit (fileSystems."/persist/fast") device options; };
        modules =
          lib.subtractLists
            (lib.intersectLists alone.config.boot.initrd.availableKernelModules
              (server { }).config.boot.initrd.availableKernelModules
            )
            (
              [
                "dm_integrity"
                "usb_storage"
                "uas"
              ]
              ++ import ./cards.nix
            );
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
            "--csum"
            "xxhash"
            "-L"
            "fast"
            "-d"
            "raid1"
            "-m"
            "raid1"
            "/dev/mapper/fast-1"
          ];
        };
        arrayed = {
          fast = [
            "--csum"
            "xxhash"
            "-L"
            "fast"
          ];
          system = [
            "-f"
            "--csum"
            "xxhash"
            "-L"
            "monad"
          ];
        };
        keys = map opened [
          {
            keyFile = "/dev/disk/by-partuuid/${stick}";
            keyFileSize = 4096;
            keyFileTimeout = 10;
            crypttabExtraOpts = [
              "tries=0"
              "x-systemd.device-timeout=150"
            ];
          }
          { keyFile = "/tmp/fast.key"; }
          { keyFile = "/tmp/fast.key"; }
          { keyFile = "/tmp/fast.key"; }
        ];
        fast = {
          device = "/dev/mapper/fast-0";
          options = [
            "noatime"
            "nosuid"
            "nodev"
            "nofail"
            "x-systemd.after=unlock-fast-0.service"
            "x-systemd.after=unlock-fast-1.service"
            "subvol=@fast"
          ];
        };
        modules = [ ];
      };
  };

  testAsksBeforeEachUpdateWhetherADiskEnters = {
    expr =
      let
        check = (server { }).config.system.preSwitchChecks.monad-disks;
      in
      {
        asks = script check;
        elsewhere = (machine { }).config.system.preSwitchChecks ? monad-disks;
        ofTheNewVersion = lib.hasPrefix "${builtins.storeDir}/" check;
      };
    expected = {
      asks = [ "monad-disks lets-update" ];
      elsewhere = false;
      ofTheNewVersion = true;
    };
  };

  testGivesTheProgramTheDiskOfEachMember = {
    expr = {
      members = map (held: "${held.name} ${held.disk} ${baseNameOf held.partition}") (
        lib.concatMap (set: set.members ++ set.spares or [ ]) (
          lib.attrValues (layoutOf partnered).sets
          ++ lib.attrValues (layoutOf (server { })).sets
        )
      );
      programs = lib.count (package: lib.getName package == "monad-disks") (
        partnered.config.environment.systemPackages
        ++ (server { }).config.environment.systemPackages
      );
    };
    expected = {
      members = [
        "integrity-fast-0 /dev/disk/by-id/nvme-a nvme-a-part3"
        "integrity-fast-1 /dev/disk/by-id/ata-b ata-b-part4"
        "large-1 /dev/disk/by-id/ata-b ata-b-part3"
        "large-2 /dev/disk/by-id/ata-c ata-c-part3"
        "integrity-system-0 /dev/disk/by-id/nvme-a nvme-a-part2"
        "integrity-system-1 /dev/disk/by-id/ata-b ata-b-part2"
        "integrity-system-2 /dev/disk/by-id/ata-c ata-c-part2"
        "integrity-system-3 /dev/disk/by-id/ata-d ata-d-part2"
        "fast-0 /dev/disk/by-id/nvme-a nvme-a-part3"
        "fast-1 /dev/disk/by-id/nvme-b nvme-b-part3"
        "integrity-system-0 /dev/disk/by-id/nvme-a nvme-a-part2"
        "integrity-system-1 /dev/disk/by-id/nvme-b nvme-b-part2"
      ];
      programs = 2;
    };
  };

  testGivesAWholeDiskToAPairOfOneKind = {
    expr =
      lib.mapAttrsToList (_: disk: disk.content.partitions.data.end)
        (server { fastStack = "md"; }).config.disko.devices.disk;
    expected = [
      "-0"
      "-0"
    ];
  };

  testGivesTheProgramTheStepsOfASlowerDisk = {
    expr = {
      inherit (lib.elemAt (layoutOf partnered).disks 1)
        table
        format
        recovery
        writeMostly
        ;
      spare = {
        inherit (lib.elemAt (layoutOf partnered).disks 3) format recovery writeMostly;
      };
    };
    expected = {
      table = "--align-end --new=1:0:+4096M --typecode=1:EF00 --change-name=1:esp-1 --new=2:0:+1536M --typecode=2:8300 --change-name=2:system-1 --new=3:0:-2600M --typecode=3:8300 --change-name=3:data-1 --new=4:0:-0 --typecode=4:8300 --change-name=4:partner-1";
      format = [
        "udevadm settle --timeout=120"
        "mkfs.vfat -F 32 /dev/disk/by-id/ata-b-part1"
        "integritysetup format --batch-mode --sector-size 4096 /dev/disk/by-id/ata-b-part4"
        "integritysetup open /dev/disk/by-id/ata-b-part4 integrity-fast-1"
        "integritysetup format --batch-mode --sector-size 4096 /dev/disk/by-id/ata-b-part2"
        "integritysetup open /dev/disk/by-id/ata-b-part2 integrity-system-1"
        "cryptsetup luksFormat --batch-mode --sector-size 4096 --luks2-metadata-size 64k --key-file /persist/keys/large.key /dev/disk/by-id/ata-b-part3"
        "cryptsetup open --persistent --key-file /persist/keys/large.key /dev/disk/by-id/ata-b-part3 large-1"
      ];
      recovery = "cryptsetup luksAddKey --batch-mode --key-file /persist/keys/large.key /dev/disk/by-id/ata-b-part3 -";
      writeMostly = true;
      spare = {
        format = [
          "udevadm settle --timeout=120"
          "mkfs.vfat -F 32 /dev/disk/by-id/ata-d-part1"
          "integritysetup format --batch-mode --sector-size 4096 /dev/disk/by-id/ata-d-part2"
          "integritysetup open /dev/disk/by-id/ata-d-part2 integrity-system-3"
        ];
        recovery = null;
        writeMostly = true;
      };
    };
  };

  testGivesTheProgramTheStepsOfADiskOfABtrfs = {
    expr =
      let
        host = serverWith {
          disks = [
            (nvme "a")
            (nvme "b")
            (hdd "large" "c" // { type = "ssd"; })
            (hdd "large" "d")
            (nvme "e")
          ];
        };
        layouts = map layoutOf [
          (machine { inherit host; })
          (machine {
            inherit host;
            cpus = [ { features = [ ]; } ];
          })
        ];
      in
      {
        encryption = map (
          layout:
          map (place: lib.drop 4 (lib.elemAt layout.disks place).format) [
            2
            4
          ]
        ) layouts;
        recovery = map (disk: disk.recovery) (lib.head layouts).disks;
        metadata = lib.mapAttrs (_: set: set.metadata or null) (lib.head layouts).sets;
      };
    expected = {
      encryption = [
        [
          [
            "cryptsetup luksFormat --batch-mode --sector-size 4096 --luks2-metadata-size 64k --key-file /persist/keys/large.key /dev/disk/by-id/ata-c-part3"
            "cryptsetup open --persistent --allow-discards --perf-no_read_workqueue --perf-no_write_workqueue --key-file /persist/keys/large.key /dev/disk/by-id/ata-c-part3 large-2"
          ]
          [
            "cryptsetup luksFormat --batch-mode --sector-size 4096 --luks2-metadata-size 64k --key-file /persist/keys/fast.key /dev/disk/by-id/nvme-e-part3"
            "cryptsetup open --persistent --allow-discards --key-file /persist/keys/fast.key /dev/disk/by-id/nvme-e-part3 fast-4"
          ]
        ]
        [
          [
            "cryptsetup luksFormat --batch-mode --cipher xchacha12,aes-adiantum-plain64 --sector-size 4096 --luks2-metadata-size 64k --key-file /persist/keys/large.key /dev/disk/by-id/ata-c-part3"
            "cryptsetup open --persistent --allow-discards --key-file /persist/keys/large.key /dev/disk/by-id/ata-c-part3 large-2"
          ]
          [
            "cryptsetup luksFormat --batch-mode --cipher xchacha12,aes-adiantum-plain64 --sector-size 4096 --luks2-metadata-size 64k --key-file /persist/keys/fast.key /dev/disk/by-id/nvme-e-part3"
            "cryptsetup open --persistent --allow-discards --key-file /persist/keys/fast.key /dev/disk/by-id/nvme-e-part3 fast-4"
          ]
        ]
      ];
      recovery = [
        "cryptsetup luksAddKey --batch-mode --key-file /persist/keys/fast.key /dev/disk/by-id/nvme-a-part3 -"
        "cryptsetup luksAddKey --batch-mode --key-file /persist/keys/fast.key /dev/disk/by-id/nvme-b-part3 -"
        "cryptsetup luksAddKey --batch-mode --key-file /persist/keys/large.key /dev/disk/by-id/ata-c-part3 -"
        "cryptsetup luksAddKey --batch-mode --key-file /persist/keys/large.key /dev/disk/by-id/ata-d-part3 -"
        "cryptsetup luksAddKey --batch-mode --key-file /persist/keys/fast.key /dev/disk/by-id/nvme-e-part3 -"
      ];
      metadata = {
        fast = "raid1c3";
        large = "raid1";
        system = null;
      };
    };
  };

  testWritesTheLayoutOfAPartner = {
    expr =
      let
        layout = layoutOf partnered;
      in
      {
        inherit (layout) mounts partner partnerSize;
        sets = namesOf layout.sets;
        disks = map (disk: disk.set) layout.disks;
        partitions = map (disk: disk.partitions.partner or null) layout.disks;
      };
    expected = {
      mounts = {
        fast = "/persist/fast";
        large = "/persist/large";
      };
      partner = "/dev/disk/by-id/ata-b";
      partnerSize = 2600;
      sets = {
        fast = {
          check = {
            unit = "monad-disks-md-check@md_fast.service";
            result = "/var/lib/monad-disks/md_fast.json";
          };
          scrub = {
            unit = "btrfs-scrub@persist-fast.service";
            result = "/var/lib/monad-disks/fast.json";
          };
          read = {
            unit = "monad-disks-read.service";
            result = "/var/lib/monad-disks/md_fast-read.json";
            key = "/persist/keys/fast.key";
          };
          array = "md_fast";
          members = [
            "integrity-fast-0"
            "integrity-fast-1"
          ];
          return = "monad-disks-return.service";
        };
        large = {
          scrub = {
            unit = "btrfs-scrub@persist-large.service";
            result = "/var/lib/monad-disks/large.json";
          };
          metadata = "raid1";
          members = [
            "large-1"
            "large-2"
          ];
        };
        system = {
          check = {
            unit = "monad-disks-md-check@md_system.service";
            result = "/var/lib/monad-disks/md_system.json";
          };
          scrub = {
            unit = "btrfs-scrub@-.service";
            result = "/var/lib/monad-disks/system.json";
          };
          read = {
            unit = "monad-disks-read.service";
            result = "/var/lib/monad-disks/md_system-read.json";
          };
          array = "md_system";
          members = [
            "integrity-system-0"
            "integrity-system-1"
          ];
          spares = [
            "integrity-system-2"
            "integrity-system-3"
          ];
          return = "monad-disks-return.service";
        };
      };
      disks = [
        "fast"
        "large"
        "large"
        "none"
      ];
      partitions = [
        null
        "/dev/disk/by-id/ata-b-part4"
        null
        null
      ];
    };
  };

  testLeavesThePartnerItsPartition = {
    expr = lib.mapAttrs (
      _: disk:
      lib.mapAttrs (_: partition: {
        number = partition._index;
        inherit (partition) device end;
        held = partition.content.type or null;
      }) (removeAttrs disk.content.partitions [ "esp" ])
    ) partnered.config.disko.devices.disk;
    expected =
      let
        partition = device: number: end: held: {
          device = "/dev/disk/by-id/${device}-part${toString number}";
          inherit number end held;
        };
      in
      {
        disk-0 = {
          system = partition "nvme-a" 2 "+1536M" "mdraid";
          data = partition "nvme-a" 3 "-64M" "mdraid";
        };
        disk-1 = {
          system = partition "ata-b" 2 "+1536M" null;
          data = partition "ata-b" 3 "-2600M" "luks";
          partner = partition "ata-b" 4 "-0" null;
        };
        disk-2 = {
          system = partition "ata-c" 2 "+1536M" null;
          data = partition "ata-c" 3 "-0" "luks";
        };
        disk-3 = {
          system = partition "ata-d" 2 "+1536M" null;
          data = partition "ata-d" 3 "-0" null;
        };
      };
  };

  testJoinsTheSlowerDisksAtFormat = {
    expr =
      let
        inherit (partnered.config.disko.devices) disk mdadm;
      in
      lib.mapAttrs (_: script) {
        fast = disk.disk-0.postCreateHook;
        partner = disk.disk-1.postCreateHook;
        spare = disk.disk-3.postCreateHook;
        array = mdadm.fast.preCreateHook;
        remount = mdadm.fast.preMountHook;
        mirrored = mdadm.fast.postCreateHook;
        spared = mdadm.system.postCreateHook;
        tiered = tiered.config.disko.devices.mdadm.system.postCreateHook;
        alone = alone.config.disko.devices.mdadm.system.postCreateHook;
      };
    expected =
      let
        format = part: name: ''
          monad-disk-readable ${part}
          signature=$(head -c 7 ${part})
          if [ "$signature" = integrt ]; then
            [ -e /dev/mapper/${name} ] || integritysetup open ${part} ${name}
            mdadm --examine /dev/mapper/${name} > /dev/null || {
              echo "${part}: a format cut halfway, or blocks that do not read, so it was not formatted. If it may hold data, check its cable and its port, then try again. To give up all that every disk holds, destroy the layout and format it again." >&2
              exit 1
            }
          else
            integritysetup format --batch-mode --sector-size 4096 ${part} --progress-json --progress-frequency 30 > >(jq --raw-output --unbuffered '"\(.device): \(100 * (.device_bytes | tonumber) / (.device_size | tonumber) | floor)% written, \((.eta_ms | tonumber) / 60000 | ceil) minutes left"')
            integritysetup open ${part} ${name}
          fi
        '';
        spare = n: ''
          monad-disk-readable /dev/mapper/integrity-system-${n}
          mdadm --examine /dev/mapper/integrity-system-${n} > /dev/null 2>&1 || mdadm /dev/md/system --add-spare /dev/mapper/integrity-system-${n}
          member=/sys/class/block/$(basename "$(realpath /dev/md/system)")/md/dev-$(basename "$(realpath /dev/mapper/integrity-system-${n})")
          echo writemostly > "$member/state"
        '';
      in
      lib.mapAttrs (_: script) {
        fast = "";
        partner = ''
          ${format "/dev/disk/by-id/ata-b-part2" "integrity-system-1"}
          ${format "/dev/disk/by-id/ata-b-part4" "integrity-fast-1"}
        '';
        spare = format "/dev/disk/by-id/ata-d-part2" "integrity-system-3";
        array = ''
          if [ ! -e /dev/md/fast ]; then
            monad-disk-readable /dev/mapper/integrity-fast-0 /dev/mapper/integrity-fast-1
            if { mdadm --examine /dev/mapper/integrity-fast-0 || mdadm --examine /dev/mapper/integrity-fast-1; } > /dev/null 2>&1; then
              mdadm --assemble /dev/md/fast /dev/mapper/integrity-fast-0 /dev/mapper/integrity-fast-1
            fi
          fi
        '';
        remount = ''
          [ -e /dev/mapper/integrity-fast-0 ] || integritysetup open --allow-discards /dev/disk/by-id/nvme-a-part3 integrity-fast-0
          [ -e /dev/mapper/integrity-fast-1 ] || integritysetup open /dev/disk/by-id/ata-b-part4 integrity-fast-1
        '';
        mirrored = ''
          monad-disk-readable /dev/mapper/integrity-fast-1
          mdadm --examine /dev/mapper/integrity-fast-1 > /dev/null 2>&1 || mdadm /dev/md/fast --add-spare /dev/mapper/integrity-fast-1
          member=/sys/class/block/$(basename "$(realpath /dev/md/fast)")/md/dev-$(basename "$(realpath /dev/mapper/integrity-fast-1)")
          echo writemostly > "$member/state"
          mdadm --grow /dev/md/fast --raid-devices=2
          timeout 30 sh -c 'until [ "$(cat "$1")" != none ]; do sleep 0.1; done' sh "$member/slot"
        '';
        spared = ''
          ${spare "1"}
          mdadm --grow /dev/md/system --raid-devices=2
          timeout 30 sh -c 'until [ "$(cat "$1")" != none ]; do sleep 0.1; done' sh "$member/slot"
          ${spare "2"}
          ${spare "3"}
        '';
        tiered = ''
          ${spare "2"}
          ${spare "3"}
          ${spare "4"}
        '';
        alone = "";
      };
  };

  testTreatsAPairAsItsFasterDisk = {
    expr =
      let
        inherit
          ((server {
            disks = [
              (hdd "fast" "a")
              (hdd "none" "b" // { type = "nvme"; })
            ];
            partner = "/dev/disk/by-id/ata-b";
            partnerSize = 2600;
            fastStack = "md";
          }).config
          )
          disko
          fileSystems
          ;
      in
      {
        trims = lib.mapAttrs (
          _: array: array.content.settings.allowDiscards or false
        ) disko.devices.mdadm;
        spinning = lib.attrNames (
          lib.filterAttrs (
            _: fileSystem: lib.elem "autodefrag" fileSystem.options
          ) fileSystems
        );
      };
    expected = {
      trims = {
        fast = true;
        system = true;
      };
      spinning = [ ];
    };
  };

  testAvoidsTheReadsOfSlowerDisksOnly = {
    expr =
      let
        kinds = [
          "nvme"
          "ssd"
          "hdd"
        ];
        disk =
          type: set: serial:
          hdd set serial // { inherit type; };
        avoids = array: lib.hasInfix "echo writemostly" array.postCreateHook;
      in
      {
        spares = lib.genAttrs kinds (
          fast:
          lib.filter (
            type:
            avoids
              (server {
                disks = [
                  (disk fast "fast" "a")
                  (disk fast "fast" "b")
                  (disk type "none" "c")
                ];
              }).config.disko.devices.mdadm.system
          ) kinds
        );
        partner =
          let
            built = server {
              disks = [
                (hdd "fast" "a")
                (disk "nvme" "none" "b")
                (disk "ssd" "none" "c")
              ];
              partner = "/dev/disk/by-id/ata-b";
              partnerSize = 2600;
              fastStack = "md";
            };
          in
          lib.mapAttrs (
            set: array:
            lib.filter
              (
                n:
                lib.hasInfix "/dev/mapper/integrity-${set}-${n})\")\necho writemostly" array.postCreateHook
              )
              [
                "0"
                "1"
                "2"
              ]
          ) built.config.disko.devices.mdadm
          // {
            replaced = map (disk: disk.writeMostly) (layoutOf built).disks;
          };
      };
    expected = {
      spares = {
        nvme = [
          "ssd"
          "hdd"
        ];
        ssd = [ "hdd" ];
        hdd = [ ];
      };
      partner = {
        fast = [ "0" ];
        system = [
          "0"
          "2"
        ];
        replaced = [
          true
          false
          true
        ];
      };
    };
  };

  testKeepsAnArrayClosedWithADiskMissing = {
    expr =
      let
        guard =
          serverMachine:
          serverMachine.config.systemd.services."systemd-cryptsetup@fast" or null;
        kept = guard partnered;
      in
      {
        script = script kept.preStart;
        inherit (kept) overrideStrategy requires restartIfChanged;
        alone = (guard alone).preStart == kept.preStart;
        btrfs = guard (server { });
      };
    expected = {
      script = script ''
        slots=(/sys/block/md_fast/md/rd*)
        read -r expected < /sys/block/md_fast/md/raid_disks
        if ((''${#slots[@]} != expected)); then
          echo "md_fast holds ''${#slots[@]} of its $expected disks: its data stay closed until the one that is out is back or replaced. monad-disks status names it. Then sudo systemctl start /persist/fast default.target opens them." >&2
          exit 1
        fi
      '';
      overrideStrategy = "asDropin";
      requires = [ ];
      restartIfChanged = false;
      alone = true;
      btrfs = null;
    };
  };

  testMakesTheLargeDataOnTheSlowerDisks = {
    expr =
      let
        inherit (partnered.config) disko fileSystems monad;
        data = name: disko.devices.disk.${name}.content.partitions.data.content;
        unlock =
          partnered.config.systemd.services.unlock-large-2.serviceConfig.ExecStart;
        content =
          serverMachine: name:
          serverMachine.config.disko.devices.disk.${name}.content.partitions.data.content.content;
        three = server {
          disks = [
            (nvme "a")
            (nvme "b")
            (nvme "c")
          ];
        };
        grown = server {
          disks = [
            (nvme "a")
            (hdd "large" "b")
            (hdd "large" "c")
            (hdd "none" "d")
            (hdd "large" "e")
          ];
          partner = "/dev/disk/by-id/ata-b";
          partnerSize = 2600;
          fastStack = "md";
        };
      in
      {
        inherit (monad.disks) data;
        without = (server { }).config.monad.disks.data;
        first = (data "disk-1").content;
        carrier = (data "disk-2").content.extraArgs;
        copies =
          map (extraArgs: lib.last (lib.splitString "-m " (toString extraArgs)))
            [
              (content tiered "disk-4").extraArgs
              (content three "disk-2").extraArgs
            ];
        hooks = lib.mapAttrs (_: script) {
          key = lib.elemAt (lib.splitString "\n" (data "disk-2").preCreateHook) 1;
          installed = (data "disk-2").content.postMountHook;
          inherit unlock;
        };
        keys =
          map (name: { inherit (data name) enrollRecovery additionalKeyFiles settings; })
            [
              "disk-1"
              "disk-2"
            ];
        mount = { inherit (fileSystems."/persist/large") device options; };
        grown = grown.config.fileSystems."/persist/large".device;
      };
    expected = {
      data = {
        fast = "/persist/fast";
        large = "/persist/large";
      };
      without.fast = "/persist/fast";
      first = null;
      carrier = [
        "--csum"
        "xxhash"
        "-L"
        "large"
        "-d"
        "raid1"
        "-m"
        "raid1"
        "/dev/mapper/large-2"
      ];
      copies = [
        "raid1c3 /dev/mapper/large-3 /dev/mapper/large-4"
        "raid1c3 /dev/mapper/fast-1 /dev/mapper/fast-2"
      ];
      hooks = lib.mapAttrs (_: script) {
        key = "[ -e /tmp/large.key ] || (umask 077 && dd if=/dev/urandom of=/tmp/large.key bs=64 count=1 status=none)";
        installed = "[ ! -e /tmp/large.key ] || install -D -m 0400 /tmp/large.key /mnt/persist/keys/large.key";
        unlock = "systemd-cryptsetup attach large-2 /dev/disk/by-id/ata-c-part3 /persist/keys/large.key luks,password-cache=yes";
      };
      keys = lib.replicate 2 {
        enrollRecovery = false;
        additionalKeyFiles = [ "/tmp/recovery" ];
        settings.keyFile = "/tmp/large.key";
      };
      grown = "/dev/mapper/large-1";
      mount = {
        device = "/dev/mapper/large-1";
        options = [
          "noatime"
          "autodefrag"
          "nosuid"
          "nodev"
          "nofail"
          "x-systemd.after=unlock-large-1.service"
          "x-systemd.after=unlock-large-2.service"
          "subvol=@large"
        ];
      };
    };
  };

  testWaitsForTheDataAsLongAsEveryDiskTakesToOpen = {
    expr =
      let
        waits =
          { archives, fastStack }:
          lib.genAttrs [ "fast" "large" ] (
            set:
            lib.filter (lib.hasPrefix "x-systemd.device-timeout=")
              (server {
                inherit fastStack;
                disks = [
                  (nvme "a")
                  (nvme "b")
                ]
                ++ lib.genList (index: hdd "large" "large-${toString index}") archives;
              }).config.fileSystems."/persist/${set}".options
          );
      in
      map waits [
        {
          archives = 4;
          fastStack = "btrfs";
        }
        {
          archives = 5;
          fastStack = "btrfs";
        }
        {
          archives = 10;
          fastStack = "btrfs";
        }
        {
          archives = 10;
          fastStack = "md";
        }
        {
          archives = 43;
          fastStack = "md";
        }
      ];
    expected = [
      {
        fast = [ ];
        large = [ ];
      }
      {
        fast = [ "x-systemd.device-timeout=105" ];
        large = [ "x-systemd.device-timeout=105" ];
      }
      {
        fast = [ "x-systemd.device-timeout=180" ];
        large = [ "x-systemd.device-timeout=180" ];
      }
      {
        fast = [ "x-systemd.device-timeout=180" ];
        large = [ "x-systemd.device-timeout=165" ];
      }
      {
        fast = [ "x-systemd.device-timeout=660" ];
        large = [ "x-systemd.device-timeout=660" ];
      }
    ];
  };

  testNamesInTheLayoutTheUnitThatUnlocksEachDisk = {
    expr = lib.mapAttrs (
      _: set: map (member: member.unlock or null) set.members
    ) (layoutOf tiered).sets;
    expected = {
      fast = [
        "unlock-fast-0.service"
        "unlock-fast-1.service"
      ];
      large = [
        "unlock-large-2.service"
        "unlock-large-3.service"
        "unlock-large-4.service"
      ];
      system = [
        null
        null
      ];
    };
  };

  testUnlocksEveryDiskOfABtrfsSet = {
    expr =
      map
        (
          serverMachine:
          let
            inherit (serverMachine.config) fileSystems systemd;
          in
          {
            units = lib.filter (lib.hasPrefix "unlock-") (lib.attrNames systemd.services);
            awaited =
              lib.concatMap
                (
                  mountPoint:
                  map (lib.removePrefix "x-systemd.after=") (
                    lib.filter (lib.hasPrefix "x-systemd.after=")
                      fileSystems.${mountPoint}.options or [ ]
                  )
                )
                [
                  "/persist/fast"
                  "/persist/large"
                ];
          }
        )
        [
          (server { })
          alone
          partnered
          tiered
        ];
    expected = [
      {
        units = [
          "unlock-fast-0"
          "unlock-fast-1"
        ];
        awaited = [
          "unlock-fast-0.service"
          "unlock-fast-1.service"
        ];
      }
      {
        units = [ ];
        awaited = [ ];
      }
      {
        units = [
          "unlock-large-1"
          "unlock-large-2"
        ];
        awaited = [
          "unlock-large-1.service"
          "unlock-large-2.service"
        ];
      }
      {
        units = [
          "unlock-fast-0"
          "unlock-fast-1"
          "unlock-large-2"
          "unlock-large-3"
          "unlock-large-4"
        ];
        awaited = [
          "unlock-fast-0.service"
          "unlock-fast-1.service"
          "unlock-large-2.service"
          "unlock-large-3.service"
          "unlock-large-4.service"
        ];
      }
    ];
  };

  testTakesTheKindOfASetFromItsOwnDisks = {
    expr =
      let
        inherit
          (server {
            disks = [
              (hdd "none" "a")
              (nvme "b")
            ];
            partner = "/dev/disk/by-id/ata-a";
            partnerSize = 2600;
            fastStack = "md";
          })
          config
          ;
        mixed = server {
          disks = [
            (nvme "a")
            (nvme "b")
            (hdd "large" "c" // { type = "ssd"; })
            (hdd "large" "d")
          ];
        };
        defragments =
          mountPoint: fileSystems:
          lib.elem "autodefrag" fileSystems.${mountPoint}.options;
      in
      {
        discards = lib.mapAttrs (
          _: array: array.content.settings.allowDiscards
        ) config.disko.devices.mdadm;
        partnerFirst = map (mountPoint: defragments mountPoint config.fileSystems) [
          "/"
          "/persist/fast"
        ];
        mixed = map (mountPoint: defragments mountPoint mixed.config.fileSystems) [
          "/persist/fast"
          "/persist/large"
        ];
        settings =
          map
            (
              name:
              mixed.config.disko.devices.disk.${name}.content.partitions.data.content.settings
            )
            [
              "disk-2"
              "disk-3"
            ];
      };
    expected = {
      discards = {
        fast = true;
        system = true;
      };
      partnerFirst = [
        false
        false
      ];
      mixed = [
        false
        true
      ];
      settings = [
        {
          allowDiscards = true;
          bypassWorkqueues = true;
          keyFile = "/tmp/large.key";
        }
        { keyFile = "/tmp/large.key"; }
      ];
    };
  };

  testMakesASetOnTheLastDiskThatDiskoOpens = {
    expr =
      let
        inherit
          ((server {
            disks =
              map nvme [
                "a"
                "b"
              ]
              ++ map (hdd "large") [
                "c"
                "d"
                "e"
                "f"
                "g"
                "h"
                "i"
                "j"
                "k"
              ];
          }).config.disko.devices
          )
          disk
          ;
      in
      lib.mapAttrs (_: content: content.extraArgs) (
        lib.filterAttrs (_: content: content != null) (
          lib.mapAttrs (_: held: held.content.partitions.data.content.content) disk
        )
      );
    expected =
      let
        made =
          set: metadata: legs:
          [
            "--csum"
            "xxhash"
            "-L"
            set
            "-d"
            "raid1"
            "-m"
            metadata
          ]
          ++ legs;
      in
      {
        disk-1 = made "fast" "raid1" [ "/dev/mapper/fast-1" ];
        disk-9 = made "large" "raid1c3" [
          "/dev/mapper/large-3"
          "/dev/mapper/large-4"
          "/dev/mapper/large-5"
          "/dev/mapper/large-6"
          "/dev/mapper/large-7"
          "/dev/mapper/large-8"
          "/dev/mapper/large-9"
          "/dev/mapper/large-10"
        ];
      };
  };
}
