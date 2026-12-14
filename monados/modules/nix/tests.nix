# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  lib,
  machine,
  ...
}:
{
  testKeepsEveryVersionInTheMenu = {
    expr =
      lib.hasInfix "--keep 5 "
        (machine { settings.boot.loader.grub.configurationLimit = lib.mkForce 5; })
        .config.programs.nh.clean.extraArgs;
    expected = true;
  };

  testRefusesAnotherBootLoader = {
    expr = evaluate { settings.boot.loader.grub.enable = lib.mkForce false; };
    expectedError.msg = "monad.nix keeps as many versions as the menu of GRUB shows: use GRUB";
  };

  testGivesTheRepositoryToThePerson = {
    expr =
      (machine { })
      .config.systemd.tmpfiles.settings.repository."/persist/monad".d.user;
    expected = "alice";
  };

  testNeedsTheUsers = {
    expr = evaluate { settings.monad.users.enable = lib.mkForce false; };
    expectedError.msg = "monad.nix gives the repository to the person who uses the machine: enable monad.users";
  };
}
