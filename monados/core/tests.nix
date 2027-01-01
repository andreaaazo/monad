# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  cloudHost,
  inputs,
  keyed,
  lib,
  machine,
  onEachRole,
  serverHost,
  workstation,
  ...
}:
let
  twoDisks = workstation {
    disks.bulk = {
      device = "/dev/disk/by-id/ata-example";
      holds = [ "data" ];
      type = "hdd";
    };
  };

  script = (machine { host = twoDisks; }).config.system.build.vm.text;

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

  server = serverHost {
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

  onHosts =
    see:
    map
      (
        host:
        let
          built = machine { inherit host; };
        in
        see {
          image = imageOf built;
          real = built.config;
        }
      )
      [
        twoDisks
        server
        (cloudHost { })
      ];

  quick = {
    host = serverHost { };
    person = keyed;
    settings.disko.devices.mdadm.system.content =
      import ../modules/disks/vm-test/quick-keys.nix;
  };

  perl = inputs.nixpkgs.legacyPackages.x86_64-linux.perl.name;

  rulesOf = config: lib.splitString "\n" config.services.udev.extraRules;

  rulesFor = letter: serial: link: [
    "KERNEL==\"vd${letter}*\", ENV{ID_SERIAL}==\"\", ENV{ID_SERIAL}=\"${serial}\""
    "ENV{DEVTYPE}==\"disk\", ENV{ID_SERIAL}==\"${serial}\", SYMLINK+=\"${link}\""
    "ENV{DEVTYPE}==\"partition\", ENV{ID_SERIAL}==\"${serial}\", SYMLINK+=\"${link}-part%n\""
  ];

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

  vms =
    lib.mapAttrs
      (
        _: host:
        let
          inherit (vm host) guest text;
          read = {
            inherit text;
            drivers = guest.config.boot.initrd.kernelModules;
            install = toString guest.config.disko.imageBuilder.qemu;
            passwords = map (
              disk: disk.content.partitions.system.content.passwordFile or null
            ) (lib.attrValues guest.config.disko.devices.disk);
          };
        in
        lib.deepSeq read read
      )
      {
        cloud = cloudHost { };
        server = serverHost { };
        workstation = workstation { };
      };

  provided = vm: {
    qemuDrivers = lib.elem "virtio_balloon" vm.drivers;
    scsiDisks = found "-device scsi-hd,drive=([^ ]+) " vm.text;
  };

  disksOf = (serverHost { }).role.server.disks;

  vmOf =
    changes:
    import ./vm-server.nix {
      inherit (machine { host = serverHost { disks = disksOf // changes; }; }) config;
      inherit lib;
    };
in
{
  testFormatsADiskOnlyWithArgumentsThatKeepItsKeyStrong = {
    expr =
      lib.mapAttrs
        (
          _: content:
          (builtins.tryEval
            (machine {
              settings.disko.devices.disk.main.content.partitions.system.content =
                content
                // {
                  type = "luks";
                };
            }).config.disko.devices._create
          ).success
        )
        {
          crowded.extraFormatArgs = [ "-qvi 1" ];
          equals.extraFormatArgs = [ "--iter-time=1" ];
          grouped.extraFormatArgs = [ "-qi 1" ];
          hook.postCreateHook = "sed -i s/a/b/ file";
          joined.extraFormatArgs = [ "-i1" ];
          label.extraFormatArgs = [ "--label monad" ];
          long.extraFormatArgs = [ "--iter-time 1" ];
          pbkdf.extraFormatArgs = [ "--pbkdf pbkdf2" ];
          rounds.extraFormatArgs = [ "--pbkdf-force-iterations 1000" ];
        };
    expected = {
      crowded = false;
      equals = false;
      grouped = false;
      hook = true;
      joined = false;
      label = true;
      long = false;
      pbkdf = false;
      rounds = false;
    };
  };

  testRefusesPerlOnAServerAndNoNameThatHoldsItsLetters = {
    expr = onEachRole (
      config:
      lib.filter
        (
          name:
          lib.any (
            regex:
            builtins.match ".*${regex}" "/nix/store/${lib.strings.replicate 32 "0"}-${name}"
            != null
          ) config.system.forbiddenDependenciesRegexes
        )
        [
          "nixos-system-paperless-27.05"
          "paperless-ngx-2.20.3"
          "perl-5-authorized_keys"
          "perla-authorized_keys"
          perl
        ]
    );
    expected = {
      cloud = [ perl ];
      server = [ perl ];
      workstation = [ ];
    };
  };

  testBuildsNoMachineWithTheQuickKeysOfTheTests = {
    expr = (machine quick).config.system.build.toplevel.drvPath;
    expectedError.msg = "its key is quick to guess";
  };

  testLeavesAQuickKeyOnlyTheScriptsThatFormatNothing = {
    expr =
      let
        inherit (machine quick) config pkgs;
      in
      lib.attrNames (
        lib.filterAttrs (_: script: (builtins.tryEval script.drvPath).success) (
          config.disko.devices._scripts { inherit pkgs; }
        )
      );
    expected = [
      "destroy"
      "destroyNoDeps"
      "destroyScript"
      "destroyScriptNoDeps"
      "mount"
      "mountNoDeps"
      "mountScript"
      "mountScriptNoDeps"
      "unmount"
      "unmountNoDeps"
    ];
  };

  testReadsTheDisksWithoutTheScriptThatFormatsThem = {
    expr = lib.attrNames (machine quick).config.disko.devices.mdadm;
    expected = [ "system" ];
  };

  testInstallsTheVmOnEveryDiskAndGivesEachItsSerial = {
    expr =
      lib.filter
        (
          disk:
          lib.hasInfix "id=${disk},format=qcow2,file=${disk}.qcow2 -device virtio-blk-pci,drive=${disk},serial=${disk} " script
        )
        [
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

  testGivesTheCloudTheDiskAndTheDriversOfAProvider = {
    expr = provided vms.cloud;
    expected = {
      qemuDrivers = false;
      scsiDisks = [ "main" ];
    };
  };

  testGivesAServerNeitherTheDiskNorTheDriversOfAProvider = {
    expr = provided vms.server;
    expected = {
      qemuDrivers = true;
      scsiDisks = [ ];
    };
  };

  testGivesAWorkstationNeitherTheDiskNorTheDriversOfAProvider = {
    expr = provided vms.workstation;
    expected = {
      qemuDrivers = true;
      scsiDisks = [ ];
    };
  };

  testStartsAndInstallsNoVmByEmulation = {
    expr = lib.mapAttrs (
      _: vm: found "accel=([^ ]+) " "${vm.install} ${vm.text}"
    ) vms;
    expected = lib.mapAttrs (_: _: [
      "kvm"
      "kvm"
    ]) vms;
  };

  testSaysWhatTheTestOfAHostTypes =
    let
      steps = builtins.readFile ./vm-test/steps.py;
    in
    {
      expr =
        found "Password of alice: ([a-z]+)[.]" vms.cloud.text
        ++ found "Passphrase of the disk: ([a-z]+)'" vms.cloud.text;
      expected =
        found "\nTYPED = \"([a-z]+)\"\n" steps
        ++ map (lib.strings.replicate 8) (
          found "\nPASSPHRASE = \"([a-z]+)\" [*] 8\n" steps
        );
    };

  testInstallsTheVmAgainAfterAChangeAndKeepsNothingOfAStart =
    let
      steps = [
        "if [[ ! -f installed || $(<installed) != \"$installer\" ]]; then"
        "rm --force -- installed efivars.fd ./*.qcow2"
        "printf 'The install of example failed. Log: %s\\n' \"$state/install.log\" >&2"
        "printf '%s' \"$installer\" >installed"
        "-snapshot \\"
      ];
    in
    {
      expr = lib.filter (line: lib.elem line steps) (
        map lib.strings.trim (lib.splitString "\n" script)
      );
      expected = steps;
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

  testGivesTheFormatItsPassphraseInTheVmButOnAServerWithItsStick = {
    expr = lib.mapAttrs (_: vm: {
      given = found "--pre-format-files ([^ ]+ [^ ]+) " vm.text;
      told = found "'(Password of [^']*)'" vm.text;
      read = vm.passwords;
    }) { inherit (vms) cloud workstation; };
    expected = {
      cloud = {
        given = [
          "${
            (machine { host = cloudHost { }; }).pkgs.writeText "vm-passphrase"
              "bdfghijkbdfghijkbdfghijkbdfghijkbdfghijkbdfghijkbdfghijkbdfghijk"
          } /tmp/recovery"
        ];
        read = [ "/tmp/recovery" ];
        told = [
          "Password of alice: disko. Passphrase of the disk: bdfghijkbdfghijkbdfghijkbdfghijkbdfghijkbdfghijkbdfghijkbdfghijk"
        ];
      };
      workstation = {
        given = [
          "${(machine { }).pkgs.writeText "vm-passphrase" "disko"} /tmp/recovery"
        ];
        read = [ "/tmp/recovery" ];
        told = [ "Password of the disks, alice: disko" ];
      };
    };
  };

  testStartsTheVmOfAServerWithItsStickAndItsKey = {
    expr = lib.filter (part: lib.hasInfix part vms.server.text) [
      "drive=disk-0,serial=disk-0"
      "drive=disk-1,serial=disk-1"
      "drive=stick,serial=stick"
      "--post-format-files \"$state/ssh_host_key\" /persist/keys/ssh_host_ed25519_key"
      "-f ssh_host_key"
      "'Password of alice: disko'"
    ];
    expected = [
      "drive=disk-0,serial=disk-0"
      "drive=disk-1,serial=disk-1"
      "drive=stick,serial=stick"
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
        initrd = lib.splitString "\n" boot.initrd.services.udev.rules;
        inherit (disko.devices.disk.stick.content.partitions.key) uuid;
      };
    expected = {
      initrd =
        rulesFor "a" "disk-0" "disk/by-id/nvme-a"
        ++ rulesFor "b" "disk-1" "disk/by-id/nvme-b"
        ++ [ "" ];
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
          partner = {
            device = "/dev/disk/by-id/ata-b";
            size = 100000;
          };
        };
        inherit (vm.monad.disks.server.content) partner systemSize;
        rest =
          disk:
          1024 * lib.toInt (lib.removeSuffix "G" vm.disko.devices.disk.${disk}.imageSize)
          - 4096
          - systemSize;
      in
      {
        inherit (partner) device;
        fits = partner.size < rest "disk-1";
        holdsTheData = partner.size >= rest "disk-0";
      };
    expected = {
      device = "/dev/disk/by-id/ata-b";
      fits = true;
      holdsTheData = true;
    };
  };

  testNamesInTheVmEveryDiskItsFormatReads = {
    expr = onHosts (
      { image, ... }:
      let
        read = namesRead image;
      in
      {
        reads = read != [ ];
        withoutRule = lib.subtractLists (namesGiven image) (map ofItsRule read);
      }
    );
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

  testNamesTheDisksOfAWorkstationInTheInitrdOfItsVm = {
    expr =
      lib.subtractLists
        (lib.splitString "\n"
          (machine { host = twoDisks; })
          .config.system.build.vm.guest.config.boot.initrd.services.udev.rules
        )
        (
          rulesFor "a" "bulk" "disk/by-id/ata-example"
          ++ rulesFor "b" "main" "disk/by-id/nvme-example"
        );
    expected = [ ];
  };

  testNamesTheDisksOfTheVmByTheSerialOfItsDrives = {
    expr = onHosts (
      { image, real }: {
        added = lib.subtractLists (rulesOf real) (rulesOf image);
        drives = lib.mapAttrs (_: disk: disk.device) image.disko.devices.disk;
        lost = lib.subtractLists (rulesOf image) (rulesOf real);
      }
    );
    expected = [
      {
        added =
          rulesFor "a" "bulk" "disk/by-id/ata-example"
          ++ rulesFor "b" "main" "disk/by-id/nvme-example";
        drives = {
          bulk = "/dev/vda";
          main = "/dev/vdb";
        };
        lost = [ ];
      }
      {
        added =
          rulesFor "a" "disk-0" "disk/by-id/nvme-c"
          ++ rulesFor "b" "disk-1" "disk/by-id/nvme-a"
          ++ rulesFor "c" "disk-2" "disk/by-id/nvme-b";
        drives = {
          disk-0 = "/dev/vda";
          disk-1 = "/dev/vdb";
          disk-2 = "/dev/vdc";
          stick = "/dev/vdd";
        };
        lost = [ ];
      }
      {
        added = rulesFor "a" "main" "disk/by-path/pci-0000:00:05.0-scsi-0:0:0:0";
        drives.main = "/dev/vda";
        lost = [ ];
      }
    ];
  };
}
