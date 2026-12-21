# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  example,
  lib,
  machine,
  ...
}:
{
  testExampleEvaluates = {
    expr = evaluate { };
    expected = "derivation";
  };

  testRefusesAnUnknownField = {
    expr = evaluate {
      host = example // {
        desktop = "gnome";
      };
    };
    expectedError.msg = "The option `monad.host.desktop' does not exist";
  };

  testRefusesANameInTheHostFile = {
    expr = evaluate {
      host = example // {
        name = "example";
      };
    };
    expectedError.msg = "monad.host.name' is defined multiple times";
  };

  testNeedsEveryHostToSayItsKey = {
    expr =
      (lib.evalModules {
        modules = [
          {
            options.recipient = lib.mkOption {
              type = ((machine { }).options.monad.host.type.getSubOptions [ ]).recipient.type;
            };
          }
        ];
      }).config.recipient;
    expectedError.msg = "The option `recipient' was accessed but has no value defined";
  };

  testRefusesAKeyInTheHostFile = {
    expr = evaluate {
      host = example // {
        recipient = null;
      };
    };
    expectedError.msg = "monad.host.recipient' is defined multiple times";
  };

  testRefusesAStateVersionNewerThanNixpkgs = {
    expr = evaluate {
      host = example // {
        stateVersion = "99.11";
      };
    };
    expectedError.msg = "monad.host.stateVersion' is not of type `NixOS release not newer than the pinned nixpkgs";
  };

  testRefusesATimeZoneWithoutItsArea = {
    expr = evaluate {
      host = example // {
        timeZone = "Zurich";
      };
    };
    expectedError.msg = "monad.host.timeZone' is not of type";
  };

  testRefusesAReportWithASerial = {
    expr = evaluate { hardware.disk = [ { serial = "S7KHNJ0X000000X"; } ]; };
    expectedError.msg = "monad.host.facter tells this machine from another";
  };

  testRedactsWhatTellsAMachineFromAnother = {
    expr = import ./redact.nix {
      report = builtins.toJSON {
        smbios.chassis.oem = "Service tag";
        hardware = {
          disk = [
            {
              driver = "nvme";
              serial = "S7KHNJ0X000000X";
              unix_device_name2 = "/dev/ng0n1";
              unix_device_names = [ "/dev/disk/by-label/alice" ];
            }
          ];
          network_interface = [
            {
              sysfs_id = "/class/net/enx0011223344ff";
              unix_device_names = [
                "enx0011223344ff"
                "eth0"
              ];
            }
          ];
        };
      };
    };
    expected.hardware = {
      disk = [
        {
          driver = "nvme";
          unix_device_names = [ ];
        }
      ];
      network_interface = [ { unix_device_names = [ "eth0" ]; } ];
    };
  };
}
