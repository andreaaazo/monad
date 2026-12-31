# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  example,
  lib,
  machine,
  ...
}:
let
  withBob = bob: evaluate { settings.monad.people = { inherit bob; }; };

  shipped = lib.mapAttrs (name: _: import ../../people/${name}/person.nix) (
    builtins.readDir ../../people
  );

  others = lib.genAttrs [ "aaron" "zoe" ] (name: {
    git = {
      author = name;
      email = "${name}@example.org";
    };
    keyboards.${name} = "de";
  });

  named =
    user:
    let
      inherit
        ((machine {
          host = example // {
            inherit user;
          };
          settings.monad.people = others;
        }).config.monad
        )
        home
        users
        ;
    in
    {
      inherit (home) git keyboards;
      inherit (users) name;
    };
in
{
  testMarksEachPersonWhoseKeyIsInvented = {
    expr = lib.attrNames (
      lib.filterAttrs (_: person: person.sshKeys ? placeholder) shipped
    );
    expected = lib.attrNames (
      lib.filterAttrs (_: person: person.placeholder or false) shipped
    );
  };

  testRefusesAHostWhosePersonHasNoFolder = {
    expr = evaluate {
      host = example // {
        user = "alic";
      };
    };
    expectedError.msg = "monad.host.user' is not of type .name of a folder of people/, which holds their person.nix, written as people/luke/person.nix, a string matching the pattern \\[a-z_]\\[a-z0-9_-]\\{0,30}(.|\n)*alic";
  };

  testGivesAMachineOnlyThePersonItNames = {
    expr = map named [
      "aaron"
      "alice"
      "zoe"
    ];
    expected = [
      {
        git = {
          author = "aaron";
          email = "aaron@example.org";
        };
        keyboards.aaron = "de";
        name = "aaron";
      }
      {
        git = {
          author = "Alice Rossi";
          email = "alice@example.org";
        };
        keyboards = { };
        name = "alice";
      }
      {
        git = {
          author = "zoe";
          email = "zoe@example.org";
        };
        keyboards.zoe = "de";
        name = "zoe";
      }
    ];
  };

  testPutsNothingOfAnotherPersonInTheSystem = {
    expr =
      (machine { settings.monad.people = others; })
      .config.system.build.toplevel.drvPath == (machine { })
      .config.system.build.toplevel.drvPath;
    expected = true;
  };

  testTakesAPersonWhoStatesOnlyWhatTheirMachinesRead = {
    expr = withBob { };
    expected = "derivation";
  };

  testTakesAPersonForRealUnlessTheirFileSaysPlaceholder = {
    expr =
      lib.mapAttrs (_: person: person.placeholder)
        (machine { settings.monad.people.bob.placeholder = true; }).config.monad.people;
    expected = {
      alice = false;
      bob = true;
    };
  };

  testRefusesAFieldThatDoesNotExistForAPersonNobodyUses = {
    expr = withBob { shoes = 1; };
    expectedError.msg = "The option `monad.people.bob.shoes' does not exist";
  };

  testRefusesAnEmptyFieldThatDoesNotExistForAPersonNobodyUses = {
    expr = withBob { shoes = { }; };
    expectedError.msg = "The option `monad.people.bob.shoes' does not exist";
  };

  testRefusesAWrongValueInAListForAPersonNobodyUses = {
    expr = evaluate {
      settings = {
        options.monad.people = lib.mkOption {
          type = lib.types.attrsOf (
            lib.types.submodule {
              options.numbers = lib.mkOption { type = lib.types.listOf lib.types.int; };
            }
          );
        };
        config.monad.people.bob.numbers = [ "one" ];
      };
    };
    expectedError.msg = "monad.people.bob.numbers.*' is not of type";
  };

  testRefusesAWrongValueForAPersonNobodyUses = {
    expr = withBob { git.email = "bob"; };
    expectedError.msg = "monad.people.bob.git.email' is not of type";
  };
}
