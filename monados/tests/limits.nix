# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, packages, ... }:
let
  minutes = lib.importJSON ./jobs.json;

  benchmarks = lib.filterAttrs (
    _: package: package ? config.globalTimeout
  ) packages;

  together = kind: {
    minutes = minutes.${kind};
    tests = lib.attrValues packages."test-${kind}".entries;
  };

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
    // lib.mapAttrs' (
      name: test:
      lib.nameValuePair "${name}-pair" {
        minutes = minutes.pair;
        tests = [
          test
          test
        ];
      }
    ) benchmarks
    // alone "slice" packages.test-slice.entries
    // {
      test-host = together "host";
      test-iso = together "iso";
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

  testEachTestOfAFolderHasAJob = {
    expr =
      let
        namesOf = map (test: test.config.name);
        inJobs = lib.concatMap (job: job.tests) (lib.attrValues jobs);
        inFolders = lib.filter (test: test ? config.globalTimeout) (
          lib.concatMap (package: lib.attrValues (package.entries or { })) (
            lib.attrValues packages
          )
        );
      in
      lib.subtractLists (namesOf inJobs) (namesOf inFolders);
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
