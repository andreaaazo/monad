# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, packages, ... }:
let
  tests = packages.test-slice.entries;

  pieces = lib.concatMap (test: lib.attrNames (test.pieces or { })) (
    lib.attrValues tests
  );
in
{
  testEachPieceOfATestIsATest = {
    expr = {
      cut = pieces != [ ];
      lost = lib.subtractLists (lib.attrNames tests) pieces;
    };
    expected = {
      cut = true;
      lost = [ ];
    };
  };
}
