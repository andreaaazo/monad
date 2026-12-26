# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  cloudHost,
  evaluate,
  keyed,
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
        (machine { host = cloudHost { }; })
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

  vm =
    host:
    (machine {
      inherit host;
      person = keyed;
    }).config.system.build.vm;

  serverScript = (vm (serverHost { })).text;

  disksOf = (serverHost { }).role.server.disks;

  vmOf =
    changes:
    import ./vm-server.nix {
      inherit (machine { host = serverHost { disks = disksOf // changes; }; }) config;
      inherit lib;
      pkgs = { };
    };
in
{
  testRefusesTheRepositoryOfAPlaceholder = {
    expr = evaluate {
      settings.monad.nix.origin = lib.mkForce "example--owner/homelab";
    };
    expectedError.msg = "monad.nix.origin is example--owner/homelab, of a placeholder";
  };

  testLeavesItsRepositoryToAPlaceholder = {
    expr = evaluate {
      host = workstation { repository = "example--owner/homelab"; } // {
        placeholder = true;
      };
    };
    expected = "derivation";
  };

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

  testGivesTheCloudAloneTheDiskAndTheDriversOfAProvider = {
    expr =
      lib.mapAttrs
        (_: host: {
          onScsi = lib.hasInfix "-device scsi-hd,drive=main " (vm host).text;
          qemuDrivers = lib.elem "virtio_balloon" (vm host)
          .guest.config.boot.initrd.kernelModules;
        })
        {
          cloud = cloudHost { };
          server = serverHost { };
          workstation = workstation { };
        };
    expected =
      let
        home = {
          onScsi = false;
          qemuDrivers = true;
        };
      in
      {
        cloud = {
          onScsi = true;
          qemuDrivers = false;
        };
        server = home;
        workstation = home;
      };
  };

  testTriesEachHostWithItsMemoryAndItsLock = {
    expr =
      lib.mapAttrs
        (
          _: host:
          let
            built = machine {
              inherit host;
              person = keyed;
              settings = { pkgs, ... }: { system.build.vm = lib.mkForce pkgs.hello; };
            };
            test = import ./vm-test/machines.nix {
              inherit lib;
              host = built;
              hostPkgs = built.pkgs;
            };
          in
          lib.filter (part: lib.hasInfix part test.testScript) [
            "/hello -m 2048\""
            "asks=True"
          ]
        )
        {
          cloud = cloudHost { };
          server = serverHost { };
          workstation = workstation { };
        };
    expected = {
      cloud = [
        "/hello -m 2048\""
        "asks=True"
      ];
      server = [ ];
      workstation = [ "asks=True" ];
    };
  };

  testStartsTheVmOfAServerWithItsStickAndItsKey = {
    expr = lib.filter (part: lib.hasInfix part serverScript) [
      "file=disk-0.qcow2"
      "file=disk-1.qcow2"
      "file=stick.qcow2"
      "--post-format-files \"$state/ssh_host_key\" /persist/keys/ssh_host_ed25519_key"
      "-f ssh_host_key"
      "'Password of alice: disko'"
    ];
    expected = [
      "file=disk-0.qcow2"
      "file=disk-1.qcow2"
      "file=stick.qcow2"
      "--post-format-files \"$state/ssh_host_key\" /persist/keys/ssh_host_ed25519_key"
      "-f ssh_host_key"
      "'Password of alice: disko'"
    ];
  };

  testGivesTheDisksOfAServerTheirNamesInItsVm = {
    expr =
      let
        inherit (vmOf { }) boot disko;
      in
      {
        initrd = lib.hasInfix "KERNEL==\"vdb\", SYMLINK+=\"disk/by-id/nvme-b\"" boot.initrd.services.udev.rules;
        inherit (disko.devices.disk.stick.content.partitions.key) uuid;
      };
    expected = {
      initrd = true;
      uuid = disksOf.stick;
    };
  };

  testKeepsRoomInTheVmForThePartnerOfAServer = {
    expr =
      let
        vm = vmOf {
          disks = [
            {
              device = "/dev/disk/by-id/nvme-a";
              set = "fast";
              type = "nvme";
            }
            {
              device = "/dev/disk/by-id/ata-b";
              set = "none";
              type = "hdd";
            }
          ];
          fastStack = "md";
          partner = "/dev/disk/by-id/ata-b";
          partnerSize = 100000;
        };
        inherit (vm.monad.disks.server.content) partnerSize systemSize;
        rest =
          disk:
          1024 * lib.toInt (lib.removeSuffix "G" vm.disko.devices.disk.${disk}.imageSize)
          - 4096
          - systemSize;
      in
      {
        fits = partnerSize < rest "disk-1";
        holdsTheData = partnerSize >= rest "disk-0";
      };
    expected = {
      fits = true;
      holdsTheData = true;
    };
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
      {
        reads = true;
        withoutRule = [ ];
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
          stick = "/dev/vdd";
        };
        lost = [ ];
      }
      {
        added = [
          "KERNEL==\"vda\", SYMLINK+=\"disk/by-path/pci-0000:00:05.0-scsi-0:0:0:0\""
          "KERNEL==\"vda[0-9]*\", SYMLINK+=\"disk/by-path/pci-0000:00:05.0-scsi-0:0:0:0-part%n\""
        ];
        drives.main = "/dev/vda";
        lost = [ ];
      }
    ];
  };
}
