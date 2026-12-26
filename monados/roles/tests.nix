# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  example,
  keyed,
  lib,
  machine,
  serverHost,
  ...
}:
let
  roles = role: example // { inherit role; };

  settings = (serverHost { }).role.server;

  built =
    changes:
    (machine (
      {
        host = serverHost { };
        person = keyed;
      }
      // changes
    )).config;

  key = builtins.toFile "key.pub" "age1pq1server\n";

  server = built { settings.monad.host.recipient = lib.mkForce key; };

  disk = set: type: name: {
    device = "/dev/disk/by-id/${name}";
    inherit set type;
  };

  layouts = [
    {
      alone = true;
      disks = [ (disk "fast" "ssd" "a") ];
      fastStack = "md";
    }
    { }
    {
      disks = [
        (disk "fast" "nvme" "a")
        (disk "none" "hdd" "b")
      ];
      fastStack = "md";
      partner = "/dev/disk/by-id/b";
      partnerSize = 2048;
    }
    {
      disks = [
        (disk "fast" "nvme" "a")
        (disk "fast" "nvme" "b")
        (disk "large" "hdd" "c")
        (disk "large" "hdd" "d")
        (disk "none" "hdd" "e")
      ];
    }
  ];
in
{
  testRefusesTwoRoles = {
    expr = evaluate { host = roles (example.role // (serverHost { }).role); };
    expectedError.msg = "monad.host.role' is not of type";
  };

  testNamesAMissingSetting = {
    expr = evaluate {
      host = roles {
        workstation = removeAttrs example.role.workstation [ "battery" ];
      };
    };
    expectedError.msg = "monad.host.role.workstation.battery' was accessed but has no value defined";
  };

  testLetsAWorkstationAnswerAnywhere = {
    expr = (machine { }).config.monad.network.clients;
    expected = "anywhere";
  };

  testRefusesAServerThatNamesNoRepository = {
    expr = evaluate {
      host = serverHost { } // {
        role.server = removeAttrs settings [ "repository" ];
      };
      person = keyed;
    };
    expectedError.msg = "monad.host.role.server.repository' was accessed but has no value defined";
  };

  testMakesAWholeServerOfItsSettings = {
    expr = {
      inherit (server.monad.boot.server) menu partitions;
      inherit (server.monad.network) clients;
      inherit (server.monad.nix) origin;
      inherit (server.monad.ssh) keys;
      inherit (server.monad.secrets) recipient;
      inherit (server.monad.users) name;
      disks = server.monad.disks.server;
      rests = server.monad.power.server.enable;
      enabled = lib.attrNames (
        lib.filterAttrs (_: slice: slice.enable or false) server.monad
      );
    };
    expected = {
      inherit (settings) disks;
      clients = "wired";
      enabled = [
        "awake"
        "boot"
        "disks"
        "firmware"
        "journal"
        "memory"
        "network"
        "nix"
        "persistence"
        "secrets"
        "ssh"
        "users"
      ];
      keys = keyed.sshKeys;
      menu = 2;
      name = "alice";
      origin = "rossi/hosts";
      recipient = key;
      rests = true;
      partitions = [
        "/boot/esp-0"
        "/boot/esp-1"
      ];
    };
  };

  testMakesAServerOfAnyDisks = {
    expr = map (
      disks:
      let
        host = serverHost { disks = settings.disks // disks; };
      in
      {
        made = evaluate {
          inherit host;
          person = keyed;
        };
        starts = lib.length (built { inherit host; }).monad.boot.server.partitions;
      }
    ) layouts;
    expected =
      map
        (starts: {
          made = "derivation";
          inherit starts;
        })
        [
          1
          2
          2
          5
        ];
  };
}
