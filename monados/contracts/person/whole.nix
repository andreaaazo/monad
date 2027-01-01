# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, people }:
let
  read =
    path: value:
    (if value == { } then builtins.seq else builtins.deepSeq)
      (lib.getAttrFromPath path people.value)
      true;

  readWhole = lib.mapAttrsRecursiveCond (value: value != { }) read;
in
builtins.deepSeq (map readWhole people.definitions) true
