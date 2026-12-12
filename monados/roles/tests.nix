# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ evaluate, example, ... }:
let
  roles = role: example // { inherit role; };
in
{
  testRefusesTwoRoles = {
    expr = evaluate { host = roles (example.role // { server = { }; }); };
    expectedError.msg = "monad.host.role' is not of type";
  };

  testRefusesNoRole = {
    expr = evaluate { host = roles { }; };
    expectedError.msg = "monad.host.role' is not of type";
  };

  testRefusesAnUnknownRole = {
    expr = evaluate { host = roles { laptop = { }; }; };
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
}
