# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  builds,
  files,
  lib,
  packages,
  ...
}:
let
  invented = import ./builds.nix {
    inherit lib;
    builds = {
      broken = throw "this test does not parse";
      cloud.fault = "it does not build";
      test-seal = { };
      test-sizes.fault = throw "this fault does not parse";
    };
  };

  run = map toString (
    lib.attrValues files
    ++ lib.filter (file: file != null) (lib.catAttrs "file" builds)
  );

  onTheDisk = lib.filter (lib.hasSuffix "-test.nix") (
    map toString (lib.filesystem.listFilesRecursive ../.)
  );

  tests = lib.filter (lib.hasPrefix "test-") (lib.attrNames packages);

  script = name: builtins.readFile (../scripts/test + "/${name}");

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
  testEachFileOfATestIsRun = {
    expr = {
      found = onTheDisk != [ ];
      lost = lib.subtractLists run onTheDisk;
    };
    expected = {
      found = true;
      lost = [ ];
    };
  };

  testTheLongestBuildsStartFirst = {
    expr = map (build: build.name) (lib.take 6 builds);
    expected = [
      "test-monad-disks"
      "test-seal"
      "test-installer"
      "test-monad-guard"
      "test-monad-folder"
      "cloud"
    ];
  };

  testABrokenBuildHidesTheNameOfNone = {
    expr = map (build: build.name) invented;
    expected = [
      "test-seal"
      "cloud"
      "broken"
      "test-sizes"
    ];
  };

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
      idle = lib.filter (
        test: !lib.elem test (lib.catAttrs "name" builds) && !isStarted test
      ) tests;
    };
    expected = {
      found = true;
      idle = [ ];
    };
  };
}
