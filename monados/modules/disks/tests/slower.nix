# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  alone,
  hdd,
  layoutOf,
  lib,
  nvme,
  partnered,
  script,
  server,
  tiered,
  ...
}:
{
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
        format = part: name: size: ''
          monad-disk-readable ${part}
          signature=$(head -c 7 ${part})
          if [ "$signature" = integrt ]; then
            [ -e /dev/mapper/${name} ] || integritysetup open ${part} ${name}
            mdadm --examine /dev/mapper/${name} > /dev/null || {
              echo "${part}: a format cut halfway, or blocks that do not read, so it was not formatted. If it may hold data, check its cable and its port, then try again. To give up all that every disk holds, destroy the layout and format it again." >&2
              exit 1
            }
          else
            integritysetup format --batch-mode ${size}--sector-size 4096 ${part} --progress-json --progress-frequency 30 > >(jq --raw-output --unbuffered '"\(.device): \(100 * (.device_bytes | tonumber) / (.device_size | tonumber) | floor)% written, \((.eta_ms | tonumber) / 60000 | ceil) minutes left"')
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
          ${format "/dev/disk/by-id/ata-b-part2" "integrity-system-1" ""}
          ${format "/dev/disk/by-id/ata-b-part4" "integrity-fast-1" ""}
        '';
        spare =
          format "/dev/disk/by-id/ata-d-part2" "integrity-system-3"
            "--journal-size 8M ";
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
            partner = {
              device = "/dev/disk/by-id/ata-b";
              size = 2600;
            };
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
              partner = {
                device = "/dev/disk/by-id/ata-b";
                size = 2600;
              };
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
          partner = {
            device = "/dev/disk/by-id/ata-b";
            size = 2600;
          };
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

  testTakesTheKindOfASetFromItsOwnDisks = {
    expr =
      let
        inherit
          (server {
            disks = [
              (hdd "none" "a")
              (nvme "b")
            ];
            partner = {
              device = "/dev/disk/by-id/ata-a";
              size = 2600;
            };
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
}
