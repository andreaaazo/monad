# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  alone,
  hdd,
  lib,
  nvme,
  partnered,
  script,
  server,
  stick,
  tiered,
  ...
}:
{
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
          script = import ../arrays.nix {
            inherit
              disks
              fast
              lib
              system
              ;
            behind = "/run/monad-disks-behind";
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
}
