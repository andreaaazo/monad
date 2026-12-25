# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  machine,
  workstation,
  ...
}:
let
  inherit
    ((machine {
      host = workstation {
        disks.bulk = {
          device = "/dev/disk/by-id/ata-example";
          holds = [ "data" ];
          type = "hdd";
        };
      };
    }).config.system.build
    )
    vm
    ;
in
{
  testInstallsTheVmOnEveryDisk = {
    expr = lib.filter (disk: lib.hasInfix "file=${disk}.qcow2" vm.text) [
      "bulk"
      "main"
    ];
    expected = [
      "bulk"
      "main"
    ];
  };

  testOpensTheDisksOfTheVmByLabel = {
    expr = lib.concatMap (
      disk:
      lib.mapAttrsToList (_: partition: partition.device) disk.content.partitions
    ) (lib.attrValues vm.guest.config.disko.devices.disk);
    expected = map (label: "/dev/disk/by-partlabel/disk-${label}") [
      "bulk-bulk"
      "main-ESP"
      "main-system"
    ];
  };

  testGivesThePasswordToEveryAccountOfTheVm = {
    expr = lib.hasInfix " /persist/passwords/alice " vm.text;
    expected = true;
  };
}
