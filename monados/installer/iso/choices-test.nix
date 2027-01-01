# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  alice,
  cloudHost,
  example,
  inputs,
  isoOf,
  lib,
  machine,
  offline,
  serverHost,
  workstation,
  ...
}:
let
  inherit (machine { }) options pkgs;

  word = "feedface";

  fileOf = name: value: builtins.toFile name (lib.generators.toPretty { } value);

  hosts = {
    cloud = cloudHost { } // {
      timeZone = "America/New_York";
      user = "bob";
    };
    first = workstation {
      disks.main.device = "/dev/disk/by-id/nvme-${word}-first";
    };
    gone = workstation { desktop = "gone"; };
    invented = example // {
      placeholder = true;
      timeZone = "Asia/Tokyo";
    };
    laptop = workstation { battery = true; };
    second = workstation {
      disks.main.device = "/dev/disk/by-id/nvme-${word}-second";
      hibernation = true;
    };
    server =
      let
        inherit ((serverHost { }).role.server) disks;
      in
      serverHost {
        disks = disks // {
          disks = map (disk: disk // { device = "${disk.device}-${word}"; }) disks.disks;
          stick = "${word}-0000-4000-8000-000000000000";
        };
      }
      // {
        timeZone = "UTC";
        user = "bob";
      };
  };

  folder = import ../vm-test/folder.nix { inherit pkgs; } (
    lib.genAttrs' [ "alice" "bob" ] (
      name:
      lib.nameValuePair "people/${name}/person.nix" (
        fileOf "person.nix" (
          alice
          // {
            sshKeys.laptop = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI${lib.strings.replicate 35 "A"}${word}";
          }
        )
      )
    )
    // lib.concatMapAttrs (name: host: {
      "hosts/${word}-${name}/facter.json" = builtins.toFile "facter.json" (
        builtins.toJSON {
          hardware.disk = [ { serial = word; } ];
          system = "x86_64-linux";
          version = 1;
        }
      );
      "hosts/${word}-${name}/host.nix" = fileOf "host.nix" host;
      "hosts/${word}-${name}/key.pub" = builtins.toFile "key.pub" "age1pq1${word}\n";
    }) hosts
  );

  inherit
    (import ../../flake-modules/hosts.nix {
      inherit inputs lib offline;
      config = {
        flake = inputs.self;
        systems = [ "x86_64-linux" ];
      };
      copyOf = _: null;
      inMemory = null;
      isoOf = given: { config.system.build.image = (isoOf given).config; };
      secretsOf = _: {
        command = null;
        plan = null;
        warnOfStrangers = lib.id;
      };
    })
    flake
    ;

  written =
    iso:
    (flake.lib.machines folder)
    .packages.x86_64-linux.${iso}.environment.etc."installer.json".text;

  read =
    iso: builtins.fromJSON (builtins.unsafeDiscardStringContext (written iso));

  pathsOf =
    path: field:
    if field ? fields then
      lib.concatLists (
        lib.mapAttrsToList (name: pathsOf (path ++ [ name ])) field.fields
      )
    else
      [ (lib.concatStringsSep "." path) ];

  offered = [
    "role.workstation.audio"
    "role.workstation.bluetooth"
    "role.workstation.desktop"
    "role.workstation.keyboard.layout"
    "role.workstation.wifi"
    "timeZone"
  ];

  notOffered = [
    "role.cloud.disk"
    "role.server.disks.disks"
    "role.server.disks.fastStack"
    "role.server.disks.partner.device"
    "role.server.disks.partner.size"
    "role.server.disks.stick"
    "role.server.disks.systemSize"
    "role.workstation.battery"
    "role.workstation.disks.bulk.device"
    "role.workstation.disks.bulk.holds"
    "role.workstation.disks.bulk.type"
    "role.workstation.disks.main.device"
    "role.workstation.disks.main.holds"
    "role.workstation.disks.main.type"
    "role.workstation.hibernation"
    "stateVersion"
    "user"
  ];
in
{
  testTheIsoTellsWhatTheMachinesOfTheFolderChoseAndNothingThatNamesThem = {
    expr = {
      inherit (read "iso") choices;
      named = lib.hasInfix word (written "iso");
      others = (read "iso-${word}-first").choices == (read "iso").choices;
    };
    expected =
      let
        answers = {
          "role.workstation.audio" = "saving";
          "role.workstation.bluetooth" = "saving";
          "role.workstation.desktop" = "hyprland";
          "role.workstation.keyboard.layout" = "us";
          "role.workstation.wifi" = "saving";
          timeZone = "Europe/Zurich";
        };
      in
      {
        choices = {
          alice = [
            {
              inherit answers;
              battery = false;
            }
            {
              inherit answers;
              battery = true;
            }
          ];
          bob = [
            {
              answers.timeZone = "America/New_York";
              battery = false;
            }
            {
              answers.timeZone = "UTC";
              battery = false;
            }
          ];
        };
        named = false;
        others = true;
      };
  };

  testOffersWhatChangesWithNoReinstallAndAsksTheRest = {
    expr = {
      asked = pathsOf [ ] (
        import ../program/schema.nix { inherit lib; } options.monad.host.type
      );
      offered = lib.attrNames (lib.head (read "iso").choices.alice).answers;
    };
    expected = {
      asked = lib.sort lib.lessThan (offered ++ notOffered);
      inherit offered;
    };
  };
}
