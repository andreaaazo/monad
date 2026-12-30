# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, packages, ... }:
let
  tests = lib.filter (lib.hasPrefix "test-") (lib.attrNames packages);

  script = name: builtins.readFile (../scripts/test + "/${name}");

  isBuilt = test: lib.hasInfix "\n  '${test}: " (script "unit");

  isStarted =
    test: lib.hasInfix "#${test}\"\n" (lib.concatMapStrings script machines);

  machines = [
    "host"
    "iso"
    "slice"
  ];

  runsItsTests = name: packages.${name}.doCheck;
in
{
  testLeavesTheTestsOfTheseProgramsToTheirTestPackage = {
    expr = lib.genAttrs [
      "installer"
      "monad-disks"
      "monad-guard"
      "test-installer"
      "test-monad-disks"
      "test-monad-guard"
    ] runsItsTests;
    expected = {
      installer = false;
      monad-disks = false;
      monad-guard = false;
      test-installer = true;
      test-monad-disks = true;
      test-monad-guard = true;
    };
  };

  testEachTestIsRunByAScript = {
    expr = {
      found = tests != [ ];
      idle = lib.filter (test: !isBuilt test && !isStarted test) tests;
    };
    expected = {
      found = true;
      idle = [ ];
    };
  };
}
