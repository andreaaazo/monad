# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  lib,
  machine,
  workstation,
  ...
}:
{
  testTypesOnTheConsoleInTheLayoutOfTheHost = {
    expr =
      let
        inherit
          ((machine { host = workstation { keyboard.layout = "ch"; }; }).config.console)
          keyMap
          ;
      in
      lib.match ".* -layout '([^']*)' .*" (keyMap.buildCommand or keyMap);
    expected = [ "ch" ];
  };

  testRefusesALayoutThatCannotBeAName = {
    expr = evaluate { host = workstation { keyboard.layout = "ch-de"; }; };
    expectedError.msg = "monad.host.role.workstation.keyboard.layout' is not of type";
  };
}
