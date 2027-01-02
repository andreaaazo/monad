# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  alone,
  cloudHost,
  disks,
  evaluate,
  hdd,
  lib,
  machine,
  nvme,
  server,
  serverDisks,
  serverHost,
  serverWith,
  ...
}:
let
  refused = changes: (server changes).config.disko.devices;
in
{
  testRefusesTheNumberOfTheMakerOnAServer = {
    expr = refused {
      disks = [
        (nvme "eui.a")
        (nvme "b")
      ];
    };
    expectedError.msg = "device' is not of type `path of a whole disk";
  };

  testNeedsPersistenceOnAServer = {
    expr = evaluate {
      host = serverWith { };
      settings.monad = {
        persistence.enable = lib.mkForce false;
        ssh.enable = lib.mkForce false;
      };
    };
    expectedError.msg = "monad.disks empties / at every boot";
  };

  testRefusesBothLayouts = {
    expr = evaluate { settings.monad.disks.server = serverDisks { }; };
    expectedError.msg = "monad.disks.server and monad.disks.main are two layouts";
  };

  testSaysToDeleteTheAnswerThatTheListOfTheDisksGives = {
    expr = refused { alone = false; };
    expectedError.msg = "^In the disks of the server in host.nix, delete alone: their list says it.$";
  };

  testSaysToDeleteTheSizeOfACopyOutOfItsPartner = {
    expr = refused { partnerSize = null; };
    expectedError.msg = "^In the disks of the server in host.nix, delete partnerSize: partner holds it, as \\{ device = \"/dev/disk/by-id/…\"; size = <MiB>; }, or is null.$";
  };

  testSaysHowToWriteAPartner = {
    expr = refused { partner = "/dev/disk/by-id/ata-b"; };
    expectedError.msg = "^In the disks of the server in host.nix, write partner as \\{ device = \"/dev/disk/by-id/…\"; size = <MiB>; }: the disk, and the size of its copy.$";
  };

  testRefusesAKeyThatTheDisksNeverHad = {
    expr = refused { lonely = true; };
    expectedError.msg = "The option `monad.host.role.server.disks.lonely' does not exist";
  };

  testKeepsTheDataOfAServerOfOneDiskOnMd = {
    expr = refused { disks = [ (nvme "a") ]; };
    expectedError.msg = "monad.disks.server.fastStack is md on a server of one disk";
  };

  testNamesTheDiskWhoseNameIsOfAnotherKind = {
    expr = refused {
      disks = [
        (nvme "a")
        (nvme "b" // { type = "ssd"; })
      ];
    };
    expectedError.msg = "The type of /dev/disk/by-id/nvme-b is ssd in host.nix, and its name says that it is an NVMe disk: write nvme";
  };

  testReadsTheKindOfAnNvmeInItsName = {
    expr =
      let
        takes = built: (builtins.tryEval (builtins.deepSeq built true)).success;
        kinds = [
          "nvme"
          "ssd"
          "hdd"
        ];
        named =
          name:
          lib.genAttrs kinds (type: {
            device = "/dev/disk/by-id/${name}";
            inherit type;
          });
        onEach = built: name: lib.mapAttrs (_: disk: takes (built disk)) (named name);
        places = {
          ofAServer =
            disk:
            (server {
              disks = [ (disk // { set = "fast"; }) ];
              fastStack = "md";
            }).config.monad.disks.server.disks;
          main =
            disk:
            (machine {
              host = disks {
                main = disk // {
                  holds = [ ];
                };
              };
            }).config.monad.disks.main;
          bulk =
            disk:
            (machine {
              host = disks {
                bulk = disk // {
                  holds = [ "data" ];
                };
              };
            }).config.monad.disks.bulk;
        };
      in
      lib.mapAttrs (
        _: built: lib.genAttrs [ "nvme-tried" "ata-nvme-tried" ] (onEach built)
      ) places;
    expected =
      let
        each = {
          nvme-tried = {
            nvme = true;
            ssd = false;
            hdd = false;
          };
          ata-nvme-tried = {
            nvme = true;
            ssd = true;
            hdd = true;
          };
        };
      in
      {
        ofAServer = each;
        main = each;
        bulk = each;
      };
  };

  testRefusesASystemTooSmallToFormat = {
    expr = (server { systemSize = 511; }).config.monad.disks.server.systemSize;
    expectedError.msg = "systemSize' is not of type `integer of 512 or more'";
  };

  testTakesTheSmallestSystemThatFormats = {
    expr = (server { systemSize = 512; }).config.monad.disks.server.systemSize;
    expected = 512;
  };

  testRefusesADiskTwiceOnAServer = {
    expr =
      (server {
        disks = [
          (nvme "a")
          (nvme "a")
        ];
      }).config.disko.devices;
    expectedError.msg = "monad.disks.server lists a disk twice";
  };

  testRefusesKindsMixedInTheFastSet = {
    expr = refused {
      disks = [
        (nvme "a")
        (hdd "fast" "b")
      ];
    };
    expectedError.msg = "monad.disks.server mixes kinds of disk in its fast set \\(nvme, hdd\\)";
  };

  testRefusesAServerWithNoFastDisk = {
    expr = refused {
      disks = [
        (hdd "large" "a")
        (hdd "large" "b")
      ];
    };
    expectedError.msg = "monad.disks.server has no disk in its fast set";
  };

  testRefusesALargeSetOfOneDisk = {
    expr = refused {
      disks = [
        (nvme "a")
        (nvme "b")
        (hdd "large" "c")
      ];
    };
    expectedError.msg = "monad.disks.server has one disk in its large set";
  };

  testNamesThePartnerOfALoneFastDisk = {
    expr = refused {
      disks = [
        (nvme "a")
        (hdd "none" "b")
      ];
      fastStack = "md";
    };
    expectedError.msg = "monad.disks.server has one disk in its fast set: name the partner";
  };

  testRefusesAPartnerOfTwoFastDisks = {
    expr = refused {
      disks = [
        (nvme "a")
        (nvme "b")
        (hdd "none" "c")
      ];
      partner = {
        device = "/dev/disk/by-id/ata-c";
        size = 2600;
      };
      fastStack = "md";
    };
    expectedError.msg = "monad.disks.server.partner mirrors a lone disk of the fast set, which has 2";
  };

  testKeepsThePartnerAmongTheOtherDisks = {
    expr =
      map
        (
          { disks, partner }:
          (builtins.tryEval (
            builtins.deepSeq
              (server {
                inherit disks;
                partner = {
                  device = partner;
                  size = 2600;
                };
                fastStack = "md";
              }).config.monad.disks.server
              true
          )).success
        )
        [
          {
            disks = [
              (nvme "a")
              (hdd "none" "b")
            ];
            partner = "/dev/disk/by-id/ata-b";
          }
          {
            disks = [
              (hdd "fast" "a")
              (nvme "b" // { set = "none"; })
            ];
            partner = "/dev/disk/by-id/nvme-b";
          }
          {
            disks = [
              (nvme "a")
              (hdd "none" "b")
            ];
            partner = "/dev/disk/by-id/ata-c";
          }
          {
            disks = [
              (nvme "a")
              (hdd "none" "b")
            ];
            partner = "/dev/disk/by-id/nvme-a";
          }
          {
            disks = [
              (nvme "a")
              (nvme "b" // { set = "none"; })
            ];
            partner = "/dev/disk/by-id/nvme-b";
          }
        ];
    expected = [
      true
      true
      false
      false
      false
    ];
  };

  testStatesThePartnerWithItsSize = {
    expr =
      (server {
        disks = [
          (nvme "a")
          (hdd "none" "b")
        ];
        partner.device = "/dev/disk/by-id/ata-b";
        fastStack = "md";
      }).config.monad.disks.server.partner.size;
    expectedError.msg = "monad.host.role.server.disks.partner.size' was accessed but has no value defined";
  };

  testKeepsTheDataOfAPartnerOnMd = {
    expr = refused {
      disks = [
        (nvme "a")
        (hdd "none" "b")
      ];
      partner = {
        device = "/dev/disk/by-id/ata-b";
        size = 2600;
      };
    };
    expectedError.msg = "monad.disks.server.fastStack is md with a partner";
  };

  testStatesThePartnerOfAServer = {
    expr =
      (machine {
        host = serverHost { disks = removeAttrs (serverDisks { }) [ "partner" ]; };
      }).config.disko.devices;
    expectedError.msg = "monad.host.role.server.disks.partner' was accessed but has no value defined";
  };

  testNamesTheStartPartitionOfEachDisk = {
    expr = map (built: built.config.monad.disks.startPartitions) [
      (server {
        disks = [
          (hdd "none" "c")
          (nvme "a")
          (nvme "b")
        ];
      })
      alone
      (machine { host = cloudHost { }; })
    ];
    expected = [
      [
        "/boot/esp-0"
        "/boot/esp-1"
        "/boot/esp-2"
      ]
      [ "/boot/esp-0" ]
      [ "/boot" ]
    ];
  };

  testNamesItsProgramOnlyWithSetsOfDisks = {
    expr =
      map (built: lib.mapNullable baseNameOf built.config.monad.disks.program)
        [
          alone
          (machine { host = cloudHost { }; })
          (machine { })
        ];
    expected = [
      "monad-disks"
      null
      null
    ];
  };

  testRefusesAServerThatIsNotToldWhatStartsIt = {
    expr = (machine { }).config.monad.disks.startProgram;
    expectedError.msg = "monad.disks.startProgram' was accessed but has no value defined";
  };

  testRefusesOtherStartPartitionsOfAServer = {
    expr =
      (machine {
        host = serverWith { };
        settings.monad.disks.startPartitions = [ "/elsewhere" ];
      }).config.monad.disks.startPartitions;
    expectedError.msg = "monad.disks.startPartitions' is read-only";
  };
}
