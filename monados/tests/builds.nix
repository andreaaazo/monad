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

  programs = [
    "installer"
    "monad-disks"
    "monad-folder"
    "monad-guard"
  ];

  modules = map (file: toString (dirOf file)) (
    lib.filter (file: baseNameOf file == "go.mod") (
      lib.filesystem.listFilesRecursive ../.
    )
  );
in
{
  testEachGoModuleIsTestedWholeByOneBuild = {
    expr = {
      leftOut = lib.filter (
        name:
        let
          test = packages."test-${name}";
        in
        test.subPackages or [ ] != [ ] || test.excludedPackages or [ ] != [ ]
      ) programs;
      tested = lib.naturalSort (
        map (name: toString packages."test-${name}".src) programs
      );
    };
    expected = {
      leftOut = [ ];
      tested = lib.naturalSort modules;
    };
  };

  testLeavesTheTestsOfTheseProgramsToTheirTestPackage = {
    expr = lib.genAttrs programs (name: {
      product = packages.${name}.doCheck;
      test = { inherit (packages."test-${name}") checkFlags doCheck; };
    });
    expected = lib.genAttrs programs (name: {
      product = false;
      test = {
        checkFlags = lib.optional (name == "monad-folder") "-parallel=12" ++ [
          "-shuffle=on"
        ];
        doCheck = true;
      };
    });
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
