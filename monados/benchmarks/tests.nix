# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, packages, ... }:
let
  benchmarks = map (lib.removePrefix "benchmark-") (
    lib.filter (lib.hasPrefix "benchmark-") (lib.attrNames packages)
  );

  slices = lib.filter (slice: builtins.pathExists ../modules/${slice}/benchmark) (
    lib.attrNames (builtins.readDir ../modules)
  );

  named =
    suffix: folder:
    lib.sort lib.lessThan (
      map (lib.removeSuffix suffix) (lib.attrNames (builtins.readDir folder))
    );

  ruler = import ./ruler.nix { inherit lib; };

  read = test: lib.mapAttrs (_: map baseNameOf) (ruler.files test);
in
{
  testTheRulerHoldsWhatTheTestReadsButWhatJudges = {
    expr = read ../modules/disks/benchmark/server.nix;
    expected = {
      machines = [
        "server.nix"
        "quick-keys.nix"
        "python.nix"
      ];
      measures = [
        "clock.py"
        "measures.py"
        "server.py"
      ];
    };
  };

  testTheClockIsInTheRulerOfTheServerAtRestToo = {
    expr = lib.elem "clock.py" (read ../roles/benchmark/machines.nix).measures;
    expected = true;
  };

  testTheRulerFollowsATestToAnotherAndHoldsNothingThatMonadosShips = {
    expr = lib.mapAttrs (_: test: lib.sort lib.lessThan (read test).machines) {
      network = ../modules/network/benchmark/machines.nix;
      server = ../roles/benchmark/machines.nix;
    };
    expected = {
      network = [
        "internet.nix"
        "machines.nix"
        "python.nix"
      ];
      server = [
        "machines.nix"
        "person.nix"
        "python.nix"
        "quick-keys.nix"
        "reached.nix"
        "server-nodes.nix"
        "server-script.nix"
        "service.nix"
        "wide.json"
        "wide.nix"
        "without-a-role.nix"
      ];
    };
  };

  testARulerThatWouldHoldNothingIsRefused = {
    expr = ruler.hashes ../modules/disks/vm-test/quick-keys.nix;
    expectedError.msg = "modules/disks/vm-test/quick-keys.nix names no file of its measures";
  };

  testAFolderBelowTheOneOfABenchmarkIsInItsRuler = {
    expr = map ruler.kind [
      ../roles/benchmark/load/load.py
      ../roles/benchmark/load/load.nix
      ../roles/benchmark/load/limits.py
      ../modules/boot/vm-test/steps.py
      ../modules/boot/loader.nix
      ../roles/benchmark
    ];
    expected = [
      "measures"
      "machines"
      null
      null
      null
      null
    ];
  };

  testEachPartOfTheRulerHasAHashOfItsOwn = {
    expr = lib.mapAttrs (_: builtins.stringLength) (
      lib.filterAttrs (
        part: hash: hash != (ruler.hashes ../modules/disks/benchmark/server.nix).${part}
      ) (ruler.hashes ../modules/disks/benchmark/machines.nix)
    );
    expected = {
      machines = 12;
      measures = 12;
    };
  };

  testEverySliceWithABenchmarkFolderIsInTheFlake = {
    expr = lib.subtractLists benchmarks slices;
    expected = [ ];
  };

  testOnlyTheseBenchmarksAreNotTheOneOfASlice = {
    expr = lib.subtractLists slices benchmarks;
    expected = [
      "disks-server"
      "server"
    ];
  };

  testEveryBenchmarkRunsItsOwnMachines = {
    expr = map (name: packages."benchmark-${name}".name) benchmarks;
    expected = map (name: "nixos-test-driver-${name}") benchmarks;
  };

  testEveryBenchmarkHasItsScript = {
    expr = named "" ../scripts/bench;
    expected = benchmarks;
  };

  testEveryBenchmarkHasItsHistory = {
    expr = named ".jsonl" ../benchmarks/results;
    expected = benchmarks;
  };

  testEveryPageHasItsBenchmark = {
    expr = lib.subtractLists benchmarks (named ".md" ../docs/benchmarks);
    expected = [ ];
  };
}
