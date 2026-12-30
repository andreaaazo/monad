# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  alone,
  cloudHost,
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

  testKeepsAloneForOneDisk = {
    expr = (server { alone = true; }).config.disko.devices;
    expectedError.msg = "monad.disks.server.alone is true for one disk, and the server lists 2";
  };

  testStatesThatOneDiskIsAlone = {
    expr = (server { disks = [ (nvme "a") ]; }).config.disko.devices;
    expectedError.msg = "monad.disks.server lists one disk: set alone to true";
  };

  testKeepsTheDataOfAServerAloneOnMd = {
    expr =
      (server {
        disks = [ (nvme "a") ];
        alone = true;
      }).config.disko.devices;
    expectedError.msg = "monad.disks.server.fastStack is md on a server alone";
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
      partner = "/dev/disk/by-id/ata-c";
      partnerSize = 2600;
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
                inherit disks partner;
                partnerSize = 2600;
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
    expr = refused {
      disks = [
        (nvme "a")
        (hdd "none" "b")
      ];
      partner = "/dev/disk/by-id/ata-b";
      fastStack = "md";
    };
    expectedError.msg = "monad.disks.server states partner and partnerSize together";
  };

  testRefusesTheSizeOfNoPartner = {
    expr = refused { partnerSize = 2600; };
    expectedError.msg = "monad.disks.server states partner and partnerSize together";
  };

  testKeepsTheDataOfAPartnerOnMd = {
    expr = refused {
      disks = [
        (nvme "a")
        (hdd "none" "b")
      ];
      partner = "/dev/disk/by-id/ata-b";
      partnerSize = 2600;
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

  testRefusesOtherStartPartitionsOfAServer = {
    expr =
      (machine {
        host = serverWith { };
        settings.monad.disks.startPartitions = [ "/elsewhere" ];
      }).config.monad.disks.startPartitions;
    expectedError.msg = "monad.disks.startPartitions' is read-only";
  };
}
