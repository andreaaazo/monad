# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  example,
  lib,
  machine,
  workstation,
  ...
}:
let
  inherit (lib.types) anything lazyAttrsOf nullOr;

  makesTheFileTypes =
    nixos:
    (machine { settings.xdg.mime.enable = lib.mkForce nixos; })
    .config.home-manager.users.alice.xdg.mime.enable;

  fixtureFile = toString ./tests.nix;

  fixture = {
    monad = {
      persistence = { };
      users = {
        enable = true;
        name = "alice";
      };
    };
    system.stateVersion = "26.11";
    xdg.mime.enable = true;
  };

  otherSlices =
    removeAttrs
      (lib.evalModules {
        modules = [
          ../.
          { _module.check = false; }
        ];
      }).options.monad
      [ "home" ];

  declare = lib.mapAttrs (_: _: lib.mkOption { type = anything; });

  setByTheHome =
    options:
    lib.attrNames (
      lib.filterAttrs (
        _: option: lib.any (file: file != fixtureFile) option.files
      ) options
    );

  setsAlone =
    enable:
    let
      inherit
        (lib.evalModules {
          modules = [
            ./.
            {
              _file = fixtureFile;
              options = declare (removeAttrs fixture [ "monad" ]) // {
                monad = declare otherSlices;
              };
              config = lib.mkMerge [
                fixture
                {
                  _module.freeformType = lazyAttrsOf (nullOr anything);
                  monad.home = { inherit enable; };
                }
              ];
            }
          ];
        })
        config
        options
        ;

      undeclared = lib.filterAttrs (_: setting: setting != null) (
        removeAttrs config (lib.attrNames options)
      );
    in
    {
      machine =
        lib.attrNames undeclared
        ++ setByTheHome (
          removeAttrs options [
            "_module"
            "monad"
          ]
        );
      monad = setByTheHome (removeAttrs options.monad [ "home" ]);
      persistence = lib.attrNames config.monad.persistence;
    };

  opposite = workstation {
    audio = "fast";
    battery = true;
    bluetooth = "fast";
    disks.bulk = {
      device = "/dev/disk/by-id/ata-example";
      holds = [ "data" ];
      type = "hdd";
    };
    hibernation = true;
    wifi = "fast";
  };

  setsAHomeFromOutside =
    host:
    let
      inherit ((machine { inherit host; }).options) home-manager;

      outside =
        folders:
        lib.filter (
          file: !lib.any (folder: lib.hasPrefix "${toString folder}/" file) folders
        );
    in
    outside [ ./. ] home-manager.users.files
    ++ outside [ ./. ../../flake-modules ] home-manager.sharedModules.files;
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

  testSetsNothingOfTheMachine = {
    expr = setsAlone true;
    expected = {
      machine = [
        "assertions"
        "home-manager"
      ];
      monad = [ "persistence" ];
      persistence = [ "users" ];
    };
  };

  testSetsNothingWhenOff = {
    expr = setsAlone false;
    expected = {
      machine = [ ];
      monad = [ ];
      persistence = [ ];
    };
  };

  testOnlyTheHomeSetsAHome = {
    expr = lib.concatMap setsAHomeFromOutside [
      example
      opposite
    ];
    expected = [ ];
  };
}
