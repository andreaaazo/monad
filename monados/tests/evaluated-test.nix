# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }:
let
  test = {
    nodes = { };
    type = "derivation";
  };

  loud = test // {
    nodes.one = {
      boot.kernelParams = [ ];
      environment.extraOutputsToInstall = [ "man" ];
      services = { };
      systemd.services = { };
      virtualisation = {
        mountHostNixStore = true;
        useBootLoader = false;
        useEFIBoot = false;
      };
    };
  };

  evaluated = import ./evaluated.nix {
    inherit lib;
    tests = {
      benchmark-loud = loud;
      benchmark-memory = test;
      lost = null;
      test-host = test // {
        entries.r2d2 = test;
      };
      test-iso = test // {
        entries.least = test;
      };
      test-slice = test // {
        entries = {
          boot = test;
          empty = { };
          inherit loud;
        };
      };
    };
  };
in
{
  testEachTestIsEvaluatedAlone = {
    expr = lib.attrNames evaluated;
    expected = [
      "benchmark-loud"
      "benchmark-memory"
      "lost"
      "test-host.r2d2"
      "test-iso.least"
      "test-slice.boot"
      "test-slice.empty"
      "test-slice.loud"
    ];
  };

  testWhatIsNoDerivationIsRefused = {
    expr = map (one: (builtins.tryEval one).success) [
      evaluated.benchmark-memory
      evaluated.lost
      evaluated."test-host.r2d2"
      evaluated."test-slice.boot"
      evaluated."test-slice.empty"
    ];
    expected = [
      true
      false
      true
      true
      false
    ];
  };

  testASliceWhoseMachineBreaksARuleIsRefused = {
    expr = evaluated."test-slice.loud";
    expectedError.msg = "^its machine one installs documentation$";
  };

  testABenchmarkWhoseMachineBreaksARuleIsRefused = {
    expr = evaluated.benchmark-loud;
    expectedError.msg = "^its machine one installs documentation$";
  };
}
