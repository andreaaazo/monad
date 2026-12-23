# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  lib,
  machine,
  withoutThePerson,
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
    expr = {
      inherit
        ((machine { settings.monad.home.enable = lib.mkForce false; })
          .config.systemd.tmpfiles.settings.repository."/persist/monad".d
        )
        group
        mode
        user
        ;
    };
    expected = {
      group = "users";
      mode = "0700";
      user = "alice";
    };
  };

  testLeavesTheRepositoryToRootWithoutThePerson = {
    expr =
      let
        inherit (machine { settings = withoutThePerson; }) config;
      in
      {
        cleans = config.programs.nh.clean.enable;
        mayUseNix = config.nix.settings.allowed-users;
        repository = config.systemd.tmpfiles.settings.repository or { };
        system = config.system.build.toplevel.type;
        updatesFrom = config.programs.nh.flake;
      };
    expected = {
      cleans = true;
      mayUseNix = [ "@wheel" ];
      repository = { };
      system = "derivation";
      updatesFrom = "github:andreaaazo/monad/stable?dir=monados";
    };
  };
}
