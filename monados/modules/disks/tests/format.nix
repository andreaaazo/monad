# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  alone,
  bulk,
  cloudHost,
  disks,
  hdd,
  lib,
  machine,
  nvme,
  partnered,
  script,
  server,
  stick,
  tiered,
  ...
}:
let
  firstColumn =
    text:
    map (line: lib.head (lib.splitString " " line)) (
      lib.splitString "\n" (lib.removeSuffix "\n" text)
    );
in
{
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
          "@home"
          "@monad"
          "@nix"
          "@persist"
          "@root"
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
        fast = partnered.config.disko.devices.mdadm.fast.content.preCreateHook;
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
        room = set: legs: ''
          if ! cryptsetup isLuks /dev/md/${set}; then
            array=/sys/class/block/$(basename "$(realpath /dev/md/${set})")/md
            held=$(cat "$array/component_size")
            size=$held
            for leg in ${legs}; do
              leg=$(basename "$(realpath "$leg")")
              fits=$((($(cat "/sys/class/block/$leg/size") - $(cat "$array/dev-$leg/offset")) / 2 - 65536))
              [ "$size" -le "$fits" ] || size=$fits
            done
            [ "$size" = "$held" ] || mdadm --grow /dev/md/${set} --size="$size"
          fi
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
            integritysetup format --batch-mode --journal-size 8M --sector-size 4096 /dev/disk/by-id/nvme-b-part2 --progress-json --progress-frequency 30 > >(jq --raw-output --unbuffered '"\(.device): \(100 * (.device_bytes | tonumber) / (.device_size | tonumber) | floor)% written, \((.eta_ms | tonumber) / 60000 | ceil) minutes left"')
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
          ${room "system" "/dev/mapper/integrity-system-0 /dev/mapper/integrity-system-1"}
          ${recovery}
        '';
        shown = ''
          if [ -z "''${MONAD_RECOVERY_KEPT+x}" ]; then
            (set +x && echo "Recovery passphrase of every disk of this server, kept apart from the stick: $(cat /tmp/recovery)")
            [ -n "''${IN_DISKO_TEST+x}" ] || read -r -p "Press Enter once the recovery passphrase is kept safe."
          fi
        '';
        fast = ''
          monad-disk-readable "$device"
          ${room "fast" "/dev/mapper/integrity-fast-0"}
          [ -e /tmp/fast.key ] || (umask 077 && dd if=/dev/urandom of=/tmp/fast.key bs=64 count=1 status=none)
          ${recovery}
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
      lib.mapAttrs
        (
          _: built:
          let
            inherit (built.config) fileSystems disko;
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
          }
        )
        {
          inherit alone partnered;
          cloud = machine { host = cloudHost { }; };
          pair = server { };
        };
    expected = lib.genAttrs [ "alone" "cloud" "pair" "partnered" ] (_: {
      options = false;
      chattr = false;
    });
  };

  testReadsWithNoQueueOfItsOwnOnlyOverAMirror = {
    expr =
      let
        queues =
          machine:
          let
            inherit (machine.config.disko) devices;
            encrypted =
              lib.mapAttrs (_: array: array.content) devices.mdadm
              // lib.mapAttrs (_: disk: disk.content.partitions.data.content) devices.disk;
          in
          lib.mapAttrs (_: luks: luks.extraOpenArgs) (
            lib.filterAttrs (_: content: content.type or null == "luks") encrypted
          );
      in
      {
        pair = queues (server { });
        alone = queues alone;
        partnered = { inherit (queues partnered) system fast; };
      };
    expected = {
      pair = {
        system = [ "--perf-no_read_workqueue" ];
        disk-0 = [ ];
        disk-1 = [ ];
      };
      alone = {
        system = [ "--perf-no_read_workqueue" ];
        fast = [ "--perf-no_read_workqueue" ];
      };
      partnered = {
        system = [ "--perf-no_read_workqueue" ];
        fast = [ "--perf-no_read_workqueue" ];
      };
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
        flags = lib.unique (
          map (array: { inherit (array) extraArgs metadata; }) arrays
        );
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
              ++ import ../cards.nix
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
          {
            extraArgs = [
              "--assume-clean"
              "--bitmap=internal"
            ];
            metadata = "default";
          }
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

  testGivesAWholeDiskToAPairOfOneKind = {
    expr =
      lib.mapAttrsToList (_: disk: disk.content.partitions.data.end)
        (server { fastStack = "md"; }).config.disko.devices.disk;
    expected = [
      "-0"
      "-0"
    ];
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
