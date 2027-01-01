# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  bulk,
  devices,
  disks,
  evaluate,
  example,
  lib,
  machine,
  mounts,
  without,
  withoutThePerson,
  ...
}:
let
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
in
{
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
          "\"The PC Does Not Find Its Disk\" in https://github.com/andreaaazo/monad/blob/stable/monados/installer/README.md" |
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
        "X-mount.owner=1000"
        "X-mount.group=100"
        "subvol=@models"
      ];
      "/persist/vms" = [
        "noatime"
        "compress=zstd:1"
        "nosuid"
        "nodev"
        "X-mount.owner=1000"
        "X-mount.group=100"
        "subvol=@vms"
      ];
      "/persist/bulk/data" = [
        "noatime"
        "autodefrag"
        "nosuid"
        "nodev"
        "X-mount.owner=1000"
        "X-mount.group=100"
        "nofail"
        "x-systemd.after=systemd-cryptsetup@bulk.service"
        "subvol=@data"
      ];
    };
  };

  testLeavesTheDataFoldersToRootWithoutThePerson = {
    expr =
      (machine {
        host = disks { inherit bulk; };
        settings = withoutThePerson;
      }).config.fileSystems."/persist/bulk/data".options;
    expected = [
      "noatime"
      "autodefrag"
      "nosuid"
      "nodev"
      "nofail"
      "x-systemd.after=systemd-cryptsetup@bulk.service"
      "subvol=@data"
    ];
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
}
