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
  script =
    (machine {
      host = workstation {
        disks.bulk = {
          device = "/dev/disk/by-id/ata-example";
          holds = [ "data" ];
          type = "hdd";
        };
      };
    }).config.system.build.vm.text;
in
{
  testInstallsTheVmOnEveryDisk = {
    expr = lib.filter (disk: lib.hasInfix "file=${disk}.qcow2" script) [
      "bulk"
      "main"
    ];
    expected = [
      "bulk"
      "main"
    ];
  };

  testGivesThePasswordToEveryAccountOfTheVm = {
    expr = lib.hasInfix " /persist/passwords/alice " script;
    expected = true;
  };
}
