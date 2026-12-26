# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }:
let
  test = {
    type = "derivation";
  };

  evaluated = import ./evaluated.nix {
    outputs.legacyPackages.x86_64-linux = {
      benchmark-memory = test;
      lost = null;
      test-host = test // {
        entries.r2d2 = test;
      };
      test-slice = test // {
        entries = {
          boot = test;
          empty = { };
        };
      };
    };
  };
in
{
  testEachTestIsEvaluatedAlone = {
    expr = {
      alone = lib.attrNames evaluated;
      hosts = lib.attrNames evaluated.test-host;
      slices = lib.attrNames evaluated.test-slice;
    };
    expected = {
      alone = [
        "benchmark-memory"
        "lost"
        "test-host"
        "test-slice"
      ];
      hosts = [ "r2d2" ];
      slices = [
        "boot"
        "empty"
      ];
    };
  };

  testWhatIsNoDerivationIsRefused = {
    expr = map (one: (builtins.tryEval one).success) [
      evaluated.benchmark-memory
      evaluated.lost
      evaluated.test-host.r2d2
      evaluated.test-slice.boot
      evaluated.test-slice.empty
    ];
    expected = [
      true
      false
      true
      true
      false
    ];
  };
}
