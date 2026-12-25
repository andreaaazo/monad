# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, packages, ... }:
let
  tests =
    packages.test-slice.entries
    // lib.filterAttrs (name: _: lib.hasPrefix "benchmark-" name) packages;

  documented =
    _: test:
    lib.attrNames (
      lib.filterAttrs (
        _: node: node.environment.extraOutputsToInstall != [ ]
      ) test.nodes
    );
in
{
  testNoMachineOfATestInstallsDocumentation = {
    expr = lib.filterAttrs (_: nodes: nodes != [ ]) (lib.mapAttrs documented tests);
    expected = { };
  };
}
