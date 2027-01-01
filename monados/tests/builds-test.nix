# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  builds,
  lib,
  packages,
  ...
}:
let
  names = map (build: lib.head (lib.splitString ": " build)) builds;

  invented = import ./builds.nix {
    inherit lib;
    builds = {
      broken = {
        build = throw "this test does not parse";
        fault = "a fault: told whole";
      };
      cloud.fault = "it does not build";
      silent.fault = throw "this fault was never said";
      test-seal.fault = "no signed set starts";
    };
  };

  text =
    file:
    lib.concatStringsSep " " (
      lib.filter lib.isString (builtins.split "[ \n]+" (builtins.readFile file))
    );

  wired = lib.concatMapStrings text (
    lib.filesystem.listFilesRecursive ../flake-modules
  );

  evaluated = text ./default.nix;

  isListed =
    file:
    lib.hasInfix "build = import ../${file} " wired
    || lib.hasInfix "build = pkgs.callPackage ../${file} " wired
    || lib.hasInfix "= import ${lib.replaceStrings [ "../tests/" ] [ "./" ] "../${file}"} arguments;" evaluated;

  onTheDisk = map (file: lib.removePrefix "${toString ../.}/" (toString file)) (
    lib.filter (file: lib.hasSuffix "-test.nix" (toString file)) (
      lib.filesystem.listFilesRecursive ../.
    )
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
  testEachFileOfATestIsInAList = {
    expr = {
      found = onTheDisk != [ ];
      lost = lib.filter (file: !isListed file) onTheDisk;
    };
    expected = {
      found = true;
      lost = [ ];
    };
  };

  testTheLongestBuildsStartFirst = {
    expr = lib.take 6 names;
    expected = [
      "test-monad-disks"
      "test-seal"
      "test-installer"
      "test-monad-guard"
      "test-monad-folder"
      "cloud"
    ];
  };

  testEachBuildSaysItsFault = {
    expr = lib.filter (lib.hasSuffix ": it does not say its fault") builds;
    expected = [ ];
  };

  testABrokenBuildHidesNoOther = {
    expr = invented;
    expected = [
      "test-seal: no signed set starts"
      "cloud: it does not build"
      "broken: a fault: told whole"
      "silent: it does not say its fault"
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
      idle = lib.filter (test: !lib.elem test names && !isStarted test) tests;
    };
    expected = {
      found = true;
      idle = [ ];
    };
  };
}
