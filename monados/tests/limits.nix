# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, packages, ... }:
let
  minutes = lib.importJSON ./jobs.json;

  benchmarks = lib.filterAttrs (_: package: package ? config.globalTimeout) (
    removeAttrs packages [ "test-iso" ]
  );

  alone =
    kind:
    lib.mapAttrs (
      _: test: {
        minutes = minutes.${kind};
        tests = [ test ];
      }
    );

  jobs =
    alone "benchmark" benchmarks
    // alone "slice" packages.test-slice.entries
    // alone "iso" { inherit (packages) test-iso; }
    // {
      test-host = {
        minutes = minutes.host;
        tests = lib.attrValues packages.test-host.entries;
      };
    };

  wrong = fails: lib.attrNames (lib.filterAttrs (_: fails) jobs);

  preparation = 5 * 60;
in
{
  testEachTestInAMachineIsEndedBeforeItsDriverEndsItself = {
    expr = wrong (
      job:
      lib.any (test: test.limit or null != test.config.globalTimeout - 10) job.tests
    );
    expected = [ ];
  };

  testEachJobHasTimeForItsTestsToStandStill = {
    expr = wrong (
      job:
      lib.foldl' (sum: test: sum + test.config.globalTimeout) preparation job.tests
      > job.minutes * 60
    );
    expected = [ ];
  };
}
