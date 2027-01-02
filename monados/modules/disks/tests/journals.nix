# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  hdd,
  layoutOf,
  lib,
  server,
  ...
}:
let
  disk =
    type: set: serial:
    hdd set serial // { inherit type; };

  fastOn =
    types:
    server {
      disks = lib.imap0 (n: type: disk type "fast" "fast-${toString n}") types;
      fastStack = "md";
    };

  besides =
    type: partner:
    server {
      disks = [
        (disk type "fast" "fast-0")
        (disk partner "none" "partner")
        (disk "hdd" "none" "spare")
      ];
      partner = {
        device = "/dev/disk/by-id/ata-partner";
        size = 2600;
      };
      fastStack = "md";
    };

  journals =
    held:
    map (command: if lib.hasInfix " --journal-size 8M " command then 8 else null) (
      lib.filter (lib.hasPrefix "integritysetup format ") held.format
    );

  read = built: {
    journals = map journals (layoutOf built).disks;
    queue =
      built.config.disko.devices.mdadm.system.content.extraOpenArgs
      != [ "--perf-no_read_workqueue" ];
  };

  eight = [
    8
    8
  ];

  ofTheKernel = [
    null
    null
  ];

  spare = [ 8 ];
in
{
  testKeepsTheJournalOfTheKernelOnASlowDiskInUse = {
    expr = lib.mapAttrs (_: read) {
      nvme = fastOn [ "nvme" ];
      ssd = fastOn [ "ssd" ];
      hdd = fastOn [ "hdd" ];
      nvmes = fastOn (lib.replicate 2 "nvme");
      ssds = fastOn (lib.replicate 2 "ssd");
      hdds = fastOn (lib.replicate 2 "hdd");
      nvmeBesideHdd = besides "nvme" "hdd";
      hddBesideNvme = besides "hdd" "nvme";
      nvmeBesideSsd = besides "nvme" "ssd";
      ssdBesideHdd = besides "ssd" "hdd";
    };
    expected = {
      nvme = {
        journals = [ eight ];
        queue = false;
      };
      ssd = {
        journals = [ ofTheKernel ];
        queue = true;
      };
      hdd = {
        journals = [ ofTheKernel ];
        queue = true;
      };
      nvmes = {
        journals = lib.replicate 2 eight;
        queue = false;
      };
      ssds = {
        journals = lib.replicate 2 ofTheKernel;
        queue = true;
      };
      hdds = {
        journals = lib.replicate 2 ofTheKernel;
        queue = true;
      };
      nvmeBesideHdd = {
        journals = [
          eight
          ofTheKernel
          spare
        ];
        queue = false;
      };
      hddBesideNvme = {
        journals = [
          ofTheKernel
          eight
          spare
        ];
        queue = false;
      };
      nvmeBesideSsd = {
        journals = [
          eight
          ofTheKernel
          spare
        ];
        queue = false;
      };
      ssdBesideHdd = {
        journals = [
          ofTheKernel
          ofTheKernel
          spare
        ];
        queue = true;
      };
    };
  };
}
