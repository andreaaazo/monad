# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

flake:
let
  inherit (flake.inputs.nixpkgs) lib;

  tests = flake.outputs.legacyPackages.x86_64-linux;

  inherit (import (flake.outPath + "/tests/nodes.nix") { inherit lib; }) faults;

  derivation =
    test:
    if test.type or null == "derivation" then
      test
    else
      throw "this test is not a derivation";

  checked =
    name: test:
    let
      found = faults name (derivation test);
    in
    if found == [ ] then test else throw (lib.concatStringsSep ", " found);
in
lib.mapAttrs checked (
  removeAttrs tests [
    "test-host"
    "test-slice"
  ]
)
// {
  test-host = lib.mapAttrs (_: derivation) tests.test-host.entries;
  test-slice = lib.mapAttrs checked tests.test-slice.entries;
}
