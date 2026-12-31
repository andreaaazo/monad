# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, tests }:
let
  inherit (import ./nodes.nix { inherit lib; }) faults;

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

  within =
    folder: read:
    lib.mapAttrs' (
      name: test: lib.nameValuePair "${folder}.${name}" (read name test)
    ) tests.${folder}.entries;
in
lib.mapAttrs checked (
  removeAttrs tests [
    "test-host"
    "test-iso"
    "test-slice"
  ]
)
// within "test-host" (_: derivation)
// within "test-iso" checked
// within "test-slice" checked
