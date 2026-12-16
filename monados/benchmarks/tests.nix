# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, packages, ... }:
let
  benchmarks = map (lib.removePrefix "benchmark-") (
    lib.filter (lib.hasPrefix "benchmark-") (lib.attrNames packages)
  );

  named =
    suffix: folder:
    map (lib.removeSuffix suffix) (lib.attrNames (builtins.readDir folder));
in
{
  testEverySliceWithABenchmarkFolderIsInTheFlake = {
    expr = lib.filter (slice: builtins.pathExists ../modules/${slice}/benchmark) (
      lib.attrNames (builtins.readDir ../modules)
    );
    expected = benchmarks;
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
