# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, packages, ... }:
let
  tests =
    packages.test-slice.entries
    // lib.filterAttrs (name: _: lib.hasPrefix "benchmark-" name) packages;

  nodesThat =
    holds:
    lib.filterAttrs (_: nodes: nodes != [ ]) (
      lib.mapAttrs (
        _: test: lib.attrNames (lib.filterAttrs (_: holds) test.nodes)
      ) tests
    );
in
{
  testNoMachineOfATestInstallsDocumentation = {
    expr = nodesThat (node: node.environment.extraOutputsToInstall != [ ]);
    expected = { };
  };

  testNoMachineOfATestBuildsAnImageOfItsSystem = {
    expr = nodesThat (
      { virtualisation, ... }:
      virtualisation.useBootLoader && virtualisation.useDefaultFilesystems
      || virtualisation.useEFIBoot && virtualisation.efi.keepVariables
    );
    expected = { };
  };
}
