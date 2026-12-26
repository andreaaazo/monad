# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  machine,
  serverHost,
  workstation,
  ...
}:
let
  twoDisks = machine {
    host = workstation {
      disks.bulk = {
        device = "/dev/disk/by-id/ata-example";
        holds = [ "data" ];
        type = "hdd";
      };
    };
  };

  script = twoDisks.config.system.build.vm.text;

  imageOf =
    host:
    let
      inherit (host.config.system.build.vm) guest;
      inherit (guest._module.args.diskoLib) testLib;
      inherit (testLib.prepareDiskoConfig guest.config testLib.devices) disko;
    in
    (guest.extendModules {
      modules = [ { disko.devices = lib.mkForce disko.devices; } ];
    }).config;

  server = machine {
    host = serverHost {
      disks = (serverHost { }).role.server.disks // {
        disks =
          map
            (name: {
              device = "/dev/disk/by-id/${name}";
              set = "fast";
              type = "nvme";
            })
            [
              "nvme-c"
              "nvme-a"
              "nvme-b"
            ];
      };
    };
  };

  hosts =
    map
      (host: {
        image = imageOf host;
        real = host.config;
      })
      [
        twoDisks
        server
      ];

  rulesOf = config: lib.splitString "\n" config.services.udev.extraRules;

  found =
    pattern: text:
    map lib.head (lib.filter lib.isList (builtins.split pattern text));

  namesRead =
    image:
    lib.unique (
      found "(/dev/disk/by-(id|partuuid|path)/[[:alnum:]]([[:alnum:]#+.:=@_-]*[[:alnum:]])?)" image.disko.devices._destroyFormatMount
    );

  namesGiven =
    image:
    map (name: "/dev/${name}") (
      found "SYMLINK[+]=\"([^\"]+)\"" image.services.udev.extraRules
    );

  ofItsRule =
    name:
    let
      partition = builtins.match "(.+-part)[0-9]+" name;
    in
    if partition == null then name else "${lib.head partition}%n";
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

  testNamesInTheVmEveryDiskItsFormatReads = {
    expr = map (
      { image, ... }:
      let
        read = namesRead image;
      in
      {
        reads = read != [ ];
        withoutRule = lib.subtractLists (namesGiven image) (map ofItsRule read);
      }
    ) hosts;
    expected = [
      {
        reads = true;
        withoutRule = [ ];
      }
      {
        reads = true;
        withoutRule = [ "/dev/disk/by-partuuid/5d4b1808-be76-774d-88af-03c4c3a41761" ];
      }
    ];
  };

  testNamesTheDisksOfTheVmInTheOrderOfItsDrives = {
    expr = map ({ image, real }: {
      added = lib.subtractLists (rulesOf real) (rulesOf image);
      drives = lib.mapAttrs (_: disk: disk.device) image.disko.devices.disk;
      lost = lib.subtractLists (rulesOf image) (rulesOf real);
    }) hosts;
    expected = [
      {
        added = [
          "KERNEL==\"vda\", SYMLINK+=\"disk/by-id/ata-example\""
          "KERNEL==\"vda[0-9]*\", SYMLINK+=\"disk/by-id/ata-example-part%n\""
          "KERNEL==\"vdb\", SYMLINK+=\"disk/by-id/nvme-example\""
          "KERNEL==\"vdb[0-9]*\", SYMLINK+=\"disk/by-id/nvme-example-part%n\""
        ];
        drives = {
          bulk = "/dev/vda";
          main = "/dev/vdb";
        };
        lost = [ ];
      }
      {
        added = [
          "KERNEL==\"vda\", SYMLINK+=\"disk/by-id/nvme-c\""
          "KERNEL==\"vda[0-9]*\", SYMLINK+=\"disk/by-id/nvme-c-part%n\""
          "KERNEL==\"vdb\", SYMLINK+=\"disk/by-id/nvme-a\""
          "KERNEL==\"vdb[0-9]*\", SYMLINK+=\"disk/by-id/nvme-a-part%n\""
          "KERNEL==\"vdc\", SYMLINK+=\"disk/by-id/nvme-b\""
          "KERNEL==\"vdc[0-9]*\", SYMLINK+=\"disk/by-id/nvme-b-part%n\""
        ];
        drives = {
          disk-0 = "/dev/vda";
          disk-1 = "/dev/vdb";
          disk-2 = "/dev/vdc";
        };
        lost = [ ];
      }
    ];
  };
}
