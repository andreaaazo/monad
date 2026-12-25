# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  alice,
  evaluate,
  lib,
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

  testNeedsPersistence = {
    expr = evaluate { settings.monad.persistence.enable = lib.mkForce false; };
    expectedError.msg = "monad.users reads the password hash under monad.persistence.root";
  };
}
