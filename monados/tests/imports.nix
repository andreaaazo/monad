# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }:
let
  holdingParts = [
    "contracts"
    "hosts"
    "modules"
    "people"
  ];

  stepsOf = lib.splitString "/";

  isOfATest = lib.any (
    step:
    lib.elem step [
      "benchmark"
      "benchmarks"
      "tests"
      "tests.nix"
    ]
    || lib.hasSuffix "-test" step
    || lib.hasSuffix "-test.nix" step
  );

  isProduction =
    file:
    let
      steps = stepsOf file;
    in
    lib.head steps != "flake-modules" && !isOfATest steps;

  partOf =
    steps:
    if lib.elem (lib.head steps) holdingParts && lib.length steps > 2 then
      lib.take 2 steps
    else
      lib.take 1 steps;

  reachedFrom =
    folder: word:
    lib.foldl' (
      at: step:
      if step == "" || step == "." then
        at
      else if step == ".." && at != [ ] && lib.last at != ".." then
        lib.init at
      else
        at ++ [ step ]
    ) folder (stepsOf word);

  wordsOf =
    text: lib.filter lib.isString (builtins.split "[^A-Za-z0-9_.+$/-]+" text);

  crossing =
    file: word:
    let
      steps = stepsOf file;
      part = partOf steps;
      reached = reachedFrom (lib.init steps) word;
      leaves = lib.take (lib.length part) reached != part || isOfATest reached;
      pieces = stepsOf word;
      isMadeOfPieces =
        word == ".."
        ||
          lib.length pieces > 1
          && (lib.elem ".." pieces || isOfATest pieces && !isAFolder);
      isAFolder = lib.elem (lib.last pieces) [
        ""
        "."
      ];
    in
    if lib.hasPrefix "./" word || lib.hasPrefix "../" word then
      if lib.hasInfix "$" word then
        [ word ]
      else
        lib.optional leaves (lib.concatStringsSep "/" ([ "." ] ++ reached))
    else
      lib.optional (isMadeOfPieces && !lib.hasPrefix "$" word) word;

  crossings =
    texts:
    lib.filterAttrs (_: found: found != [ ]) (
      lib.mapAttrs (file: text: lib.concatMap (crossing file) (wordsOf text)) (
        lib.filterAttrs (file: _: isProduction file) texts
      )
    );

  files = map (file: lib.removePrefix "${toString ../.}/" (toString file)) (
    lib.filter (file: lib.hasSuffix ".nix" (toString file)) (
      lib.filesystem.listFilesRecursive ../.
    )
  );
in
{
  testNoPartImportsAnotherOrItsOwnTests = {
    expr = crossings (
      lib.genAttrs files (file: builtins.readFile (../. + "/${file}"))
    );
    expected = {
      "docs/default.nix" = [
        "."
        "../$"
      ];
      "flake.nix" = [ "./flake-modules" ];
      "installer/program/questions.nix" = [ "./contracts/host/redact.nix" ];
      "modules/secrets/files.nix" = [
        "./modules/secrets/vm-test/trial.sops.json"
        "./modules/secrets/vm-test/key.pub"
      ];
    };
  };

  testEachWayOutOfAPartIsNamed = {
    expr = crossings {
      "benchmarks/ruler.nix" = "root = ../.;";
      "contracts/host/default.nix" = "import ../person";
      "core/default.nix" =
        "imports = [ ./vm.nix ../modules/boot ../benchmarks/a.nix ];";
      "flake-modules/hosts.nix" = "import ../modules/boot";
      "hosts/r2d2/host.nix" = "import ../vader/host.nix";
      "modules/audio/default.nix" =
        "imports = [ ../boot/loader.nix ./sound-test ./tests ./tests.nix ./vm-test/a.nix ] ++ \"./a//../../disks\";";
      "modules/audio/made.nix" =
        "[ ../\${name}/x.nix (./. + \"/../boot\") x/../../boot \"..\" ./benchmark (./. + \"/vm-test/key.pub\") tests/a.nix ]";
      "modules/audio/own.nix" =
        "{ lib, ... }: [ ./sound.nix \"\${../audio/report.nix}\" ./. ./a/../b.nix (./. + \"/a/b.nix\") \"cd $out/.. https://a.b/... tests, below vm-test/ or tests/.\" ]";
      "modules/audio/program/default.nix" =
        "callPackage ../report.nix { } ../../disks ../../../../..";
      "modules/audio/sound-test.nix" = "import ../boot";
      "modules/audio/tests/default.nix" = "import ../../boot";
      "modules/default.nix" = "imports = [ ./audio ./boot ../roles ];";
      "people/luke/person.nix" = "import ../lea/person.nix";
      "roles/host.nix" = "import ./../contracts/Host_2+a.nix";
    };
    expected = {
      "contracts/host/default.nix" = [ "./contracts/person" ];
      "core/default.nix" = [
        "./modules/boot"
        "./benchmarks/a.nix"
      ];
      "hosts/r2d2/host.nix" = [ "./hosts/vader/host.nix" ];
      "modules/audio/default.nix" = [
        "./modules/boot/loader.nix"
        "./modules/audio/sound-test"
        "./modules/audio/tests"
        "./modules/audio/tests.nix"
        "./modules/audio/vm-test/a.nix"
        "./modules/disks"
      ];
      "modules/audio/made.nix" = [
        "../$"
        "/../boot"
        "x/../../boot"
        ".."
        "./modules/audio/benchmark"
        "/vm-test/key.pub"
        "tests/a.nix"
      ];
      "modules/audio/program/default.nix" = [
        "./modules/disks"
        "./../.."
      ];
      "modules/default.nix" = [ "./roles" ];
      "people/luke/person.nix" = [ "./people/lea/person.nix" ];
      "roles/host.nix" = [ "./contracts/Host_2+a.nix" ];
    };
  };
}
