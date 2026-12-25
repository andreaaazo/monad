# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  alice,
  evaluate,
  example,
  lib,
  machine,
  ...
}:
let
  laptop = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI${lib.strings.replicate 43 "A"}";

  roles = role: example // { inherit role; };

  server =
    (machine {
      host = roles { server.user = "alice"; };
      person = alice // {
        sshKeys = { inherit laptop; };
      };
    }).config.monad;
in
{
  testRefusesTwoRoles = {
    expr = evaluate { host = roles (example.role // { server = { }; }); };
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

  testMakesAServerOfOnePerson = {
    expr = {
      inherit (server)
        awake
        journal
        ssh
        users
        ;
      network = removeAttrs server.network [ "wifi" ];
      persistence = server.persistence.enable;
    };
    expected = {
      awake.enable = true;
      journal.enable = true;
      network = {
        enable = true;
        clients = "wired";
      };
      persistence = true;
      ssh = {
        enable = true;
        hostKey = "/persist/keys/ssh_host_ed25519_key";
        keys = { inherit laptop; };
      };
      users = {
        enable = true;
        name = "alice";
      };
    };
  };
}
