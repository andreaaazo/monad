# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  lib,
  machine,
  ...
}:
let
  makesTheFileTypes =
    nixos:
    (machine { settings.xdg.mime.enable = lib.mkForce nixos; })
    .config.home-manager.users.alice.xdg.mime.enable;
in
{
  testNeedsTheUsers = {
    expr = evaluate { settings.monad.users.enable = lib.mkForce false; };
    expectedError.msg = "monad.home sets up the home";
  };

  testLeavesTheFileTypesToNixos = {
    expr = makesTheFileTypes true;
    expected = false;
  };

  testMakesTheFileTypesThatNixosDoesNot = {
    expr = makesTheFileTypes false;
    expected = true;
  };
}
