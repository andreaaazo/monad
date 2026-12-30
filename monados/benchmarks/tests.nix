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
in
{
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
