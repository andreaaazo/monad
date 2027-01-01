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
let
  inherit (lib.trivial) release;

  nextRelease =
    let
      year = lib.versions.major release;
    in
    if lib.versions.minor release == "05" then
      "${year}.11"
    else
      "${toString (lib.toInt year + 1)}.05";

  refused = field: value: {
    expr = evaluate { settings.monad.host.${field} = lib.mkForce value; };
    expectedError.msg = "monad.host.${field}' is not of type";
  };
in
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

  testTakesTheMarkOfAPlaceholder = {
    expr = map (host: (machine { inherit host; }).config.monad.host.placeholder) [
      example
      (example // { placeholder = true; })
    ];
    expected = [
      false
      true
    ];
  };

  testRefusesANameInTheHostFile = {
    expr = evaluate {
      host = example // {
        name = "example";
      };
    };
    expectedError.msg = "monad.host.name' is defined multiple times";
  };

  testRefusesAnEmptyName = refused "name" "";

  testRefusesANameThatIsAPath = refused "name" "../x";

  testRefusesANameWithASpace = refused "name" "a b";

  testRefusesANameThatStartsWithAHyphen = refused "name" "-a";

  testRefusesANameThatEndsWithAHyphen = refused "name" "a-";

  testRefusesANameWithADot = refused "name" "a.b";

  testRefusesANameWithACapital = refused "name" "Vader";

  testRefusesANameOfSixtyFourLetters = refused "name" (
    lib.strings.replicate 64 "a"
  );

  testTakesTheShortestNameAndTheLongest =
    let
      names = [
        "a"
        "r2-${lib.strings.replicate 60 "a"}"
      ];
    in
    {
      expr = map (
        name:
        (machine { settings.monad.host.name = lib.mkForce name; })
        .config.networking.hostName
      ) names;
      expected = names;
    };

  testTakesTheNamesThatTheInstallerTakes = {
    expr =
      let
        inherit ((machine { }).options.monad.host.type.getSubOptions [ ]) name;
      in
      lib.hasInfix "`^${name.type.nestedTypes.elemType.functor.payload.pattern}$`" (
        lib.readFile ../../installer/program/internal/installation/installation.go
      );
    expected = true;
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
        stateVersion = nextRelease;
      };
    };
    expectedError.msg = "monad.host.stateVersion' is not of type `NixOS release not newer than the pinned nixpkgs";
  };

  testTakesTheStateVersionOfNixpkgs = {
    expr = evaluate {
      host = example // {
        stateVersion = release;
      };
    };
    expected = "derivation";
  };

  testRefusesAnEmptyStateVersion = refused "stateVersion" "";

  testRefusesAStateVersionThatIsNoRelease = refused "stateVersion" "foo";

  testRefusesAStateVersionOfAMonthWithNoRelease = refused "stateVersion" "26.04";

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

  testRefusesAReportWithItsSmbios = {
    expr = evaluate {
      settings.monad.host.facter = lib.mkForce (
        builtins.toFile "facter.json" (
          builtins.toJSON (
            lib.importJSON (machine { }).config.monad.host.facter // { smbios = { }; }
          )
        )
      );
    };
    expectedError.msg = "monad.host.facter tells this machine from another";
  };

  testWarnsOfAFieldNobodyJudged = {
    expr =
      (builtins.scopedImport {
        builtins = builtins // {
          warn = message: _: throw message;
        };
      } ./redact.nix { report = builtins.toJSON { owner = "alice"; }; }).public;
    expectedError.msg = "does not know them: owner. Judge each there";
  };

  testRedactsWhatTellsAMachineFromAnother = {
    expr = import ./redact.nix {
      report = builtins.toJSON {
        owner = "alice";
        smbios.chassis.oem = "Service tag";
        hardware = {
          camera = [
            {
              bus_type.name = "USB";
              device.name = "CN0ABCDE7248793F0123A01 Webcam";
              model = "CN0ABCDE7248793F0123A01 Webcam";
              sub_device.name = "CN0ABCDE7248793F0123A01 Webcam";
              sub_vendor = "CN0ABCDE7248793F0123A01";
              vendor = {
                hex = "0bda";
                name = "CN0ABCDE7248793F0123A01";
              };
            }
          ];
          disk = [
            {
              bus_type.name = "SCSI";
              model = "Backup of alice";
            }
            {
              bus_type.hex = "0099";
              model = "Backup of alice";
            }
            {
              bus_type.name = "IDE";
              model = "Backup of alice";
              sysfs_device_link = "/devices/pci0000:00/0000:00:14.0/usb1/1-2/1-2:1.0/host6";
            }
            (lib.genAttrs
              (lib.splitString " " "address card_regs controller_id fcp_lun fcp_lun_ok ldev_regs parent_udi path port_id port_id_ok rom_id swap udi usb_guid wwpn wwpn_ok")
              (_: 1)
            )
            {
              driver = "nvme";
              wwid = "eui.0011223344556677";
              serial = "S7KHNJ0X000000X";
              unix_device_name2 = "/dev/ng0n1";
              unix_device_names = [ "/dev/disk/by-label/alice" ];
            }
          ];
          joystick = [
            {
              device.name = "Gamepad of alice";
              model = "Gamepad of alice";
            }
            {
              model = "Gamepad of alice";
              vendor.name = "Gamepad of alice";
            }
          ];
          monitor = [
            {
              detail = {
                name = "123456789";
                vendor = "123456789";
                width_millimetres = 600;
              };
              device.name = "123456789";
            }
          ];
          network_interface = [
            {
              sysfs_id = "/class/net/enx0011223344ff";
              unix_device_names = [
                "enx0011223344ff"
                "wlx0011223344ff"
                "wwx0011223344ff"
                "eth0"
              ];
            }
          ];
        };
      };
    };
    expected = {
      public.hardware = {
        camera = [
          {
            bus_type.name = "USB";
            device = { };
            sub_device = { };
            vendor.hex = "0bda";
          }
        ];
        disk = [
          { bus_type.name = "SCSI"; }
          { bus_type.hex = "0099"; }
          {
            bus_type.name = "IDE";
            sysfs_device_link = "/devices/pci0000:00/0000:00:14.0/usb1/1-2/1-2:1.0/host6";
          }
          { }
          {
            driver = "nvme";
            unix_device_names = [ ];
          }
        ];
        joystick = [
          { device = { }; }
          { vendor = { }; }
        ];
        monitor = [
          {
            detail.width_millimetres = 600;
            device = { };
          }
        ];
        network_interface = [ { unix_device_names = [ "eth0" ]; } ];
      };
      unknown = [
        "owner"
        "wwid"
      ];
    };
  };

  testKeepsTheNameOfADeviceThatDoesNotWriteIt =
    let
      hardware.unknown = [
        {
          bus_type.name = "IDE";
          model = "Fast disk";
          slot = {
            bus = 2;
            number = 0;
          };
        }
        {
          bus_type.name = "NVME";
          model = "Faster disk";
        }
        {
          bus_type.name = "PCI";
          driver_info.Colors.all = 0;
          model = "Card";
        }
        {
          bus_type.name = "Virtio";
          model = "Card of a virtual machine";
        }
        { model = "Loopback"; }
      ];
    in
    {
      expr =
        (import ./redact.nix { report = builtins.toJSON { inherit hardware; }; })
        .public;
      expected = { inherit hardware; };
    };

  testJudgesEveryFieldThatNixosFacterWrites =
    let
      files = lib.filter (file: !lib.hasInfix "/smbios" file) (
        map toString (
          lib.filesystem.listFilesRecursive "${(machine { }).pkgs.nixos-facter.src}/pkg"
        )
      );

      namesIn =
        file:
        lib.concatLists (
          lib.filter lib.isList (
            builtins.split "json:\"([a-z][^\",]*)" (builtins.readFile file)
          )
        );

      written = lib.genAttrs (lib.concatMap namesIn files) (_: null);

      inherit (import ./redact.nix { report = builtins.toJSON written; }) unknown;
    in
    {
      expr =
        if unknown == [ ] then
          written ? serial
        else
          throw "Add to `public` of contracts/host/redact.nix, or to `private` when it tells one machine, disk or person from another: ${toString unknown}";
      expected = true;
    };
}
