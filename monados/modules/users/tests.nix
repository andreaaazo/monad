# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  alice,
  evaluate,
  lib,
  machine,
  workstation,
  ...
}:
let
  named =
    user:
    evaluate {
      host = workstation { inherit user; };
      settings.monad.people.${user} = alice;
    };
in
{
  testAcceptsANameOf31Characters = {
    expr = named (lib.strings.replicate 31 "a");
    expected = "derivation";
  };

  testRefusesANameOf32Characters = {
    expr = named (lib.strings.replicate 32 "a");
    expectedError.msg = "monad.host.role.workstation.user' is not of type";
  };

  testRefusesACapitalLetter = {
    expr = named "Alice";
    expectedError.msg = "monad.host.role.workstation.user' is not of type";
  };

  testChecksThePasswordOfThePersonBeforeASwitch = {
    expr =
      (machine {
        host = workstation { user = "bob"; };
        settings.monad.people.bob = alice;
      }).config.system.preSwitchChecks.users;
    expected = import ./password.nix {
      file = "/persist/passwords/bob";
      name = "bob";
      inherit lib;
    };
  };

  testNeedsPersistence = {
    expr = evaluate { settings.monad.persistence.enable = lib.mkForce false; };
    expectedError.msg = "monad.users reads the password hash under monad.persistence.root";
  };
}
